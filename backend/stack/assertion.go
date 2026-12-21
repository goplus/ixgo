package stack

import (
	"fmt"
	"go/types"
	"reflect"
)

func (b *compilation) assertionError(asserted types.Type, target, source, actual reflect.Type) string {
	actualType, known := b.record.LookupTypes(actual)
	if iface, ok := asserted.Underlying().(*types.Interface); ok {
		if known {
			if missing, _ := types.MissingMethod(actualType, iface, true); missing != nil {
				return fmt.Sprintf("interface conversion: %v is not %v: missing method %s", actual, asserted, missing.Name())
			}
		} else if actual.NumMethod() == 0 && iface.NumMethods() != 0 {
			return fmt.Sprintf("interface conversion: %v is not %v: missing method %s", actual, asserted, iface.Method(0).Name())
		}
	} else if known && target.Name() != "" && target.Name() == actual.Name() && target.PkgPath() == actual.PkgPath() {
		a, aok := types.Unalias(asserted).(*types.Named)
		v, vok := types.Unalias(actualType).(*types.Named)
		if aok && vok && a.Obj().Parent() != v.Obj().Parent() {
			return fmt.Sprintf("interface conversion: %v is %v, not %v (types from different scopes)", source, actual, target)
		}
	}
	return ""
}
