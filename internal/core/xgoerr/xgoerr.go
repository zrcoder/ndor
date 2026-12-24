// Package xgoerr runs XGo classfiles and converts errors to LineError.
package xgoerr

import (
	"context"
	"errors"
	"go/scanner"
	"go/types"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/goplus/gogen"
	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/xgobuild"
	"github.com/goplus/mod/modfile"
	_ "github.com/goplus/reflectx/icall/icall8192"
)

// LineError is a compile or runtime error with its line in the user's code.
type LineError struct {
	Number  int
	Flag    string
	Msg     string
	Timeout bool
}

// Error formats the message with the line, when known.
func (e *LineError) Error() string {
	if e.Number > 0 {
		return "Line " + strconv.Itoa(e.Number) + ": " + e.Msg
	}
	return e.Msg
}

type App struct{ err *LineError }

func (a *App) SetErr(err *LineError) {
	if a.err == nil {
		a.err = err
	}
}

func (a *App) TakeErr() *LineError {
	err := a.err
	a.err = nil
	return err
}

type Runner interface {
	MainEntry()
	SetErr(*LineError)
	TakeErr() *LineError
}

// SupportMultipleInterp contexts draw icall slots from the global reflectx pool (icall8192).
const (
	maxConcurrentRuns = 8
	defaultRunTimeout = 5 * time.Second
)

var (
	runLimit   = make(chan struct{}, maxConcurrentRuns)
	runTimeout atomic.Int64
	classMu    sync.RWMutex
	// Package vars give unquoted constants that App methods would shadow.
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
		panic("xgoerr: missing package " + shortPath)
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

	ctx := ixgo.NewContext(ixgo.SupportMultipleInterp)
	ctx.RunContext = runCtx
	var appErr atomic.Pointer[LineError]
	ctx.RegisterExternal(pkgPath+".XGot_App_Main", func(a Runner) {
		if setup != nil {
			setup(a)
		}
		a.MainEntry()
		appErr.Store(a.TakeErr())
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

// //line keeps reported line numbers on the user's code.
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

// New returns err as a LineError, reading the line and message from the
// ixgo error itself.
func New(err error) *LineError {
	if codeErr, ok := errors.AsType[*gogen.CodeError](err); ok {
		return &LineError{Number: codeErr.Fset.Position(codeErr.Pos).Line, Msg: firstLine(codeErr.Msg)}
	}
	var list scanner.ErrorList
	if errors.As(err, &list) && len(list) > 0 {
		return &LineError{Number: list[0].Pos.Line, Msg: firstLine(list[0].Msg)}
	}
	if typeErr, ok := errors.AsType[types.Error](err); ok {
		return &LineError{Number: typeErr.Fset.Position(typeErr.Pos).Line, Msg: firstLine(typeErr.Msg)}
	}
	if typeErrPtr, ok := errors.AsType[*types.Error](err); ok {
		return &LineError{Number: typeErrPtr.Fset.Position(typeErrPtr.Pos).Line, Msg: firstLine(typeErrPtr.Msg)}
	}
	msg := firstLine(err.Error())
	line, clean := parseLine(msg)
	if clean != "" {
		msg = clean
	}
	return &LineError{Number: line, Msg: msg}
}

// parseLine extracts a 1-based line from "main<ext>:N:" messages.
func parseLine(msg string) (int, string) {
	_, after, ok := strings.Cut(msg, "main")
	if !ok {
		return -1, ""
	}
	i := strings.IndexByte(after, ':')
	if i < 0 {
		return -1, ""
	}
	s := after[i+1:]
	i = 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == 0 || i >= len(s) || s[i] != ':' {
		return -1, ""
	}
	n, err := strconv.Atoi(s[:i])
	if err != nil || n < 1 {
		return -1, ""
	}
	s = s[i+1:]
	// Drop an optional column, but keep numeric messages without one.
	j := 0
	for j < len(s) && s[j] >= '0' && s[j] <= '9' {
		j++
	}
	if j > 0 && j+1 < len(s) && s[j] == ':' && s[j+1] == ' ' {
		s = s[j+1:]
	}
	s = strings.TrimLeft(s, " \t")
	return n, strings.TrimSpace(s)
}

// FindLine returns the line of the first statement whose leading word is
// flag, or -1 when none does.
func FindLine(code, flag string) int {
	j := 0
	for line := range strings.SplitSeq(code, "\n") {
		j++
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		word, _, _ := strings.Cut(fields[0], "(")
		if strings.EqualFold(word, flag) {
			return j
		}
	}
	return -1
}

func firstLine(s string) string {
	s, _, _ = strings.Cut(s, "\n")
	return s
}
