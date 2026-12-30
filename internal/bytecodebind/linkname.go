package bytecodebind

import (
	"fmt"
	"reflect"
	"strings"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/hostbind"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/reg"
)

func bindLinks(p *bc.Program, funcs []*interp.Function, dec *bc.TypeIndex, rt runtimeType, opts Options) (Options, error) {
	links := make(map[string]bc.External)
	for _, e := range p.Externals {
		if e.Link {
			links[e.Symbol] = e
		}
	}
	if len(links) == 0 {
		return opts, nil
	}
	bodies := make(map[string]int)
	for j, f := range p.Functions {
		bodies[f.Name] = j
	}
	original := opts.ResolveHost
	var linkErr error
	bound := make(map[string]reflect.Value)
	var resolve func(string, map[string]bool) (reflect.Value, bool)
	resolve = func(key string, visiting map[string]bool) (out reflect.Value, ok bool) {
		if v := bound[key]; v.IsValid() {
			return v, true
		}
		if original != nil {
			if v, ok := original(key); ok {
				return v, true
			}
		}
		e, linked := links[key]
		if !linked || visiting[key] {
			return reflect.Value{}, false
		}
		visiting[key] = true
		defer delete(visiting, key)
		name := hostbind.LinkTarget(e.Package, e.Name)
		if opts.LinkHost != nil {
			out = opts.LinkHost(name)
		}
		if !out.IsValid() {
			symbol := hostbind.LinkTargetSymbol(name)
			if j, found := bodies[symbol]; found {
				f := p.Functions[j]
				typ, err := rt(f.Signature)
				if err != nil {
					return reflect.Value{}, false
				}
				if sig := funcs[j].Metadata.Signature; sig != nil && sig.Recv() != nil {
					recv, err := runtimeReceiver(dec, rt, f.Signature)
					if err != nil {
						return reflect.Value{}, false
					}
					typ = hostbind.WithReceiver(typ, recv)
					if typ.NumIn() != f.Args {
						return reflect.Value{}, false
					}
				}
				out = funcs[j].MakeFunction(typ, nil)
			} else {
				out, _ = resolve(symbol, visiting)
			}
		}
		if out.Kind() != reflect.Func || out.IsNil() {
			return reflect.Value{}, false
		}
		want, err := rt(e.Signature)
		if err != nil {
			return reflect.Value{}, false
		}
		v, err := hostbind.AdaptLinkCall(out, want, key)
		if err != nil {
			linkErr = err
			return reflect.Value{}, false
		}
		bound[key] = v
		return v, true
	}
	for _, e := range p.Externals {
		if !e.Link {
			continue
		}
		v, ok := resolve(e.Symbol, make(map[string]bool))
		if linkErr != nil {
			return opts, linkErr
		}
		if !ok || v.Kind() != reflect.Func || v.IsNil() {
			return opts, fmt.Errorf("bytecodebind: unresolved //go:linkname %s -> %s.%s", e.Symbol, e.Package, e.Name)
		}
		bound[e.Symbol] = v
	}
	opts.ResolveHost = func(key string) (reflect.Value, bool) {
		if v := bound[key]; v.IsValid() {
			return v, true
		}
		if original != nil {
			return original(key)
		}
		return reflect.Value{}, false
	}
	return opts, nil
}

func bindGlobals(i *interp.Interp, p *bc.Program, rt runtimeType, opts Options) (map[string]interp.Value, error) {
	defs := make(map[string]bc.Global, len(p.Globals))
	values := make(map[string]interp.Value, len(p.Globals))
	active := make(map[string]bool)
	for _, g := range p.Globals {
		defs[g.Name] = g
	}
	var bind func(string) (interp.Value, error)
	bind = func(name string) (interp.Value, error) {
		if v, ok := values[name]; ok {
			return v, nil
		}
		if active[name] {
			return nil, fmt.Errorf("bytecodebind: cyclic global link %s", name)
		}
		g, ok := defs[name]
		if !ok {
			return nil, fmt.Errorf("bytecodebind: unknown global %s", name)
		}
		active[name] = true
		defer delete(active, name)
		t, err := rt(g.Type)
		if err != nil {
			return nil, err
		}
		want := reflect.PointerTo(t)
		var addr reflect.Value
		if opts.ResolveGlobal != nil {
			addr, _ = opts.ResolveGlobal(name)
		}
		if !addr.IsValid() && g.Host {
			if dot := strings.LastIndexByte(name, '.'); dot >= 0 {
				path, key := name[:dot], name[dot+1:]
				if pkg, ok := reg.LookupPackage(path); ok {
					addr = hostbind.LocalGlobal(i, pkg, key)
				}
			}
		}
		if !addr.IsValid() {
			switch {
			case g.Alias != "":
				v, err := bind(g.Alias)
				if err != nil {
					return nil, err
				}
				addr = reflect.ValueOf(v)
			case g.Binding != "" && opts.ResolveGlobal != nil:
				addr, _ = opts.ResolveGlobal(g.Binding)
			case g.External && opts.ResolveValue != nil:
				v, err := opts.ResolveValue(bc.Value{Kind: bc.ValueGlobal, Text: name})
				if err != nil {
					return nil, err
				}
				addr = reflect.ValueOf(v)
			case !g.External:
				addr = reflect.New(t)
			case g.Binding != "" && strings.HasSuffix(g.Binding, ".inittask"), strings.HasSuffix(name, ".main_inittask"):
				addr = reflect.New(t)
			}
		}
		linked := g.Alias != "" || g.Binding != ""
		if (g.Binding != "" && strings.HasSuffix(g.Binding, ".inittask")) || strings.HasSuffix(name, ".main_inittask") {
			addr = reflect.New(t)
		}
		if addr.Kind() != reflect.Pointer || addr.IsNil() || (addr.Type() != want && (!linked || !hostbind.SameLinkLayout(addr.Type(), want))) {
			return nil, fmt.Errorf("bytecodebind: unresolved or incompatible global %s; want %v", name, want)
		}
		v := hostbind.RetypeLinkValue(addr, want).Interface()
		values[name] = v
		return v, nil
	}
	for _, g := range p.Globals {
		if _, err := bind(g.Name); err != nil {
			return nil, err
		}
	}
	return values, nil
}

func runtimeReceiver(dec *bc.TypeIndex, rt runtimeType, id bc.TypeID) (reflect.Type, error) {
	recv := dec.ReceiverType(id)
	if recv == 0 {
		return nil, fmt.Errorf("missing receiver type")
	}
	return rt(recv)
}
