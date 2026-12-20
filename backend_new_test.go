//go:build !ixgo_legacy_stack

package ixgo

import (
	"strings"
	"testing"

	"golang.org/x/tools/go/ssa"
)

type registryTestBackend struct{}

func (registryTestBackend) Compile(*Context, *ssa.Package, CompileOptions) (*BackendRuntime, error) {
	return nil, nil
}

func TestBackendRegistrySelection(t *testing.T) {
	var r backendRegistry
	checkError := func(name, want string) {
		t.Helper()
		if _, b, err := r.selectBackend(name); b != nil || err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("selectBackend(%q) = %v, %v; want error containing %q", name, b, err, want)
		}
	}
	checkError("", `import _ "github.com/goplus/ixgo/backend/stack"`)
	checkError("", `import _ "github.com/goplus/ixgo/backend/bytecode"`)
	b := &registryTestBackend{}
	r.register("stack", b)
	for _, name := range []string{"", "stack"} {
		if selected, got, err := r.selectBackend(name); selected != "stack" || got != b || err != nil {
			t.Fatalf("selectBackend(%q) = %q, %v, %v; want stack", name, selected, got, err)
		}
	}
	checkError("missing", `"missing" is not registered`)
	r.register("bytecode", registryTestBackend{})
	checkError("", "select Context.Backend from bytecode, stack")
}

func TestBackendRegistryRejectsInvalidRegistration(t *testing.T) {
	var r backendRegistry
	b := registryTestBackend{}
	r.register("stack", b)
	for _, tc := range []struct {
		label   string
		name    string
		backend Backend
	}{
		{"empty name", "", b},
		{"blank name", "  ", b},
		{"nil backend", "bytecode", nil},
		{"duplicate", "stack", b},
	} {
		t.Run(tc.label, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("expected registration to panic")
				}
			}()
			r.register(tc.name, tc.backend)
		})
	}
}
