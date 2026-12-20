// Package flow compiles XGo diagram code.
package flow

import (
	"regexp"
	"strings"

	flowlib "github.com/zrcoder/ndor/internal/core/flow"
	"github.com/zrcoder/ndor/internal/core/flow/xgo"
	"github.com/zrcoder/ndor/internal/core/xgoerr"
)

// Diagram is a compiled flow, drawn by the workspace and saved as SVG.
type Diagram struct {
	*flowlib.Diagram
}

// Compile runs code and lays out its diagram.
func Compile(code string) (*Diagram, *xgoerr.LineError) {
	if strings.TrimSpace(code) == "" {
		return nil, &xgoerr.LineError{Number: -1, Msg: "code is empty"}
	}
	flowlib.Reset()
	if err := xgo.Run(normalize(code)); err != nil {
		return nil, err
	}
	d, err := flowlib.Build(flowlib.Global)
	if err != nil {
		return nil, &xgoerr.LineError{Number: -1, Msg: err.Error()}
	}
	return &Diagram{Diagram: d}, nil
}

var (
	fieldAssign = regexp.MustCompile(`^(\s*[A-Za-z_]\w*)\.([a-z]\w*)(\s*=)`)
	// chainCall rewrites the fluent setters. shortcut: it also matches inside
	// string literals; make it string-aware if labels ever contain ".style(".
	chainCall   = regexp.MustCompile(`\.(shape|style|body|thick|dotted|bi|head|tail|fill|strokeWidth|stroke|color|opacity|arrowThick|arrowDotted|arrowBi|arrowHead|arrowTail|copy)\(`)
	styleAssign = regexp.MustCompile(`\.Style\s*=\s*\{`)
	styleCall   = regexp.MustCompile(`\.SetStyle\s*\(`)
)

// normalize rewrites the flow authoring form into XGo the interpreter accepts:
// lower-case field assignments like a.shape become a.Shape, chained setters
// like .style({...}) become .SetStyle({...}), and bare style keys like
// fill: "red" become "fill": "red".
func normalize(code string) string {
	lines := strings.Split(code, "\n")
	inStyle, depth := false, 0
	for i, line := range lines {
		line = capitalizeField(line)
		line = chainCall.ReplaceAllStringFunc(line, capitalizeCall)
		if inStyle || styleAssign.MatchString(line) || styleCall.MatchString(line) {
			line = quoteKeys(line)
			if inStyle {
				line = addStyleComma(line)
			}
			depth += braceDelta(line)
			if depth <= 0 {
				inStyle, depth = false, 0
			} else {
				inStyle = true
			}
		}
		lines[i] = line
	}
	return strings.Join(lines, "\n")
}

// capitalizeCall turns a chained method call into the exported setter name,
// e.g. .style( becomes .SetStyle(. copy() is kept as Copy().
func capitalizeCall(m string) string {
	if m == ".copy(" {
		return ".Copy("
	}
	return ".Set" + strings.ToUpper(m[1:2]) + m[2:]
}

// capitalizeField upper-cases the first letter of an assigned field; XGo
// resolves lowercase calls but not struct fields, so a.shape needs this.
func capitalizeField(line string) string {
	m := fieldAssign.FindStringSubmatchIndex(line)
	if m == nil {
		return line
	}
	start, end := m[4], m[5]
	field := line[start:end]
	return line[:start] + strings.ToUpper(field[:1]) + field[1:] + line[end:]
}

// quoteKeys quotes bare keys in one line of a style literal.
func quoteKeys(s string) string {
	var b strings.Builder
	expectKey := true
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == '"' || c == '`':
			j := i + 1
			for j < len(s) {
				if c == '"' && s[j] == '\\' {
					j += 2
					continue
				}
				if s[j] == c {
					j++
					break
				}
				j++
			}
			b.WriteString(s[i:j])
			i = j
			expectKey = false
		case c == '{' || c == ',' || c == ';':
			b.WriteByte(c)
			i++
			expectKey = true
		case c == '}':
			b.WriteByte(c)
			i++
			expectKey = false
		case c == ' ' || c == '\t' || c == '\r':
			b.WriteByte(c)
			i++
		case expectKey && isKeyStart(c):
			j := i
			for j < len(s) && isKeyPart(s[j]) {
				j++
			}
			k := j
			for k < len(s) && (s[k] == ' ' || s[k] == '\t') {
				k++
			}
			if k < len(s) && s[k] == ':' && (k+1 >= len(s) || s[k+1] != '=') {
				b.WriteByte('"')
				b.WriteString(s[i:j])
				b.WriteByte('"')
			} else {
				b.WriteString(s[i:j])
			}
			i = j
			expectKey = false
		default:
			b.WriteByte(c)
			i++
			expectKey = false
		}
	}
	return b.String()
}

func isKeyStart(c byte) bool {
	return c == '_' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}

func isKeyPart(c byte) bool {
	return isKeyStart(c) || '0' <= c && c <= '9' || c == '-'
}

// addStyleComma terminates a multi-line style entry. One-line literals do not
// need it, so its caller runs it only inside an open block.
// shortcut: a trailing // comment lands after the comma, so style lines with
// inline comments fail; upgrade to a string-aware scan if users need them.
func addStyleComma(line string) string {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || strings.HasPrefix(trimmed, "}") || strings.HasPrefix(trimmed, "//") || strings.HasSuffix(trimmed, ",") {
		return line
	}
	return line + ","
}

// braceDelta counts opening minus closing braces outside strings.
func braceDelta(s string) int {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"', '`':
			q := s[i]
			i++
			for i < len(s) {
				if q == '"' && s[i] == '\\' {
					i++
				} else if s[i] == q {
					break
				}
				i++
			}
		case '{':
			depth++
		case '}':
			depth--
		}
	}
	return depth
}
