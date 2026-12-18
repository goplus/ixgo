// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.22 && !go1.23
// +build go1.22,!go1.23

package sha1

import (
	q "crypto/sha1"

	"go/constant"
	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackage(&reg.Package{
		Name: "sha1",
		Path: "crypto/sha1",
		Deps: map[string]string{
			"crypto":                 "crypto",
			"crypto/internal/boring": "boring",
			"encoding/binary":        "binary",
			"errors":                 "errors",
			"hash":                   "hash",
			"internal/cpu":           "cpu",
			"math/bits":              "bits",
		},
		Interfaces: map[string]reflect.Type{},
		NamedTypes: map[string]reflect.Type{},
		AliasTypes: map[string]reflect.Type{},
		Vars:       map[string]reflect.Value{},
		Funcs: map[string]reflect.Value{
			"New": reflect.ValueOf(q.New),
			"Sum": reflect.ValueOf(q.Sum),
		},
		TypedConsts: map[string]reg.TypedConst{},
		UntypedConsts: map[string]reg.UntypedConst{
			"BlockSize": {"untyped int", constant.MakeInt64(int64(q.BlockSize))},
			"Size":      {"untyped int", constant.MakeInt64(int64(q.Size))},
		},
	})
}
