package comp

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

func TestXgoLanguage(t *testing.T) {
	check := func(lang *editor.Language, line, sub string, want editor.TokenKind) {
		t.Helper()
		toks, _ := lang.Tokenizer.Tokenize(line, 0, nil)
		off, got := strings.Index(line, sub), editor.TokenInvalid
		for _, tok := range toks {
			if off >= 0 && off < tok.End {
				got = tok.Kind
				break
			}
		}
		if got != want {
			t.Errorf("%q: %q kind = %v, want %v", line, sub, got, want)
		}
	}
	lang := xgoLanguage(NdorCompletions())
	for _, tc := range []struct {
		line, sub string
		kind      editor.TokenKind
	}{
		{"color orange", "color", editor.TokenFunction},
		{"color orange", "orange", editor.TokenConstant},
		{"for i <- :5 {", "for", editor.TokenKeyword},
		{"for i <- :5 {", "<-", editor.TokenOperator},
		{"for v in xs", "in", editor.TokenKeyword},
		{"// note", "// note", editor.TokenComment},
		{`echo "a ${n+1}"`, `"a ${`, editor.TokenString},
		{`echo "a ${n+1}"`, "+", editor.TokenOperator},
		{`py"s"`, `py"s"`, editor.TokenString},
		{"func walk(n int)", "int", editor.TokenType},
		{"color := orange", "color", editor.TokenText},
		{"color == orange", "color", editor.TokenFunction},
		{"var color = 1", "var", editor.TokenKeyword},
		{"var color = 1", "color", editor.TokenText},
		{`// color := 1`, "color", editor.TokenComment},
		{"\tbranch size*ratio, angle", "branch", editor.TokenFunction},
		{"x, y := 1, 2", "x", editor.TokenVariable},
		{"i++", "i", editor.TokenVariable},
		{"lineWidth += 2", "lineWidth", editor.TokenText},
		{"lineWidth <<= 1", "lineWidth", editor.TokenText},
		{"color red; lineWidth = 1", "color", editor.TokenFunction},
		{"color red; lineWidth = 1", "lineWidth", editor.TokenText},
		{"x := 1; lineWidth := 2", "lineWidth", editor.TokenText},
	} {
		check(lang, tc.line, tc.sub, tc.kind)
	}
	check(xgoLanguage(TurtleCompletions()), "left 90", "left", editor.TokenFunction)
	check(xgoLanguage(FlowCompletions()), "direction left", "left", editor.TokenConstant)

	prefix := []editor.Token{{End: 2, Kind: editor.TokenPunctuation}}
	tokens, _ := lang.Tokenizer.Tokenize("color orange", 0, prefix)
	if len(tokens) < 2 || tokens[0] != prefix[0] || tokens[1].Kind != editor.TokenFunction || prefix[0].Kind != editor.TokenPunctuation {
		t.Fatalf("non-empty dst prefix mishandled: %+v (orig %+v)", tokens, prefix)
	}

	_, s := lang.Tokenizer.Tokenize("`raw", 0, nil)
	_, mid := lang.Tokenizer.Tokenize("// raw", s, nil)
	toks, end := lang.Tokenizer.Tokenize("end`", mid, nil)
	_, unclosed := lang.Tokenizer.Tokenize(`"unclosed`, 0, nil)
	if mid == 0 || end != 0 || unclosed != 0 || len(toks) == 0 || toks[0].Kind != editor.TokenString {
		t.Fatal("multiline string state wrong")
	}
	if goLang := editor.LanguageNamed("go"); goLang.Name != "Go" || lang.LineComment != "//" || !lang.HardTabs {
		t.Fatal("Go language mutated or metadata lost")
	}
	if got := NewWorkspace(WorkspaceConfig{}).Editor.Buffer.Language(); got == nil || got.Name != "XGo" {
		t.Fatalf("workspace language = %v, want XGo", got)
	}
}
