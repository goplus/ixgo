// Package bytecode loads bytecode artifacts into the shared interpreter.
// Source compilation uses the existing instruction-tagged ixgo exporter.
package bytecode

import (
	"fmt"
	"go/version"
	"io"
	"reflect"
	"runtime"
	"strings"

	"github.com/goplus/ixgo"
	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/bytecodebind"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/reflectx"
)

// Compiler compiles or loads bytecode using a context's host packages.
type Compiler struct {
	ctx *ixgo.Context
	// Config controls execution in the resulting interpreter.
	Config interp.Config
	// ResolveHost optionally supplies host function values by artifact symbol.
	ResolveHost func(string) (reflect.Value, bool)
}

// NewCompiler creates a bytecode compiler for ctx.
func NewCompiler(ctx *ixgo.Context) *Compiler {
	return &Compiler{ctx: ctx, Config: interp.Config{CallForPool: 64,
		DisableRecover:                 ctx.Mode&ixgo.DisableRecover != 0,
		DisableDynamicFuncCallAnalysis: ctx.Mode&ixgo.DisableDynamicFuncCallAnalysis != 0,
		EnablePrintAny:                 ctx.Mode&ixgo.EnablePrintAny != 0,
	}}
}

// Load reads and links a trusted artifact. Call RunInit before running package code.
func (c *Compiler) Load(r io.Reader) (*interp.Interp, error) {
	p, err := bc.Read(r, true)
	if err != nil {
		return nil, err
	}
	if err := bc.Validate(&p); err != nil {
		return nil, err
	}
	if p.GOOS != runtime.GOOS || p.GOARCH != runtime.GOARCH || p.Compiler != runtime.Compiler || !compatibleVersion(p.GoVersion, runtime.Version()) {
		return nil, fmt.Errorf("bytecode: incompatible runtime %s/%s %s %s", p.GOOS, p.GOARCH, p.Compiler, p.GoVersion)
	}
	loader := c.ctx.Loader
	for _, pkg := range p.Packages {
		if pkg.Host {
			if _, err := loader.Import(pkg.Path); err != nil {
				return nil, fmt.Errorf("bytecode: host package %s: %w", pkg.Path, err)
			}
		}
	}
	externals := make(map[string]bc.External, len(p.Externals))
	for _, e := range p.Externals {
		externals[e.Symbol] = e
	}
	dec, err := bc.NewTypeDecoder(p.Types)
	if err != nil {
		return nil, err
	}
	return bytecodebind.Bind(&p, bytecodebind.Options{
		Config: c.Config, ResolveType: loader.LookupReflect,
		ResolveHost: func(symbol string) (reflect.Value, bool) {
			if resolve := c.ResolveHost; resolve != nil {
				if v, ok := resolve(symbol); ok {
					return v, true
				}
			}
			e, ok := externals[symbol]
			if !ok {
				return reflect.Value{}, false
			}
			if e.Receiver != 0 {
				if t, err := dec.Type(e.Receiver); err == nil {
					if rt, ok := loader.LookupReflect(t); ok {
						if m, ok := reflectx.MethodByName(rt, e.Name); ok {
							return m.Func, true
						}
					}
				}
				return reflect.Value{}, false
			}
			if pkg, ok := loader.Installed(e.Package); ok {
				v, ok := pkg.Funcs[e.Name]
				return v, ok
			}
			return reflect.Value{}, false
		},
	})
}

func compatibleVersion(a, b string) bool {
	stable := func(v string) bool {
		return version.IsValid(v) && strings.Trim(strings.TrimPrefix(v, "go"), "0123456789.") == ""
	}
	return a == b || stable(a) && stable(b) && version.Lang(a) == version.Lang(b)
}
