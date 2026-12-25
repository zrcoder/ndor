package ndor

import (
	"strings"

	"github.com/zrcoder/ndor/internal/core/ndor"
	"github.com/zrcoder/ndor/internal/core/ndor/xgo"
	corexgo "github.com/zrcoder/ndor/internal/core/xgo"
)

// Compile executes the code and returns its recorded drawing.
func Compile(code string) (*ndor.Drawing, *corexgo.LineError) {
	if strings.TrimSpace(code) == "" {
		return nil, ndor.ErrEmptyInput
	}
	c, err := xgo.Run(code)
	if err != nil {
		return nil, err
	}
	return c.Drawing, nil
}
