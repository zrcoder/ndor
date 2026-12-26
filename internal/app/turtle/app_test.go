package turtle

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/internal/app/locales"
)

func TestLevelGroups(t *testing.T) {
	a := New()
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
	a := New()
	tt := ui.NewTester(func() {
		ui.MenuButton("Levels", func(m *ui.Menu) { a.buildLevelMenu(m) })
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

func TestReset(t *testing.T) {
	a := New()
	a.selectLevel(0)
	_, starter, _, err := LoadLevel(a.index.Levels[a.levelSel])
	if err != nil {
		t.Fatal(err)
	}
	a.ws.Editor.Buffer.Set("step 999")
	a.result.show(0, "Passed!", 3)
	a.finished = true

	a.reset()

	if a.result.IsOpen() || a.finished {
		t.Fatal("reset did not clear the result and finished state")
	}
	if got := a.ws.Editor.Buffer.String(); strings.TrimSpace(got) != strings.TrimSpace(starter) {
		t.Fatalf("starter not restored: %q", got)
	}
}

func TestHintViewDismiss(t *testing.T) {
	a := &App{cfg: &Config{Hint: Text{En: "Use a loop"}}}
	a.hint.Open()
	tt := ui.NewTester(func() { a.hintView() }, 500, 200)
	if !tt.HasText("Hint") || !tt.HasText("Use a loop") || !tt.HasText("Solution") || tt.HasText("Close") {
		t.Fatal("hint alert should show the hint and solution button, without a close button")
	}
	tt.ClickAt(ui.Point{X: 5, Y: 5})
	if a.hint.IsOpen() {
		t.Fatal("hint alert stayed open after outside click")
	}
}

func TestPlaybackFrameNeverNegative(t *testing.T) {
	start := time.Now()
	if got := playbackFrame(start.Add(-time.Second), start, 4); got < 0 || got >= 4 {
		t.Fatalf("negative elapsed frame = %d, want [0,4)", got)
	}
	if got := playbackFrame(start, start, 0); got != 0 {
		t.Fatalf("empty sprite sheet frame = %d, want 0", got)
	}
}
