package xgo

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/xgobuild"
	"github.com/goplus/mod/modfile"
	"github.com/zrcoder/ndor/internal/core/classfile"

	// Adds 1024 reflectx icall slots on top of the default 512 so the
	// ndor, turtle and flow App method tables can coexist (about 564 slots).
	_ "github.com/goplus/reflectx/icall/icall1024"
)

const (
	maxConcurrentRuns = 8
	defaultRunTimeout = 5 * time.Second
)

var (
	runLimit   = make(chan struct{}, maxConcurrentRuns)
	runTimeout atomic.Int64
	classMu    sync.RWMutex
	// classVars holds unquoted constants per ext, injected as package vars
	// since App methods would otherwise shadow them.
	classVars = map[string][]string{}
)

// Zero restores the default; negative disables the timeout, including slot wait.
func SetRunTimeout(d time.Duration) { runTimeout.Store(int64(d)) }

func IsTimeout(err *LineError) bool { return err != nil && err.Timeout }

func timeoutError() *LineError {
	return &LineError{Number: -1, Msg: "execution timeout", Timeout: true}
}

// Re-register qexp under pkgPath so the classfile finds App; idempotent per ext.
func RegisterClass(ext, shortPath, pkgPath string, vars ...string) {
	classMu.Lock()
	defer classMu.Unlock()
	if _, ok := classVars[ext]; ok {
		return
	}
	p, ok := ixgo.LookupPackage(shortPath)
	if !ok {
		panic("xgo: missing package " + shortPath)
	}
	cp := *p
	cp.Path = pkgPath
	ixgo.RegisterPackage(&cp)
	proj := xgobuild.RegisterClassFileType(ext, "App", nil, pkgPath)
	proj.Import = []*modfile.Import{{Path: "math"}, {Path: "math/rand"}}
	classVars[ext] = vars
}

// Run executes code in a fresh App; timeouts abort the interpreter.
func Run(ext, pkgPath, code string, setup func(a Runner)) *LineError {
	d := time.Duration(runTimeout.Load())
	if d == 0 {
		d = defaultRunTimeout
	}
	var runCtx context.Context
	var done <-chan struct{}
	cancel := func() {}
	if d > 0 {
		runCtx, cancel = context.WithTimeout(context.Background(), d)
		done = runCtx.Done()
	}
	defer cancel()

	select {
	case runLimit <- struct{}{}:
	case <-done:
		return timeoutError()
	}
	defer func() { <-runLimit }()

	// SupportMultipleInterp shares reflectx's icall pool across live interpreters.
	ctx := ixgo.NewContext(ixgo.SupportMultipleInterp)
	ctx.RunContext = runCtx
	var appErr atomic.Pointer[LineError]
	ctx.RegisterExternal(pkgPath+".XGot_App_Main", func(a Runner) {
		if setup != nil {
			setup(a)
		}
		a.MainEntry()
		appErr.Store(classfile.TakeErr(a))
	})
	classMu.RLock()
	vars := classVars[ext]
	classMu.RUnlock()
	file := "main" + ext
	if _, err := ctx.RunFile(file, withVars(file, code, vars), nil); err != nil {
		if runCtx != nil && errors.Is(runCtx.Err(), context.DeadlineExceeded) {
			return timeoutError()
		}
		return New(err)
	}
	return appErr.Load()
}

// withVars prepends vars and a //line directive so reported lines stay in code.
func withVars(file, code string, vars []string) string {
	if len(vars) == 0 {
		return code
	}
	var b strings.Builder
	for _, v := range vars {
		b.WriteString("var " + v + " = \"" + v + "\"\n")
	}
	b.WriteString("//line " + file + ":1\n" + code)
	return b.String()
}
