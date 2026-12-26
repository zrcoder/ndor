// Package classfile defines the XGo classfile App contract shared by api packages.
package classfile

import "strconv"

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

// App is embedded by every classfile App. Its methods are unexported so they
// stay invisible to XGo code; Bind/Bound/SetErr/TakeErr are Go-side helpers.
type App struct {
	err   *LineError
	state any
}

// Bind injects host state into r, which must embed App.
func Bind(r any, v any) { r.(interface{ bind(any) }).bind(v) }

// Bound returns the state injected by Bind.
func Bound[T any](r any) T { return r.(interface{ bound() any }).bound().(T) }

// SetErr records the first runtime error of r.
func SetErr(r any, err *LineError) { r.(interface{ setErr(*LineError) }).setErr(err) }

// TakeErr returns and clears the runtime error of r.
func TakeErr(r any) *LineError { return r.(interface{ takeErr() *LineError }).takeErr() }

func (a *App) bind(v any) { a.state = v }

func (a *App) bound() any { return a.state }

func (a *App) setErr(err *LineError) {
	if a.err == nil {
		a.err = err
	}
}

func (a *App) takeErr() *LineError {
	err := a.err
	a.err = nil
	return err
}

type Runner interface {
	MainEntry()
}
