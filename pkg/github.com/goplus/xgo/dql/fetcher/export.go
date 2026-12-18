// export by github.com/goplus/ixgo/cmd/qexp

package fetcher

import (
	q "github.com/goplus/xgo/dql/fetcher"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("github.com/goplus/xgo/dql/fetcher", func() *reg.Package {
		return &reg.Package{
			Name: "fetcher",
			Path: "github.com/goplus/xgo/dql/fetcher",
			Deps: map[string]string{
				"errors":                         "errors",
				"github.com/goplus/xgo/dql/html": "html",
				"reflect":                        "reflect",
				"sort":                           "sort",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{},
			AliasTypes: map[string]reflect.Type{
				"Conv": reflect.TypeOf((*q.Conv)(nil)).Elem(),
			},
			Vars: map[string]reflect.Value{
				"ErrUnknownFetchType": reflect.ValueOf(&q.ErrUnknownFetchType),
			},
			Funcs: map[string]reflect.Value{
				"Do":       reflect.ValueOf(q.Do),
				"From":     reflect.ValueOf(q.From),
				"List":     reflect.ValueOf(q.List),
				"Register": reflect.ValueOf(q.Register),
				"URL":      reflect.ValueOf(q.URL),
			},
			TypedConsts:   map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{},
		}
	})
}
