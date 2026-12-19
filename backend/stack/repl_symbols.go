package stack

import (
	"go/types"
	"reflect"

	"golang.org/x/tools/go/ssa"
)

// LookupSymbol returns the runtime value of a member in this REPL compilation.
// Globals retain their address; constants retain their exact Go constant value.
func (b *compilation) LookupSymbol(member ssa.Member) (any, bool) {
	if member == nil || member.Package() == nil || member.Package().Prog != b.prog {
		return nil, false
	}
	switch m := member.(type) {
	case *ssa.NamedConst:
		return m.Value.Value, true
	case *ssa.Global:
		return b.global(m)
	case *ssa.Type:
		t := m.Type()
		if g, ok := t.(interface {
			TypeParams() *types.TypeParamList
			TypeArgs() *types.TypeList
		}); ok && g.TypeParams().Len() > g.TypeArgs().Len() {
			return nil, false
		}
		rt, _ := b.record.ToType(t)
		return rt, rt != nil
	case *ssa.Function:
		if uninstantiated(m) {
			return nil, false
		}
		if f := b.functions[m]; f != nil && b.started[m] {
			return f.MakeFunction(b.runtimeType(m.Signature), nil).Interface(), true
		}
		if len(m.Blocks) == 0 {
			// Frame-aware execution hooks are not Go values of the source signature.
			if v, ok := b.host(m); ok && v.IsValid() && v.Kind() == reflect.Func && v.Type() == b.runtimeType(m.Signature) {
				return v.Interface(), true
			}
		}
	}
	return nil, false
}
