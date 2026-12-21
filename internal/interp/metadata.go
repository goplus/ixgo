package interp

import (
	"go/ast"
	"go/token"
	"go/types"
	"regexp"
	"strings"
)

var ssaFuncIndex = regexp.MustCompile(`\$(\d+)`)

// FormatRuntimeName converts an SSA function name to the naming convention
// used by the Go runtime. It returns whether the name identifies generated code.
func FormatRuntimeName(name string, interfaceThunk bool) (string, bool) {
	name = ssaFuncIndex.ReplaceAllString(name, ".func$1")
	if strings.HasPrefix(name, "(") {
		if pos := strings.LastIndex(name, ")"); pos >= 0 {
			recv := name[1:pos]
			if strings.HasPrefix(recv, "*") {
				if dot := strings.LastIndex(recv, "."); dot >= 0 {
					recv = recv[1:dot+1] + "(*" + recv[dot+1:] + ")"
				}
			}
			name = recv + name[pos+1:]
		}
	}
	if strings.HasSuffix(name, "$bound") {
		return name[:len(name)-len("$bound")] + "-fm", true
	}
	if strings.HasSuffix(name, "$thunk") {
		name = name[:len(name)-len("$thunk")]
		if strings.HasPrefix(name, "struct{") || interfaceThunk {
			return name, true
		}
	}
	return name, false
}

// DeclarationPos returns the declaration position containing pos. SSA usually
// reports the first body instruction, while runtime.Func.Entry reports the
// function declaration. It falls back to pos for generated or unavailable code.
func DeclarationPos(files []*ast.File, name string, pos token.Pos) token.Pos {
	best := token.NoPos
	for _, file := range files {
		ast.Inspect(file, func(node ast.Node) bool {
			decl, ok := node.(*ast.FuncDecl)
			if !ok || decl.Name == nil || decl.Name.Name != name || pos < decl.Pos() || pos > decl.End() {
				return true
			}
			if best == token.NoPos || decl.Pos() > best {
				best = decl.Pos()
			}
			return false
		})
	}
	if best != token.NoPos {
		return best
	}
	// fn.Pos can point at the body or an SSA-generated position. A unique
	// source declaration still gives runtime.Func.Entry its Go-compatible line.
	if !strings.Contains(name, "$") {
		for _, file := range files {
			var found token.Pos
			ast.Inspect(file, func(node ast.Node) bool {
				decl, ok := node.(*ast.FuncDecl)
				if ok && decl.Name != nil && decl.Name.Name == name {
					found = decl.Pos()
					return false
				}
				return true
			})
			if found != token.NoPos {
				return found
			}
		}
	}
	return pos
}

// DebugRef describes a source observation made by a bound instruction.
type DebugRef struct {
	Function string
	FileSet  *token.FileSet
	Pos      token.Pos
	Object   types.Object
	Expr     ast.Expr
	IsAddr   bool
	Value    Value
}
