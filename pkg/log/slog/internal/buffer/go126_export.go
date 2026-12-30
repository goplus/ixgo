//go:build go1.26
// +build go1.26

package buffer

import (
	q "github.com/goplus/ixgo/x/log/slog"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

// Bind through x/log/slog, which can access its implementation-only packages.
func init() {
	reg.RegisterPackage(&reg.Package{
		Name:     "buffer",
		Path:     "log/slog/internal/buffer",
		HostPath: "github.com/goplus/ixgo/x/log/slog/internal/buffer",
		Deps: map[string]string{
			"sync": "sync",
		},
		Interfaces: map[string]reflect.Type{},
		NamedTypes: map[string]reflect.Type{
			"Buffer": reflect.TypeOf((*q.Buffer)(nil)).Elem(),
		},
		AliasTypes: map[string]reflect.Type{},
		Vars:       map[string]reflect.Value{},
		Funcs: map[string]reflect.Value{
			"New": reflect.ValueOf(q.NewBuffer),
		},
		TypedConsts:   map[string]reg.TypedConst{},
		UntypedConsts: map[string]reg.UntypedConst{},
	})
}
