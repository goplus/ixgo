// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package exportdata

import (
	q "go/types/exportdata"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("go/types/exportdata", func() *reg.Package {
		return &reg.Package{
			Name: "exportdata",
			Path: "go/types/exportdata",
			Deps: map[string]string{
				"bytes":           "bytes",
				"encoding/binary": "binary",
				"fmt":             "fmt",
				"go/constant":     "constant",
				"go/token":        "token",
				"go/types":        "types",
				"io":              "io",
				"iter":            "iter",
				"math":            "math",
				"math/big":        "big",
				"reflect":         "reflect",
				"slices":          "slices",
				"sort":            "sort",
				"strconv":         "strconv",
				"strings":         "strings",
				"sync":            "sync",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{
				"DecodeOptions": reflect.TypeOf((*q.DecodeOptions)(nil)).Elem(),
				"EncodeOptions": reflect.TypeOf((*q.EncodeOptions)(nil)).Elem(),
				"PackageRef":    reflect.TypeOf((*q.PackageRef)(nil)).Elem(),
			},
			AliasTypes: map[string]reflect.Type{},
			Vars:       map[string]reflect.Value{},
			Funcs: map[string]reflect.Value{
				"Decode":          reflect.ValueOf(q.Decode),
				"Encode":          reflect.ValueOf(q.Encode),
				"PackagesFromMap": reflect.ValueOf(q.PackagesFromMap),
			},
			TypedConsts:   map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{},
		}
	})
}
