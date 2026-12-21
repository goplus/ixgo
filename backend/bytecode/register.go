//go:build !ixgo_legacy_stack

package bytecode

import (
	"github.com/goplus/ixgo"
	"golang.org/x/tools/go/ssa"
)

type registeredBackend struct{}

func init() { ixgo.RegisterBackend("bytecode", registeredBackend{}) }

func (registeredBackend) Compile(ctx *ixgo.Context, pkg *ssa.Package, opts ixgo.CompileOptions) (*ixgo.BackendRuntime, error) {
	c := &Compiler{ctx: ctx, Config: opts.Config, ResolveHost: opts.ResolveHost, funcHook: opts.FuncHook}
	return c.Compile(pkg)
}

func (registeredBackend) NewREPLSession(ctx *ixgo.Context) (ixgo.REPLSession, error) {
	return &replSession{ctx: ctx}, nil
}

type replSession struct {
	ctx   *ixgo.Context
	state *replRevision
}

func (s *replSession) RunRevision(pkg *ssa.Package, opts ixgo.REPLOptions) (*ixgo.BackendRuntime, error) {
	i, next, err := runREPL(s.ctx, pkg, s.state, opts.Config, opts.ResolveHost, opts.FuncHook, opts.Capture)
	if err != nil {
		return nil, err
	}
	if !i.Exited() {
		s.state = next
	}
	return i, nil
}

func (s *replSession) LookupSymbol(member ssa.Member) (ixgo.Value, bool) {
	if s.state == nil {
		return nil, false
	}
	return s.state.LookupSymbol(member)
}
