package api_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"
)

// TestClassfileIsWiringOnly guards the split between host wiring (classfile.go)
// and the module's XGo API (<module>.go). Public API methods and extra
// declarations belong in <module>.go.
func TestClassfileIsWiringOnly(t *testing.T) {
	for _, mod := range []string{"ndor", "turtle", "flow"} {
		path := filepath.Join(mod, "classfile.go")
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				switch d.Tok {
				case token.IMPORT:
				case token.CONST:
					for _, spec := range d.Specs {
						for _, name := range spec.(*ast.ValueSpec).Names {
							if name.Name != "XGoPackage" {
								t.Errorf("%s: const %s belongs in %s.go; classfile.go is host wiring only", path, name.Name, mod)
							}
						}
					}
				case token.TYPE:
					for _, spec := range d.Specs {
						ts := spec.(*ast.TypeSpec)
						if ts.Name.Name != "App" {
							t.Errorf("%s: type %s belongs in %s.go; classfile.go only declares App", path, ts.Name.Name, mod)
							continue
						}
						st, ok := ts.Type.(*ast.StructType)
						if !ok {
							t.Errorf("%s: App must be a struct of embedded bases; add API to %s.go", path, mod)
							continue
						}
						for _, field := range st.Fields.List {
							if len(field.Names) > 0 {
								t.Errorf("%s: App holds named field %s; keep per-run state in classfile.App", path, field.Names[0].Name)
							}
						}
					}
				default:
					t.Errorf("%s: unexpected %s declaration; classfile.go is host wiring only", path, d.Tok)
				}
			case *ast.FuncDecl:
				if d.Recv == nil {
					if d.Name.Name != "XGot_App_Main" {
						t.Errorf("%s: func %s belongs in %s.go; classfile.go is host wiring only", path, d.Name.Name, mod)
					}
					continue
				}
				if d.Name.IsExported() {
					t.Errorf("%s: exported method %s belongs in %s.go; classfile.go is host wiring only", path, d.Name.Name, mod)
				}
			}
		}
	}
}
