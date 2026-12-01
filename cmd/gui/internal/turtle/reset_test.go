package turtle

import (
	"strings"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/feedback"
)

func TestReset(t *testing.T) {
	a := New(testFS())
	a.selectLevel(nil, 0)
	_, starter, _, err := LoadLevel(testFS(), a.index.Levels[a.levelSel])
	if err != nil {
		t.Fatal(err)
	}
	a.ws.Editor.Buffer.Set("step 999")
	a.result.show(feedback.ToneSuccess, "Passed!", 3)
	a.finished = true

	a.reset(nil)

	if a.result.IsOpen() || a.finished {
		t.Fatal("reset did not clear the result and finished state")
	}
	if got := a.ws.Editor.Buffer.String(); strings.TrimSpace(got) != strings.TrimSpace(starter) {
		t.Fatalf("starter not restored: %q", got)
	}
}
