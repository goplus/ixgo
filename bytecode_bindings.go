//go:build instruction

package ixgo

import "go/types"

// bytecodeBindings holds the executable method index shared with the linker.
// A non-nil map also identifies linked programs that define no methods.
type bytecodeBindings struct {
	loadedMethods map[string]*function
}

func (b *bytecodeBindings) hasLoadedBytecode() bool { return b.loadedMethods != nil }

func bytecodeMethodKey(t types.Type, name string) string {
	return types.TypeString(t, func(p *types.Package) string { return p.Path() }) + "." + name
}
func (o *bytecodeBindings) lookupBytecodeMethod(method *types.Func) *function {
	if len(o.loadedMethods) != 0 {
		if recv := method.Signature().Recv(); recv != nil {
			return o.loadedMethods[bytecodeMethodKey(recv.Type(), method.Name())]
		}
	}
	return nil
}
