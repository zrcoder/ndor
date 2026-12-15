package flow

import (
	"os"
	"strings"
	"testing"

	flowlib "github.com/zrcoder/ndor/flow"
)

func TestLevels(t *testing.T) {
	index, err := LoadLevels(os.DirFS("../../.."))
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
		for name, code := range map[string]string{"starter": lv.Starter, "solution": lv.Solution} {
			if _, err := flowlib.Compile(code); err != nil {
				t.Fatalf("%s %s: %s", lv.ID, name, err.Msg)
			}
		}
	}
}
