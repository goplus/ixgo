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

// IgnorePC is the local source-location switch for interpreted slog calls.
func IgnorePC(i *interp.Interp) bool {
	p, _ := reg.LookupPackage("log/slog/internal")
	return *hostbind.LocalGlobal(i, p, "IgnorePC").Interface().(*bool)
}
