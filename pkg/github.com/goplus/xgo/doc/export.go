// export by github.com/goplus/ixgo/cmd/qexp

package doc

import (
	q "github.com/goplus/xgo/doc"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("github.com/goplus/xgo/doc", func() *reg.Package {
		return &reg.Package{
			Name: "doc",
			Path: "github.com/goplus/xgo/doc",
			Deps: map[string]string{
				"go/ast":   "ast",
				"go/doc":   "doc",
				"go/token": "token",
				"sort":     "sort",
				"strconv":  "strconv",
				"strings":  "strings",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{},
			AliasTypes: map[string]reflect.Type{},
			Vars:       map[string]reflect.Value{},
			Funcs: map[string]reflect.Value{
				"Transform": reflect.ValueOf(q.Transform),
			},
			TypedConsts:   map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{},
		}
	})
}
