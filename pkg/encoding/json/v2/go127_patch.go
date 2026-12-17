//go:build go1.27
// +build go1.27

package json

import (
	_ "embed"
	qt "encoding/json/jsontext"
	q "encoding/json/v2"

	_ "github.com/goplus/ixgo/pkg/encoding/json/jsontext"
	"github.com/goplus/ixgo/reg"
)

//go:embed _patch/json.go
var patch_data []byte

func init() {
	if err := reg.RegisterExternal("encoding/json/v2@patch.getOptionAny", getOptionAny); err != nil {
		panic(err)
	}
	if err := reg.RegisterExternal("encoding/json/v2@patch.getOptionBool", getOptionBool); err != nil {
		panic(err)
	}
	if err := reg.RegisterExternal("encoding/json/v2@patch.marshalFuncAny", marshalFuncAny); err != nil {
		panic(err)
	}
	if err := reg.RegisterExternal("encoding/json/v2@patch.marshalToFuncAny", marshalToFuncAny); err != nil {
		panic(err)
	}
	if err := reg.RegisterExternal("encoding/json/v2@patch.unmarshalFuncAny", unmarshalFuncAny); err != nil {
		panic(err)
	}
	if err := reg.RegisterExternal("encoding/json/v2@patch.unmarshalFromFuncAny", unmarshalFromFuncAny); err != nil {
		panic(err)
	}
	reg.RegisterPatch("encoding/json/v2", patch_data)
}

func getOptionAny(opts q.Options, setter func(any) q.Options) (any, bool) {
	return q.GetOption[any](opts, setter)
}

func getOptionBool(opts q.Options, setter func(bool) q.Options) (bool, bool) {
	return q.GetOption[bool](opts, setter)
}

func marshalFuncAny(fn func(any) ([]byte, error), _ any) *q.Marshalers {
	return q.MarshalFunc[any](fn)
}

func marshalToFuncAny(fn func(*qt.Encoder, any) error, _ any) *q.Marshalers {
	return q.MarshalToFunc[any](fn)
}

func unmarshalFuncAny(fn func([]byte, any) error, _ any) *q.Unmarshalers {
	return q.UnmarshalFunc[any](fn)
}

func unmarshalFromFuncAny(fn func(*qt.Decoder, any) error, _ any) *q.Unmarshalers {
	return q.UnmarshalFromFunc[any](fn)
}
