package bytecode

import (
	"go/token"
	"go/types"
	"strconv"
	"strings"

	"golang.org/x/tools/go/ssa"
)

// A local declaration has a distinct SSA origin in each enclosing function
// instance. Remember that instance when spelling the type in another body.
type scopedNames struct {
	fn     *ssa.Function
	index  map[token.Pos]int
	owners map[*types.Named][]types.Type
}

func newScopedNames(nested map[*types.Named]int) *scopedNames {
	s := &scopedNames{index: map[token.Pos]int{}, owners: map[*types.Named][]types.Type{}}
	for n, i := range nested {
		s.index[n.Obj().Pos()] = i
	}
	return s
}

func (s *scopedNames) name(n *types.Named) string {
	obj := n.Obj()
	outer := s.owners[n.Origin()]
	if outer == nil && s.index[obj.Pos()] != 0 {
		for f := s.fn; f != nil; f = f.Parent() {
			if len(f.TypeArgs()) != 0 {
				if syn := f.Syntax(); syn != nil && syn.Pos() <= obj.Pos() && obj.Pos() <= syn.End() {
					outer = f.TypeArgs()
					s.owners[n.Origin()] = outer
					break
				}
			}
		}
	}
	var args []string
	for _, a := range outer {
		args = append(args, s.arg(a))
	}
	prefix := strings.Join(args, ",")
	args = nil
	for i := 0; i < n.TypeArgs().Len(); i++ {
		args = append(args, s.arg(n.TypeArgs().At(i)))
	}
	if prefix != "" && len(args) != 0 {
		prefix += ";"
	}
	prefix += strings.Join(args, ",")
	if prefix != "" {
		return obj.Name() + "[" + prefix + "]"
	}
	return obj.Name()
}

func (s *scopedNames) arg(t types.Type) string {
	t = types.Unalias(t)
	if n, ok := t.(*types.Named); ok && n.Obj().Pkg() != nil {
		p := n.Obj().Pkg()
		path := p.Path()
		if p.Name() == "main" {
			path = "main"
		}
		v := path + "." + s.name(n)
		if i := s.index[n.Obj().Pos()]; i != 0 {
			v += "·" + strconv.Itoa(i)
		}
		return v
	}
	return types.TypeString(t, nil)
}
