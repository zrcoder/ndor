package turtle

import (
	"encoding/json/v2"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"

	"github.com/zrcoder/ndor/internal/app/assets"
	"github.com/zrcoder/ndor/internal/app/comp"
	turtlelib "github.com/zrcoder/ndor/internal/core/turtle"
)

func TestTextFallback(t *testing.T) {
	text := Text{En: "Star"}
	if got := text.String("en"); got != "Star" {
		t.Fatalf("en = %q", got)
	}
	if got := text.String("zh-Hans"); got != "Star" {
		t.Fatalf("zh fallback = %q", got)
	}
	text.Zh = "星星"
	if got := text.String("zh-Hans"); got != "星星" {
		t.Fatalf("zh = %q", got)
	}
}

func TestMissingCodeFile(t *testing.T) {
	if _, err := assets.ReadFile(assetDir + "1.01 hello world/missing.xgo"); err == nil {
		t.Fatal("missing code file did not fail")
	}
}

func TestLevels(t *testing.T) {
	index, err := LoadIndex()
	if err != nil {
		t.Fatal(err)
	}
	if index.Title.En != "Star" || len(index.Levels) == 0 {
		t.Fatalf("bad index: %+v", index)
	}
	for _, id := range index.Levels {
		cfg, starter, solution, err := LoadLevel(id)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if cfg.Name.En == "" || starter == "" || solution == "" {
			t.Fatalf("%s: empty name or code", id)
		}
		lines := strings.Split(starter, "\n")
		// An omitted col defaults to 999, which the editor clamps to the line end.
		if cfg.Cursor.Line < 1 || cfg.Cursor.Line > len(lines) || cfg.Cursor.Col < 0 {
			t.Fatalf("%s: cursor out of range: %+v", id, cfg.Cursor)
		}
		// Starters may end on an incomplete expression for the learner to finish.
		p, lineErr := turtlelib.CompileLevel(solution, cfg.Level)
		if lineErr != nil {
			t.Fatalf("%s solution: %v", id, lineErr)
		}
		for !p.Done() {
			p.Advance()
		}
		if p.Stopped() || !p.AllCollected() {
			t.Fatalf("%s solution: stopped=%v collected=%v", id, p.Stopped(), p.Collected())
		}
		if p.Steps() > cfg.Limits.Steps || p.Lines() > cfg.Limits.Lines {
			t.Fatalf("%s solution exceeds limits: %d/%d steps, %d/%d lines",
				id, p.Steps(), cfg.Limits.Steps, p.Lines(), cfg.Limits.Lines)
		}
	}
}

func TestConfigDecodesStart(t *testing.T) {
	cfg, _, _, err := LoadLevel("1.01 hello world")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Start.X != 0 || cfg.Start.Y != 0 || cfg.Start.Angle != 90 {
		t.Fatalf("start = %+v", cfg.Start)
	}
	if len(cfg.Stars) != 1 || !strings.HasPrefix(cfg.Background, "#") {
		t.Fatalf("bad level config: %+v", cfg.Level)
	}
	if cfg.Cursor != (Cursor{Line: 1, Col: 8}) {
		t.Fatalf("cursor = %+v", cfg.Cursor)
	}
	if got := cfg.Cursor.Pos(); got != (editor.Pos{Line: 0, Col: 7}) {
		t.Fatalf("cursor pos = %+v", got)
	}
}

func TestCursorColDefault(t *testing.T) {
	var missing Cursor
	missing.Col = comp.EndOfLine
	if err := json.Unmarshal([]byte(`{"line": 1}`), &missing); err != nil {
		t.Fatal(err)
	}
	if missing.Col != comp.EndOfLine {
		t.Fatalf("default col = %d, want %d", missing.Col, comp.EndOfLine)
	}
	var zero Cursor
	zero.Col = comp.EndOfLine
	if err := json.Unmarshal([]byte(`{"line": 1, "col": 0}`), &zero); err != nil {
		t.Fatal(err)
	}
	if zero.Col != 0 {
		t.Fatalf("explicit col = %d, want 0", zero.Col)
	}
}
