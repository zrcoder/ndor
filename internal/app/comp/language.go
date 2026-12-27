package comp

import (
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

func xgoLanguage(completions []editor.Completion) *editor.Language {
	tok := xgoLexer(xgoWords(completions))
	// Shallow-copy Go's metadata; LanguageNamed returns a shared instance.
	lang := *editor.LanguageNamed("go")
	lang.Name, lang.Tokenizer = "XGo", xgoHighlight(tok)
	return &lang
}

func xgoLexer(words map[string]editor.TokenKind) editor.Tokenizer {
	tok, err := editor.NewLexer(editor.LexerRules{
		LineComments:  []string{"//"},
		BlockComments: [][2]string{{"/*", "*/"}},
		Strings: []editor.StringRule{
			{Open: `"`, Close: `"`, Prefix: "py", Escape: '\\'},
			{Open: `"`, Close: `"`, Prefix: "c", Escape: '\\'},
			{Open: `"`, Close: `"`, Prefix: "C", Escape: '\\'},
			{Open: `"`, Close: `"`, Escape: '\\', InterpolationOpen: "${", InterpolationClose: "}"},
			{Open: "`", Close: "`", Multiline: true},
			{Open: `'`, Close: `'`, Escape: '\\'},
		},
		Words:     words,
		Calls:     true,
		Operators: "+-*/%=&|^!<>~?:@",
	})
	if err != nil {
		panic(err)
	}
	return tok
}

func xgoWords(completions []editor.Completion) map[string]editor.TokenKind {
	words := map[string]editor.TokenKind{}
	add := func(k editor.TokenKind, list string) {
		for w := range strings.FieldsSeq(list) {
			words[w] = k
		}
	}
	add(editor.TokenKeyword, "break case chan const continue default defer else fallthrough for func go goto if import interface map package range return select struct switch type var in")
	add(editor.TokenType, "any bool byte comparable complex64 complex128 error float32 float64 int int8 int16 int32 int64 rune string uint uint8 uint16 uint32 uint64 uintptr")
	add(editor.TokenConstant, "true false nil iota")
	add(editor.TokenFunction, "append cap clear close complex copy delete imag len make max min new panic print println real recover echo printf sprint sprintln sprintf")
	for _, c := range completions {
		k := c.Kind.Token()
		if c.Kind == editor.CompletionVariable {
			k = editor.TokenConstant
		}
		words[c.Label] = k
	}
	return words
}

func xgoHighlight(tok editor.Tokenizer) editor.Tokenizer {
	// Color statement-leading commands as functions; keep assignment left sides plain.
	return editor.TokenizerFunc(func(line string, state uint64, dst []editor.Token) ([]editor.Token, uint64) {
		n0 := len(dst)
		tokens, next := tok.Tokenize(line, state, dst)
		toks := tokens[n0:]
		prev, start, base := 0, 0, 0
		for i, tk := range toks {
			if tk.Kind == editor.TokenPunctuation && line[prev:tk.End] == ";" {
				highlightStmt(line, toks[start:i], base)
				start, base = i+1, tk.End
			}
			prev = tk.End
		}
		highlightStmt(line, toks[start:], base)
		return tokens, next
	})
}

// base is ts's starting byte offset in line.
func highlightStmt(line string, ts []editor.Token, base int) {
	prev := base
	for i, tk := range ts {
		s := line[prev:tk.End]
		prev = tk.End
		if tk.Kind != editor.TokenOperator || !isAssignOp(s) {
			continue
		}
		for j := range i {
			if k := ts[j].Kind; k == editor.TokenConstant || k == editor.TokenFunction {
				ts[j].Kind = editor.TokenText
			}
		}
		break
	}
	first := 0
	for first < len(ts) && ts[first].Kind == editor.TokenText {
		first++
	}
	if first == len(ts) || ts[first].Kind != editor.TokenVariable {
		return
	}
	next := first + 1
	for next < len(ts) && ts[next].Kind == editor.TokenText {
		next++
	}
	if next == len(ts) || (ts[next].Kind != editor.TokenOperator && ts[next].Kind != editor.TokenPunctuation) {
		ts[first].Kind = editor.TokenFunction
	}
}

func isAssignOp(s string) bool {
	return s == ":=" || s == "=" || s == "<<=" || s == ">>=" || s == "&^=" ||
		(len(s) == 2 && s[1] == '=' && strings.IndexByte("+-*/%&|^", s[0]) >= 0)
}
