package bytecode

import (
	"go/types"
	"maps"
	"slices"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/typesutil"
	"golang.org/x/tools/go/ssa"
)

func (s *sourceCompiler) lowerMainMembers() {
	s.lowerPackageMembers(s.pkg, true)
}

// lowerPackageMembers lowers callable members and package state. The main
// package also records importable members for binding; imported source
// packages only need their definitions present for REPL inspection.
func (s *sourceCompiler) lowerPackageMembers(pkg *ssa.Package, record bool) {
	for _, name := range slices.Sorted(maps.Keys(pkg.Members)) {
		member := pkg.Members[name]
		out := bc.Member{Package: pkg.Pkg.Path(), Name: name}
		if fn, ok := member.(*ssa.Function); ok {
			if typesutil.IsXGoOverloadFunc(fn.Signature) {
				continue
			}
			if fn.TypeParams().Len() == 0 || len(fn.TypeArgs()) != 0 {
				if len(fn.Blocks) != 0 {
					s.body(fn)
					s.types.Add(fn.Signature)
				} else if record && pkg.Pkg.Scope().Lookup(name) != nil {
					s.external(fn)
				}
			}
			continue
		}
		// Synthetic globals such as the SSA init guard are not package symbols.
		if pkg.Pkg.Scope().Lookup(name) == nil || name == "_" {
			continue
		}
		switch m := member.(type) {
		case *ssa.Global:
			s.global(m)
			out.Kind = bc.MemberGlobal
			out.Type = s.types.Add(m.Type())
		case *ssa.NamedConst:
			out.Kind = bc.MemberConstant
			out.Type = s.types.Add(m.Type())
			out.Value = m.Value.Value.ExactString()
		case *ssa.Type:
			t := m.Type()
			if sig, ok := t.(*types.Signature); ok && typesutil.IsXGoOverloadFunc(sig) {
				continue
			}
			if g, ok := t.(interface {
				TypeParams() *types.TypeParamList
				TypeArgs() *types.TypeList
			}); ok && g.TypeParams().Len() > g.TypeArgs().Len() {
				continue
			}
			if iface, ok := t.Underlying().(*types.Interface); ok && !iface.IsMethodSet() {
				continue // Constraints have no runtime representation.
			}
			out.Kind = bc.MemberType
			out.Type = s.types.Add(t)
			if s.compiler.recordType != nil {
				s.compiler.recordType(m, out.Type)
			}
		default:
			continue
		}
		if record {
			s.program.Members = append(s.program.Members, out)
		}
	}
}

// Method bodies can introduce more types, including component types reached
// only through reflection. Visit each new type ID once as bodies are lowered.
func (s *sourceCompiler) lowerNewTypeMethods() {
	for s.types.Err() == nil {
		t := s.types.Type(s.lastMethodType + 1)
		if t == nil {
			return
		}
		s.lastMethodType++
		if n, ok := t.(*types.Named); ok {
			s.methods(n)
			s.methods(types.NewPointer(n))
		}
	}
}
