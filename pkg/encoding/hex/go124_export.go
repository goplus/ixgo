// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.24 && !go1.25
// +build go1.24,!go1.25

package hex

import (
	q "encoding/hex"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("encoding/hex", func() *reg.Package {
		return &reg.Package{
			Name: "hex",
			Path: "encoding/hex",
			Deps: map[string]string{
				"errors":  "errors",
				"fmt":     "fmt",
				"io":      "io",
				"slices":  "slices",
				"strings": "strings",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{
				"InvalidByteError": reflect.TypeOf((*q.InvalidByteError)(nil)).Elem(),
			},
			AliasTypes: map[string]reflect.Type{},
			Vars: map[string]reflect.Value{
				"ErrLength": reflect.ValueOf(&q.ErrLength),
			},
			Funcs: map[string]reflect.Value{
				"AppendDecode":   reflect.ValueOf(q.AppendDecode),
				"AppendEncode":   reflect.ValueOf(q.AppendEncode),
				"Decode":         reflect.ValueOf(q.Decode),
				"DecodeString":   reflect.ValueOf(q.DecodeString),
				"DecodedLen":     reflect.ValueOf(q.DecodedLen),
				"Dump":           reflect.ValueOf(q.Dump),
				"Dumper":         reflect.ValueOf(q.Dumper),
				"Encode":         reflect.ValueOf(q.Encode),
				"EncodeToString": reflect.ValueOf(q.EncodeToString),
				"EncodedLen":     reflect.ValueOf(q.EncodedLen),
				"NewDecoder":     reflect.ValueOf(q.NewDecoder),
				"NewEncoder":     reflect.ValueOf(q.NewEncoder),
			},
			TypedConsts:   map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{},
		}
	})
}
