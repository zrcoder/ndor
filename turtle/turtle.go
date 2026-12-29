// Package turtle compiles XGo turtle code.
package turtle

import (
	turtlelib "github.com/zrcoder/ndor/internal/core/turtle"
	corexgo "github.com/zrcoder/ndor/internal/core/xgo"
)

// Compile runs code and queues its drawing operations.
func Compile(code string) (*turtlelib.Program, *corexgo.LineError) {
	return turtlelib.Compile(code)
}
