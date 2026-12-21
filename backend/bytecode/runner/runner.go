// Package runner links and executes trusted ixgo bytecode without a source compiler.
package runner

import (
	"context"
	"fmt"
	"go/types"
	"io"
	"os"
	"reflect"

	"github.com/goplus/ixgo/backend/bytecode/file"
	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/bytecodelink"
	"github.com/goplus/ixgo/internal/hostbind"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/reg"
)

// Config configures the shared bytecode interpreter.
type Config = interp.Config

// Interp is the shared interpreter returned by Link.
type Interp = interp.Interp

// Link validates p and resolves the host bindings used by the artifact. It
// returns an interpreter before package initialization. Call RunInit once
// before calling RunMain or RunFunc. config.DisableRecover must match the
// artifact's structural mode; the remaining runtime settings come from config.
func Link(p *file.Program, config Config) (*Interp, error) {
	dec, err := bc.ValidateTypes(p)
	if err != nil {
		return nil, err
	}
	return LinkWithTypes(p, config, dec)
}

// LinkWithTypes links p with a type decoder already produced by file.ReadWithTypes.
func LinkWithTypes(p *file.Program, config Config, dec *file.Decoder) (*Interp, error) {
	if p == nil {
		return nil, fmt.Errorf("bytecode: nil program")
	}
	if dec == nil {
		return nil, fmt.Errorf("bytecode: nil type decoder")
	}
	if config.DisableRecover != (p.Mode&bc.ModeDisableRecover != 0) {
		return nil, fmt.Errorf("bytecode: incompatible structural mode")
	}
	return bytecodelink.Bind(p, &dec.TypeIndex, bytecodelink.Host{
		Config:    config,
		Installed: reg.LookupPackage, ReflectType: reflectType,
		External: reg.LookupExternal, LookupExternal: reg.LookupExternal, ExternalMethod: func(t reflect.Type, n string) (reflect.Value, bool) {
			return hostbind.LookupExternalMethod(t, n, reg.LookupExternal)
		}, ExternalVersion: reg.ExternalVersion,
	}, nil)
}

// Run links p against the registered host packages and runs init and main.
// It temporarily sets os.Args. Callers must coordinate other access to it.
func Run(ctx context.Context, p *file.Program, name string, args []string, output io.Writer) (int, error) {
	return RunWithTypes(ctx, p, nil, name, args, output)
}

// RunWithTypes runs an artifact using a previously validated type decoder.
func RunWithTypes(ctx context.Context, p *file.Program, dec *file.Decoder, name string, args []string, output io.Writer) (int, error) {
	if p == nil {
		return 2, fmt.Errorf("bytecode: nil program")
	}
	var i *Interp
	var err error
	config := Config{CallForPool: 64, Output: output, DisableRecover: p.Mode&bc.ModeDisableRecover != 0}
	if dec == nil {
		i, err = Link(p, config)
	} else {
		i, err = LinkWithTypes(p, config, dec)
	}
	if err != nil {
		return 2, err
	}
	return i.RunProgram(ctx, func() func() {
		old := os.Args
		os.Args = append([]string{name}, args...)
		return func() { os.Args = old }
	})
}

func reflectType(t types.Type) (reflect.Type, bool) {
	t = types.Unalias(t)
	ptr, pointer := t.(*types.Pointer)
	if pointer {
		t = types.Unalias(ptr.Elem())
	}
	named, ok := t.(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return nil, false
	}
	pkg, ok := reg.LookupPackage(named.Obj().Pkg().Path())
	if !ok {
		return nil, false
	}
	name := named.Obj().Name()
	for _, table := range []map[string]reflect.Type{pkg.NamedTypes, pkg.AliasTypes, pkg.Interfaces} {
		if rt := table[name]; rt != nil {
			if pointer {
				rt = reflect.PointerTo(rt)
			}
			return rt, true
		}
	}
	return nil, false
}
