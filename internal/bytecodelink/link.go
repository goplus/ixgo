package bytecodelink

import (
	"fmt"
	"go/types"
	"go/version"
	"reflect"
	"runtime"
	"strings"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/bytecodebind"
	"github.com/goplus/ixgo/internal/hostbind"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/reg"
)

type Host struct {
	Config                   interp.Config
	Import                   func(string) error // optional loader for recorded host packages
	Installed                func(string) (*reg.Package, bool)
	ReflectType              func(types.Type) (reflect.Type, bool)
	External, LookupExternal func(string) (reflect.Value, bool)
	ExternalMethod           func(reflect.Type, string) (reflect.Value, bool)
	ExternalVersion          func() uint64
}

func Bind(p *bc.Program, dec *bc.TypeIndex, host Host, configure func(*bytecodebind.Options)) (*interp.Interp, error) {
	if p.GOOS != runtime.GOOS || p.GOARCH != runtime.GOARCH || p.Compiler != runtime.Compiler || !compatibleVersion(p.GoVersion, runtime.Version()) {
		return nil, fmt.Errorf("bytecode: incompatible runtime %s/%s %s %s", p.GOOS, p.GOARCH, p.Compiler, p.GoVersion)
	}
	if host.Import != nil {
		for _, pkg := range p.Packages {
			if pkg.Host {
				if err := host.Import(pkg.Path); err != nil {
					return nil, fmt.Errorf("bytecode: host package %s: %w", pkg.Path, err)
				}
			}
		}
	}
	external := host.External
	resolver := hostbind.Resolver{External: external, Installed: host.Installed, ReflectType: host.ReflectType}
	source := make(map[string]bool)
	for _, pkg := range p.Packages {
		source[pkg.Path] = !pkg.Host
	}
	externals := make(map[string]bc.External, len(p.Externals))
	for _, e := range p.Externals {
		externals[e.Symbol] = e
	}
	globals := make(map[string]reflect.Value)
	for _, g := range p.Globals {
		if !g.Host {
			continue
		}
		pkgPath, name, ok := splitSymbol(g.Name)
		if ok {
			globals[g.Name] = resolver.InstalledGlobal(pkgPath, name)
		}
	}
	opts := bytecodebind.Options{
		Config: host.Config, ResolveType: host.ReflectType, Debug: host.Config.Debug,
		ExternalMethod: host.ExternalMethod, DirectMethod: reg.LookupDirectCallMethod,
		MethodVersion: func() uint64 { return host.ExternalVersion() + reg.DirectCallMethodVersion() },
		LinkHost:      resolver.LinkFunction,
		ResolveDirect: func(symbol string, sig *types.Signature) (reg.DirectCallAdapter, bool) {
			if _, ok := external(symbol); ok || externals[symbol].Link {
				return nil, false
			}
			a, ok := reg.LookupDirectCall(symbol)
			return a, ok && hostbind.DirectCallTypesCompatible(func(path string) bool { return source[path] }, sig)
		},
		ResolveValue: func(v bc.Value) (interp.Value, error) {
			if v.Kind == bc.ValueGlobal {
				if addr := globals[v.Text]; addr.IsValid() {
					return addr.Interface(), nil
				}
				if addr, ok := host.LookupExternal(v.Text); ok {
					return addr.Interface(), nil
				}
			}
			return nil, fmt.Errorf("bytecode: unresolved %s %q", v.Kind, v.Text)
		},
		ResolveGlobal: func(name string) (reflect.Value, bool) {
			if v, ok := external(name); ok {
				return v, true
			}
			if path, key, ok := splitSymbol(name); ok {
				v := resolver.InstalledGlobal(path, key)
				return v, v.IsValid()
			}
			return reflect.Value{}, false
		},
		ResolveOverride: external,
		ResolveHost: func(symbol string) (reflect.Value, bool) {
			if v, ok := external(symbol); ok {
				return v, true
			}
			e, ok := externals[symbol]
			if !ok || e.Link {
				return reflect.Value{}, false
			}
			var recv types.Type
			if e.Receiver != 0 {
				var err error
				recv, err = dec.Type(e.Receiver)
				if err != nil {
					return reflect.Value{}, false
				}
			}
			return resolver.InstalledFunction(e.Package, e.Name, recv)
		},
	}
	if configure != nil {
		configure(&opts)
	}
	return bytecodebind.BindValidated(p, dec, opts)
}

func compatibleVersion(a, b string) bool {
	stable := func(v string) bool {
		return version.IsValid(v) && strings.Trim(strings.TrimPrefix(v, "go"), "0123456789.") == ""
	}
	return a == b || stable(a) && stable(b) && version.Lang(a) == version.Lang(b)
}

func splitSymbol(symbol string) (string, string, bool) {
	i := strings.LastIndexByte(symbol, '.')
	if i < 0 {
		return "", "", false
	}
	return symbol[:i], symbol[i+1:], true
}
