package star

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestLevelGroups(t *testing.T) {
	a := New(testFS())
	groups := a.levelGroups()
	if len(groups) != 2 {
		t.Fatalf("chapters = %d, want 2", len(groups))
	}
	total := 0
	for ch, indexes := range groups {
		for _, i := range indexes {
			id := a.index.Levels[i]
			if int(id[0]-'0') != ch+1 {
				t.Fatalf("%s is in chapter %d", id, ch+1)
			}
			total++
		}
	}
	if total != len(a.index.Levels) {
		t.Fatalf("grouped %d of %d levels", total, len(a.index.Levels))
	}
}

func TestLevelMenuChapters(t *testing.T) {
	a := New(testFS())
	tt := ui.NewTester(func(c *ui.Context) {
		ui.MenuButton(c, "Levels", func(m *ui.Menu) { a.buildLevelMenu(c, m) })
	}, 300, 200)
	if err := tt.Click("Levels"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Menu(); !slices.Contains(got, "Chapter 1") || !slices.Contains(got, "Chapter 2") {
		t.Fatalf("level menu = %v, want both chapters", got)
	}
}
