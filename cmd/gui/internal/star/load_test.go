package star

import (
	"io/fs"
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"

	"github.com/zrcoder/ndor/internal/turtle"
)

func testFS() fs.FS { return os.DirFS("../..") }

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
	if _, err := codeFile(testFS(), assetDir+"101-hello-world/", "missing.xgo"); err == nil {
		t.Fatal("missing code file did not fail")
	}
}

func TestLevels(t *testing.T) {
	index, err := LoadIndex(testFS())
	if err != nil {
		t.Fatal(err)
	}
	if index.Title.En != "Star" || len(index.Levels) == 0 {
		t.Fatalf("bad index: %+v", index)
	}
	for _, id := range index.Levels {
		cfg, starter, solution, err := LoadLevel(testFS(), id)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if cfg.Name.En == "" || starter == "" || solution == "" {
			t.Fatalf("%s: empty name or code", id)
		}
		lines := strings.Split(starter, "\n")
		if cfg.Cursor.Line < 1 || cfg.Cursor.Line > len(lines) ||
			cfg.Cursor.Col < 1 || cfg.Cursor.Col > len(lines[cfg.Cursor.Line-1])+1 {
			t.Fatalf("%s: cursor out of range: %+v", id, cfg.Cursor)
		}
		if _, err := turtle.CompileLevel(starter, cfg.Level); err != nil {
			t.Fatalf("%s starter: %v", id, err)
		}
		p, lineErr := turtle.CompileLevel(solution, cfg.Level)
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
	cfg, _, _, err := LoadLevel(testFS(), "101-hello-world")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Start.X != -20 || cfg.Start.Y != 0 || cfg.Start.Angle != 90 {
		t.Fatalf("start = %+v", cfg.Start)
	}
	if len(cfg.Stars) != 1 || !strings.HasPrefix(cfg.Background, "#") {
		t.Fatalf("bad level config: %+v", cfg.Level)
	}
	if cfg.Cursor != (Cursor{Line: 1, Col: 6}) {
		t.Fatalf("cursor = %+v", cfg.Cursor)
	}
	if got := cfg.Cursor.pos(); got != (editor.Pos{Line: 0, Col: 5}) {
		t.Fatalf("cursor pos = %+v", got)
	}
}
