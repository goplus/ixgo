// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package synctest

import (
	q "testing/synctest"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("testing/synctest", func() *reg.Package {
		return &reg.Package{
			Name: "synctest",
			Path: "testing/synctest",
			Deps: map[string]string{
				"internal/synctest": "synctest",
				"testing":           "testing",
				"time":              "time",
				"unsafe":            "unsafe",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{},
			AliasTypes: map[string]reflect.Type{},
			Vars:       map[string]reflect.Value{},
			Funcs: map[string]reflect.Value{
				"Sleep":   reflect.ValueOf(q.Sleep),
				"Subtest": reflect.ValueOf(q.Subtest),
				"Test":    reflect.ValueOf(q.Test),
				"Wait":    reflect.ValueOf(q.Wait),
			},
			TypedConsts:   map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{},
		}
	})
}
