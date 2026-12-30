//go:build go1.26
// +build go1.26

package internal

import (
	"reflect"

	"github.com/goplus/ixgo/internal/hostbind"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackage(&reg.Package{
		Name:          "internal",
		Path:          "log/slog/internal",
		Deps:          map[string]string{},
		Interfaces:    map[string]reflect.Type{},
		NamedTypes:    map[string]reflect.Type{},
		AliasTypes:    map[string]reflect.Type{},
		LocalVars:     map[string]reflect.Type{"IgnorePC": reflect.TypeFor[bool]()},
		Funcs:         map[string]reflect.Value{},
		TypedConsts:   map[string]reg.TypedConst{},
		UntypedConsts: map[string]reg.UntypedConst{},
	})
}

type ignorePCKey struct{}

// IgnorePCAddr returns the interpreted variable so callers observe later writes.
func IgnorePCAddr(i *interp.Interp) *bool {
	return i.LocalState(ignorePCKey{}, func() any {
		p, ok := reg.LookupPackage("log/slog/internal")
		if !ok {
			panic("ixgo: log/slog/internal is not registered")
		}
		addr := hostbind.LocalGlobal(i, p, "IgnorePC")
		if !addr.IsValid() {
			panic("ixgo: log/slog/internal.IgnorePC is not registered")
		}
		return addr.Interface().(*bool)
	}).(*bool)
}
