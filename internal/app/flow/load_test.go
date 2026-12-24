package flow

import (
	"strings"
	"testing"

	flowlib "github.com/zrcoder/ndor/flow"
)

func TestLevels(t *testing.T) {
	index, err := LoadLevels()
	if err != nil {
		t.Fatal(err)
	}
	if len(index.Items) == 0 {
		t.Fatal("no levels")
	}
	for _, lv := range index.Items {
		if lv.ID == "" || lv.Name.En == "" || lv.Hint.En == "" {
			t.Fatalf("%q: missing id, name or hint", lv.ID)
		}
		if strings.TrimSpace(lv.Starter) == "" || strings.TrimSpace(lv.Solution) == "" {
			t.Fatalf("%s: empty starter or solution", lv.ID)
		}
		// Starters are intentionally incomplete exercises; only solutions must compile.
		if _, err := flowlib.Compile(lv.Solution); err != nil {
			t.Fatalf("%s solution: %s", lv.ID, err.Msg)
		}
	}
}
