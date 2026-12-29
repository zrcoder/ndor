package xgo

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/goplus/ixgo"
	// Registers the stack compiler backend that ixgo.NewContext picks up.
	_ "github.com/goplus/ixgo/backend/stack"
	"github.com/goplus/ixgo/reg"
	"github.com/goplus/ixgo/xgobuild"
	"github.com/goplus/mod/modfile"
	"github.com/zrcoder/ndor/internal/core/classfile"

	// Adds 1024 icall slots for the ndor, turtle and flow App tables.
	_ "github.com/goplus/reflectx/icall/icall1024"
)

const (
	maxConcurrentRuns = 8
	defaultRunTimeout = 5 * time.Second
)

var (
	runLimit   = make(chan struct{}, maxConcurrentRuns)
	runTimeout atomic.Int64
	classMu    sync.Mutex
	registered = map[string]bool{}
)

// Zero restores the default; negative disables the timeout, including slot wait.
func SetRunTimeout(d time.Duration) { runTimeout.Store(int64(d)) }

func IsTimeout(err *LineError) bool { return err != nil && err.Timeout }

// Re-register qexp under pkgPath so the classfile finds App; idempotent per ext.
func RegisterClass(ext, shortPath, pkgPath string) {
	classMu.Lock()
	defer classMu.Unlock()
	if registered[ext] {
		return
	}
	p, ok := reg.LookupPackage(shortPath)
	if !ok {
		panic("xgo: missing package " + shortPath)
	}
	cp := *p
	cp.Path = pkgPath
	reg.RegisterPackage(&cp)
	proj := xgobuild.RegisterClassFileType(ext, "App", nil, pkgPath)
	proj.Import = []*modfile.Import{{Path: "math"}, {Path: "math/rand"}}
	registered[ext] = true
}

// Run executes code in a fresh App; timeouts abort the interpreter.
func Run(ext, pkgPath, code string, setup func(a Runner)) *LineError {
	if strings.TrimSpace(code) == "" {
		return ErrEmptyCode
	}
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
	file := "main" + ext
	if _, err := ctx.RunFile(file, code, nil); err != nil {
		if runCtx != nil && errors.Is(runCtx.Err(), context.DeadlineExceeded) {
			return timeoutError()
		}
		return New(err)
	}
	return appErr.Load()
}

func timeoutError() *LineError {
	return &LineError{Number: -1, Msg: "execution timeout", Timeout: true}
}
