package stack

import (
	"fmt"
	"github.com/goplus/ixgo/internal/ssalink"
	"reflect"

	"github.com/goplus/ixgo/internal/hostbind"
	"github.com/goplus/ixgo/load"
	"golang.org/x/tools/go/ssa"
)

func (b *compilation) linkedFunction(fn *ssa.Function, link *load.LinkSym) reflect.Value {
	target := b.hostBindings().LinkFunction(link.Linkname)
	if !target.IsValid() {
		if linked := b.links.SourceFunction(link.Linkname); linked != nil {
			if v, ok := b.externalFunction(linked); ok {
				target = v
			} else if len(linked.Blocks) > 0 || b.links.Function(linked) != nil {
				target = b.reserve(linked).MakeFunction(b.functionType(linked), nil)
			}
		}
	}
	if target.Kind() != reflect.Func || target.IsNil() {
		panic(fmt.Errorf("unresolved //go:linkname %s", link))
	}
	// The Go toolchain resolves linkname by symbol name. Keep private runtime
	// types opaque and adapt only at the reflect call boundary.
	v, err := hostbind.AdaptLinkCall(target, b.functionType(fn), link)
	if err != nil {
		panic(err)
	}
	return v
}

func (b *compilation) functionType(fn *ssa.Function) reflect.Type {
	t := b.runtimeType(fn.Signature)
	if recv := fn.Signature.Recv(); recv != nil {
		return hostbind.WithReceiver(t, b.runtimeType(recv.Type()))
	}
	return t
}

func (b *compilation) linkedGlobal(g *ssa.Global, link *load.LinkSym) reflect.Value {
	name := link.Linkname
	key := name.PkgPath + "." + name.Name
	v, found := b.external(key)
	if !found {
		v = b.hostBindings().InstalledGlobal(name.PkgPath, name.Name)
	}
	target := b.links.SourceGlobal(name)
	if (v.IsValid() || ssalink.GlobalInitialized(target)) && ssalink.GlobalInitialized(g) {
		panic(fmt.Errorf("duplicated definition of symbol %s, from %s and %s", key, link.PkgPath, name.PkgPath))
	}
	if !v.IsValid() && target != nil {
		if addr, ok := b.global(target); ok {
			v = reflect.ValueOf(addr)
		}
	}
	want := b.runtimeType(g.Type())
	if !v.IsValid() && name.PkgPath == g.Pkg.Pkg.Path() && name.Name == ".inittask" {
		// The interpreter executes SSA init directly and has no native init task.
		return reflect.New(want.Elem())
	}
	if !v.IsValid() || !hostbind.SameLinkLayout(v.Type(), want) {
		panic(fmt.Errorf("unresolved or incompatible //go:linkname %s", link))
	}
	return hostbind.RetypeLinkValue(v, want)
}
