//go:build !ixgo_legacy_stack

package ixgo

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"sync"

	core "github.com/goplus/ixgo/internal/interp"
	"golang.org/x/tools/go/ssa"
)

// BackendRuntime is the shared execution core returned by registered backends.
type BackendRuntime = core.Interp

// CompileOptions configures the runtime and an optional host symbol resolver.
type CompileOptions struct {
	Config      InterpConfig
	ResolveHost func(string) (reflect.Value, bool)
	// FuncHook binds callbacks to a source function during compilation.
	FuncHook func(*ssa.Function) (enter, leave core.Instruction)
}

// Backend compiles SSA for a Context. A registered backend may be used by
// multiple contexts; compilation-specific state belongs to each call.
type Backend interface {
	Compile(ctx *Context, pkg *ssa.Package, opts CompileOptions) (*BackendRuntime, error)
}

// REPLBackend is a Backend that supports incremental REPL sessions.
type REPLBackend interface {
	Backend
	NewREPLSession(ctx *Context) (REPLSession, error)
}

// REPLOptions configures a single REPL revision and optional result capture.
type REPLOptions struct {
	CompileOptions
	Capture func([]reflect.Type, []Value)
}

// REPLSession owns a backend's incremental state. Failed or exited revisions
// leave the previous revision installed.
type REPLSession interface {
	RunRevision(pkg *ssa.Package, opts REPLOptions) (*BackendRuntime, error)
	LookupSymbol(member ssa.Member) (Value, bool)
}

type backendRegistry struct {
	mu       sync.RWMutex
	backends map[string]Backend
}

var registeredBackends backendRegistry

// RegisterBackend registers a backend by name, usually during package init.
// It panics for a blank name, a nil backend, or a duplicate name.
func RegisterBackend(name string, backend Backend) { registeredBackends.register(name, backend) }

func (r *backendRegistry) register(name string, backend Backend) {
	if strings.TrimSpace(name) == "" || backend == nil {
		panic("ixgo: backend registration requires a name and backend")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.backends[name]; ok {
		panic(fmt.Sprintf("ixgo: compiler backend %q is already registered", name))
	}
	if r.backends == nil {
		r.backends = make(map[string]Backend)
	}
	r.backends[name] = backend
}

func (r *backendRegistry) selectBackend(name string) (string, Backend, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if name != "" {
		if b, ok := r.backends[name]; ok {
			return name, b, nil
		}
		return name, nil, fmt.Errorf("ixgo: compiler backend %q is not registered", name)
	}
	switch len(r.backends) {
	case 0:
		return "", nil, fmt.Errorf(`ixgo: no compiler backend registered; add one of these imports:
  import _ "github.com/goplus/ixgo/backend/stack"
  import _ "github.com/goplus/ixgo/backend/bytecode"`)
	case 1:
		for name, b := range r.backends {
			return name, b, nil
		}
	}
	names := make([]string, 0, len(r.backends))
	for name := range r.backends {
		names = append(names, name)
	}
	sort.Strings(names)
	return "", nil, fmt.Errorf("ixgo: select Context.Backend from %s", strings.Join(names, ", "))
}
