package load

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestLinknameWithoutObjectResolution(t *testing.T) {
	const source = `package p
import _ "unsafe"
//go:linkname f other.F
func f()
//go:linkname b other.B
var a,b int
type T int
func (T) m() {}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "patch.go", source, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	links, err := ParseLinkname(fset, "p", []*ast.File{file})
	if err != nil || len(links) != 2 {
		t.Fatalf("links=%v err=%v", links, err)
	}
	if links[0].Name != "f" || links[0].Kind != ast.Fun || links[1].Name != "b" || links[1].Kind != ast.Var {
		t.Fatalf("wrong link declarations: %+v, %+v", links[0], links[1])
	}
	for _, name := range []string{"m", "T", "missing"} {
		if kind := linkDeclKind(file, name); kind != ast.Bad {
			t.Errorf("%s: got %v", name, kind)
		}
	}
}
