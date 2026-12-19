package bytecode

import (
	"go/types"
	"maps"
	"slices"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"golang.org/x/tools/go/ssa"
)

func (s *sourceCompiler) lowerMainMembers() {
	pkg := s.pkg
	for _, name := range slices.Sorted(maps.Keys(pkg.Members)) {
		member := pkg.Members[name]
		out := bc.Member{Package: pkg.Pkg.Path(), Name: name}
		if fn, ok := member.(*ssa.Function); ok {
			if fn.TypeParams().Len() == 0 || len(fn.TypeArgs()) != 0 {
				if len(fn.Blocks) != 0 {
					s.body(fn)
					s.types.Add(fn.Signature)
				} else if pkg.Pkg.Scope().Lookup(name) != nil {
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
		default:
			continue
		}
		s.program.Members = append(s.program.Members, out)
	}
}

// Published signatures, types, and globals can expose methods even when SSA has
// no corresponding interface conversion. The encoder already visits their
// component types, including embedded fields and method signatures.
func (s *sourceCompiler) lowerSymbolMethods() {
	for id := bc.TypeID(1); ; id++ {
		t := s.types.Type(id)
		if t == nil || s.types.Err() != nil {
			break
		}
		if n, ok := t.(*types.Named); ok {
			s.methods(n)
			s.methods(types.NewPointer(n))
		}
	}
}
