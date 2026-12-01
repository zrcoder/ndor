package turtle

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/cmd/gui/internal/locales"
)

func TestLevelGroups(t *testing.T) {
	a := New(testFS())
	groups := a.levelGroups()
	want := 0
	for _, id := range a.index.Levels {
		want = max(want, int(id[0]-'0'))
	}
	if len(groups) != want {
		t.Fatalf("chapters = %d, want %d", len(groups), want)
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
	got := tt.Menu()
	for ch := range a.levelGroups() {
		label := locales.In("en").Chapter(ch + 1)
		if !slices.Contains(got, label) {
			t.Fatalf("level menu = %v, missing %s", got, label)
		}
	}
}
