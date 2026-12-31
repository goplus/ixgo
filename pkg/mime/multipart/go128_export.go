// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package multipart

import (
	q "mime/multipart"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("mime/multipart", func() *reg.Package {
		return &reg.Package{
			Name: "multipart",
			Path: "mime/multipart",
			Deps: map[string]string{
				"bufio":                "bufio",
				"bytes":                "bytes",
				"crypto/rand":          "rand",
				"errors":               "errors",
				"fmt":                  "fmt",
				"internal/godebug":     "godebug",
				"internal/mediatype":   "mediatype",
				"io":                   "io",
				"maps":                 "maps",
				"math":                 "math",
				"mime/quotedprintable": "quotedprintable",
				"net/textproto":        "textproto",
				"os":                   "os",
				"path/filepath":        "filepath",
				"slices":               "slices",
				"strconv":              "strconv",
				"strings":              "strings",
				"unsafe":               "unsafe",
			},
			Interfaces: map[string]reflect.Type{
				"File": reflect.TypeOf((*q.File)(nil)).Elem(),
			},
			NamedTypes: map[string]reflect.Type{
				"FileHeader": reflect.TypeOf((*q.FileHeader)(nil)).Elem(),
				"Form":       reflect.TypeOf((*q.Form)(nil)).Elem(),
				"FormLimits": reflect.TypeOf((*q.FormLimits)(nil)).Elem(),
				"Part":       reflect.TypeOf((*q.Part)(nil)).Elem(),
				"Reader":     reflect.TypeOf((*q.Reader)(nil)).Elem(),
				"Writer":     reflect.TypeOf((*q.Writer)(nil)).Elem(),
			},
			AliasTypes: map[string]reflect.Type{},
			Vars: map[string]reflect.Value{
				"ErrMessageTooLarge": reflect.ValueOf(&q.ErrMessageTooLarge),
			},
			Funcs: map[string]reflect.Value{
				"FileContentDisposition": reflect.ValueOf(q.FileContentDisposition),
				"NewReader":              reflect.ValueOf(q.NewReader),
				"NewWriter":              reflect.ValueOf(q.NewWriter),
			},
			TypedConsts:   map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{},
		}
	})
}
