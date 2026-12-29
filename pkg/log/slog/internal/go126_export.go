//go:build go1.26
// +build go1.26

package internal

import (
	q "github.com/goplus/ixgo/x/log/slog"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

// Bind through x/log/slog, which can access its implementation-only packages.
func init() {
	reg.RegisterPackage(&reg.Package{
		Name:       "internal",
		Path:       "log/slog/internal",
		Deps:       map[string]string{},
		Interfaces: map[string]reflect.Type{},
		NamedTypes: map[string]reflect.Type{},
		AliasTypes: map[string]reflect.Type{},
		Vars: map[string]reflect.Value{
			"IgnorePC": reflect.ValueOf(q.InternalIgnorePC),
		},
		Funcs:         map[string]reflect.Value{},
		TypedConsts:   map[string]reg.TypedConst{},
		UntypedConsts: map[string]reg.UntypedConst{},
	})
}
