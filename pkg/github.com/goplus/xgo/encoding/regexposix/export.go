// export by github.com/goplus/ixgo/cmd/qexp

package regexposix

import (
	q "github.com/goplus/xgo/encoding/regexposix"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("github.com/goplus/xgo/encoding/regexposix", func() *reg.Package {
		return &reg.Package{
			Name: "regexposix",
			Path: "github.com/goplus/xgo/encoding/regexposix",
			Deps: map[string]string{
				"regexp": "regexp",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{},
			AliasTypes: map[string]reflect.Type{
				"Object": reflect.TypeOf((*q.Object)(nil)).Elem(),
			},
			Vars: map[string]reflect.Value{},
			Funcs: map[string]reflect.Value{
				"New": reflect.ValueOf(q.New),
			},
			TypedConsts:   map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{},
		}
	})
}
