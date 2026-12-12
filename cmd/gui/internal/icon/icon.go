// Package icon embeds the Lucide icons the app uses, parsed on first use.
package icon

import (
	"embed"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

//go:embed svg/*.svg
var files embed.FS

var (
	mu          sync.Mutex
	cache       = map[string]*ui.SVG{}
	filledCache = map[string]*ui.SVG{}
)

func parse(name string, filled bool) *ui.SVG {
	c := cache
	if filled {
		c = filledCache
	}
	if s, ok := c[name]; ok {
		return s
	}
	data, err := files.ReadFile("svg/" + name + ".svg")
	if err != nil {
		panic("icon: no icon " + name)
	}
	if filled {
		data = []byte(strings.Replace(string(data), `fill="none"`, `fill="currentColor"`, 1))
	}
	s := ui.MustParseSVG(data)
	c[name] = s
	return s
}

// Must returns the icon named name; it panics when missing.
func Must(name string) *ui.SVG {
	mu.Lock()
	defer mu.Unlock()
	return parse(name, false)
}

// Filled returns a filled Lucide icon by name.
func Filled(name string) *ui.SVG {
	mu.Lock()
	defer mu.Unlock()
	return parse(name, true)
}
