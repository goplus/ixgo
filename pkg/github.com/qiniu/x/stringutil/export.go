// export by github.com/goplus/ixgo/cmd/qexp

package stringutil

import (
	q "github.com/qiniu/x/stringutil"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackage(&reg.Package{
		Name: "stringutil",
		Path: "github.com/qiniu/x/stringutil",
		Deps: map[string]string{
			"unicode":      "unicode",
			"unicode/utf8": "utf8",
			"unsafe":       "unsafe",
		},
		Interfaces: map[string]reflect.Type{},
		NamedTypes: map[string]reflect.Type{},
		AliasTypes: map[string]reflect.Type{},
		Vars:       map[string]reflect.Value{},
		Funcs: map[string]reflect.Value{
			"Capitalize": reflect.ValueOf(q.Capitalize),
			"Concat":     reflect.ValueOf(q.Concat),
			"Diff":       reflect.ValueOf(q.Diff),
			"String":     reflect.ValueOf(q.String),
		},
		TypedConsts:   map[string]reg.TypedConst{},
		UntypedConsts: map[string]reg.UntypedConst{},
	})
}
