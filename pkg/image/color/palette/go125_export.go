// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package palette

import (
	q "image/color/palette"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("image/color/palette", func() *reg.Package {
		return &reg.Package{
			Name: "palette",
			Path: "image/color/palette",
			Deps: map[string]string{
				"image/color": "color",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{},
			AliasTypes: map[string]reflect.Type{},
			Vars: map[string]reflect.Value{
				"Plan9":   reflect.ValueOf(&q.Plan9),
				"WebSafe": reflect.ValueOf(&q.WebSafe),
			},
			Funcs:         map[string]reflect.Value{},
			TypedConsts:   map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{},
		}
	})
}
