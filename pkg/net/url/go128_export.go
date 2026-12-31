// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package url

import (
	q "net/url"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("net/url", func() *reg.Package {
		return &reg.Package{
			Name: "url",
			Path: "net/url",
			Deps: map[string]string{
				"bytes":            "bytes",
				"errors":           "errors",
				"fmt":              "fmt",
				"internal/godebug": "godebug",
				"net/netip":        "netip",
				"path":             "path",
				"slices":           "slices",
				"strconv":          "strconv",
				"strings":          "strings",
				"unsafe":           "unsafe",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{
				"Error":            reflect.TypeOf((*q.Error)(nil)).Elem(),
				"EscapeError":      reflect.TypeOf((*q.EscapeError)(nil)).Elem(),
				"InvalidHostError": reflect.TypeOf((*q.InvalidHostError)(nil)).Elem(),
				"QueryLimits":      reflect.TypeOf((*q.QueryLimits)(nil)).Elem(),
				"URL":              reflect.TypeOf((*q.URL)(nil)).Elem(),
				"Userinfo":         reflect.TypeOf((*q.Userinfo)(nil)).Elem(),
				"Values":           reflect.TypeOf((*q.Values)(nil)).Elem(),
			},
			AliasTypes: map[string]reflect.Type{},
			Vars:       map[string]reflect.Value{},
			Funcs: map[string]reflect.Value{
				"JoinPath":             reflect.ValueOf(q.JoinPath),
				"MustParse":            reflect.ValueOf(q.MustParse),
				"Parse":                reflect.ValueOf(q.Parse),
				"ParseQuery":           reflect.ValueOf(q.ParseQuery),
				"ParseQueryWithLimits": reflect.ValueOf(q.ParseQueryWithLimits),
				"ParseRequestURI":      reflect.ValueOf(q.ParseRequestURI),
				"PathEscape":           reflect.ValueOf(q.PathEscape),
				"PathUnescape":         reflect.ValueOf(q.PathUnescape),
				"QueryEscape":          reflect.ValueOf(q.QueryEscape),
				"QueryUnescape":        reflect.ValueOf(q.QueryUnescape),
				"User":                 reflect.ValueOf(q.User),
				"UserPassword":         reflect.ValueOf(q.UserPassword),
			},
			TypedConsts:   map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{},
		}
	})
}
