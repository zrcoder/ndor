package prelude

import (
	"strings"

	"golang.org/x/image/colornames"
)

// ColorNames is the full set of colornames supported as unquoted constants.
var ColorNames = colornames.Names

// ColorConsts returns variable declarations for ColorNames.
func ColorConsts(prefix string) string {
	var b strings.Builder
	for _, n := range ColorNames {
		b.WriteString(prefix)
		b.WriteString(n)
		b.WriteString(` = "`)
		b.WriteString(n)
		b.WriteString("\"\n")
	}
	return b.String()
}
