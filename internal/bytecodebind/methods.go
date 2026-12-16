package bytecodebind

import (
	"fmt"
	"go/types"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/interp"
	"golang.org/x/tools/go/types/typeutil"
)

type methodIndex struct{ receivers *typeutil.Map }

func (m methodIndex) lookup(recv types.Type, name string) *interp.Function {
	if set := m.receivers.At(recv); set != nil {
		return set.(map[string]*interp.Function)[name]
	}
	return nil
}

func (m methodIndex) add(recv types.Type, name string, fn *interp.Function) {
	set, _ := m.receivers.At(recv).(map[string]*interp.Function)
	if set == nil {
		set = make(map[string]*interp.Function)
		m.receivers.Set(recv, set)
	}
	set[name] = fn
}

// Build the declaration index before resolving any runtime types. Creating a
// reflection type can immediately request code for its method set.
func prepareMethods(p *bc.Program, dec *bc.TypeDecoder, funcs []*interp.Function) (methodIndex, error) {
	index := methodIndex{new(typeutil.Map)}
	for j, f := range p.Functions {
		if f.Signature == 0 {
			if f.InterfaceThunk {
				return index, fmt.Errorf("bytecodebind: missing interface thunk signature for %s", f.Name)
			}
			continue
		}
		t, err := dec.Type(f.Signature)
		if err != nil {
			return index, err
		}
		sig, ok := t.(*types.Signature)
		if !ok {
			return index, fmt.Errorf("bytecodebind: invalid signature for %s", f.Name)
		}
		if f.InterfaceThunk && (sig.Params().Len() == 0 || !types.IsInterface(sig.Params().At(0).Type())) {
			return index, fmt.Errorf("bytecodebind: invalid interface thunk signature for %s", f.Name)
		}
		funcs[j].Metadata.Signature = sig
		if recv := sig.Recv(); recv != nil && f.Env == 0 {
			index.add(recv.Type(), f.Name, funcs[j])
		}
	}
	declared := methodIndex{new(typeutil.Map)}
	for _, m := range p.Methods {
		t, err := dec.Type(m.Type)
		if err != nil {
			return index, err
		}
		fn := funcs[m.Function-1]
		sig := fn.Metadata.Signature
		if t == nil || m.Name == "" || sig == nil || fn.Env != 0 || fn.Args != sig.Params().Len()+1 || fn.Results != sig.Results().Len() {
			return index, fmt.Errorf("bytecodebind: invalid method layout for %v.%s", t, m.Name)
		}
		if recv := sig.Recv(); recv != nil && !types.Identical(t, recv.Type()) {
			return index, fmt.Errorf("bytecodebind: invalid receiver for %v.%s", t, m.Name)
		}
		if declared.lookup(t, m.Name) != nil {
			return index, fmt.Errorf("bytecodebind: duplicate method %v.%s", t, m.Name)
		}
		declared.add(t, m.Name, fn)
		index.add(t, m.Name, fn)
	}
	return index, nil
}
