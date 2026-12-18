// export by github.com/goplus/ixgo/cmd/qexp

package scannertest

import (
	q "github.com/goplus/xgo/tpl/scanner/scannertest"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("github.com/goplus/xgo/tpl/scanner/scannertest", func() *reg.Package {
		return &reg.Package{
			Name: "scannertest",
			Path: "github.com/goplus/xgo/tpl/scanner/scannertest",
			Deps: map[string]string{
				"fmt":                               "fmt",
				"github.com/goplus/xgo/scanner":     "scanner",
				"github.com/goplus/xgo/token":       "token",
				"github.com/goplus/xgo/tpl/scanner": "scanner",
				"github.com/goplus/xgo/tpl/token":   "token",
				"go/scanner":                        "scanner",
				"go/token":                          "token",
				"io":                                "io",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{},
			AliasTypes: map[string]reflect.Type{},
			Vars:       map[string]reflect.Value{},
			Funcs: map[string]reflect.Value{
				"GoScan":  reflect.ValueOf(q.GoScan),
				"GopScan": reflect.ValueOf(q.GopScan),
				"Scan":    reflect.ValueOf(q.Scan),
			},
			TypedConsts:   map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{},
		}
	})
}
