//go:build go1.27
// +build go1.27

package jsontext

import (
	_ "embed"
	q "encoding/json/jsontext"

	"github.com/goplus/ixgo/reg"
)

//go:embed _patch/jsontext.go
var patch_data []byte

func init() {
	if err := reg.RegisterExternal("encoding/json/jsontext@patch.appendFormatBytes", appendFormatBytes); err != nil {
		panic(err)
	}
	if err := reg.RegisterExternal("encoding/json/jsontext@patch.appendQuoteBytes", appendQuoteBytes); err != nil {
		panic(err)
	}
	if err := reg.RegisterExternal("encoding/json/jsontext@patch.appendUnquoteBytes", appendUnquoteBytes); err != nil {
		panic(err)
	}
	reg.RegisterPatch("encoding/json/jsontext", patch_data)
}

func appendFormatBytes(dst, src []byte, opts ...q.Options) ([]byte, error) {
	return q.AppendFormat[[]byte](dst, src, opts...)
}

func appendQuoteBytes(dst, src []byte) ([]byte, error) {
	return q.AppendQuote[[]byte](dst, src)
}

func appendUnquoteBytes(dst, src []byte) ([]byte, error) {
	return q.AppendUnquote[[]byte](dst, src)
}
