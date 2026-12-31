// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package regexp

import (
	q "regexp"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("regexp", func() *reg.Package {
		return &reg.Package{
			Name: "regexp",
			Path: "regexp",
			Deps: map[string]string{
				"bytes":         "bytes",
				"io":            "io",
				"iter":          "iter",
				"regexp/syntax": "syntax",
				"slices":        "slices",
				"strconv":       "strconv",
				"strings":       "strings",
				"sync":          "sync",
				"unicode":       "unicode",
				"unicode/utf8":  "utf8",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{
				"Regexp": reflect.TypeOf((*q.Regexp)(nil)).Elem(),
			},
			AliasTypes: map[string]reflect.Type{},
			Vars:       map[string]reflect.Value{},
			Funcs: map[string]reflect.Value{
				"Compile":          reflect.ValueOf(q.Compile),
				"CompilePOSIX":     reflect.ValueOf(q.CompilePOSIX),
				"Match":            reflect.ValueOf(q.Match),
				"MatchReader":      reflect.ValueOf(q.MatchReader),
				"MatchString":      reflect.ValueOf(q.MatchString),
				"MustCompile":      reflect.ValueOf(q.MustCompile),
				"MustCompilePOSIX": reflect.ValueOf(q.MustCompilePOSIX),
				"QuoteMeta":        reflect.ValueOf(q.QuoteMeta),
			},
			TypedConsts:   map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{},
		}
	})
}
