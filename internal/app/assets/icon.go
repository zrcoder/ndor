package assets

import (
	"io/fs"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

var (
	iconMu    sync.Mutex
	iconCache = map[string]*ui.SVG{}
	fillCache = map[string]*ui.SVG{}
)

func parseIcon(name string, filled bool) *ui.SVG {
	cache := iconCache
	if filled {
		cache = fillCache
	}
	if s, ok := cache[name]; ok {
		return s
	}
	data, err := fs.ReadFile(FS, "svg/"+name+".svg")
	if err != nil {
		panic("icon: " + name)
	}
	if filled {
		data = []byte(strings.Replace(string(data), `fill="none"`, `fill="currentColor"`, 1))
	}
	s := ui.MustParseSVG(data)
	cache[name] = s
	return s
}

// Icon returns the icon named name.
func Icon(name string) *ui.SVG {
	iconMu.Lock()
	defer iconMu.Unlock()
	return parseIcon(name, false)
}

// FilledIcon returns a filled Lucide icon by name.
func FilledIcon(name string) *ui.SVG {
	iconMu.Lock()
	defer iconMu.Unlock()
	return parseIcon(name, true)
}
