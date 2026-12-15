package ndor

import (
	"os"
	"strings"
	"testing"

	ndorlib "github.com/zrcoder/ndor/ndor"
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
		if _, err := ndorlib.Compile(lv.Solution); err != nil {
			t.Fatalf("%s solution: %s", lv.ID, err.Msg)
		}
	}
}
