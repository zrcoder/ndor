package comp

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"
	flowapi "github.com/zrcoder/ndor/internal/core/api/flow"
	ndorapi "github.com/zrcoder/ndor/internal/core/api/ndor"
	turtleapi "github.com/zrcoder/ndor/internal/core/api/turtle"
	"github.com/zrcoder/ndor/internal/core/prelude"
)

func TestCompletionsMatchAvailableConstants(t *testing.T) {
	available := map[string]bool{strings.ToLower(ndorapi.Preserve): true} // injected by RegisterClass
	for _, typ := range []reflect.Type{
		reflect.TypeFor[prelude.Base](), reflect.TypeFor[prelude.FlowBase](),
		reflect.TypeFor[*flowapi.App](), reflect.TypeFor[*ndorapi.App](), reflect.TypeFor[*turtleapi.App](),
	} {
		for m := range typ.Methods() {
			available[strings.ToLower(m.Name[:1])+m.Name[1:]] = true
		}
	}
	for name, list := range map[string][]editor.Completion{
		"flow": FlowCompletions(), "ndor": NdorCompletions(), "turtle": TurtleCompletions(),
	} {
		seen := make(map[string]bool, len(list))
		for _, c := range list {
			if seen[c.Label] {
				t.Errorf("%s: duplicate completion %q", name, c.Label)
			}
			seen[c.Label] = true
			if c.Kind == editor.CompletionVariable && !available[c.Label] {
				t.Errorf("%s: completion variable %q has no matching constant or method", name, c.Label)
			}
		}
	}
}

func TestWikiIconsMatchPrelude(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "assets", "wiki", "Flow.md"))
	if err != nil {
		t.Fatal(err)
	}
	line := regexp.MustCompile("(?m)^当前支持的 icon：.*$").FindString(string(b))
	if line == "" {
		t.Fatal("wiki icon list not found")
	}
	docs := regexp.MustCompile("`([a-z_]+)`").FindAllStringSubmatch(line, -1)
	names := make([]string, 0, len(docs))
	for _, m := range docs {
		names = append(names, m[1])
	}
	slices.Sort(names)
	if !slices.Equal(names, prelude.FlowIconNames) {
		t.Fatalf("wiki icons and prelude.FlowIconNames diverged:\nwiki:    %v\nprelude: %v", names, prelude.FlowIconNames)
	}
}
