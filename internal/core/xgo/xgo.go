// Package xgo runs XGo classfiles and converts errors to LineError.
package xgo

import (
	"errors"
	"go/scanner"
	"go/types"
	"strconv"
	"strings"

	"github.com/goplus/gogen"
	"github.com/zrcoder/ndor/internal/core/classfile"
)

type (
	LineError = classfile.LineError
	Runner    = classfile.Runner
)

// ErrEmptyCode is returned when source code is empty.
var ErrEmptyCode = &LineError{Number: -1, Msg: "no code to run"}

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
