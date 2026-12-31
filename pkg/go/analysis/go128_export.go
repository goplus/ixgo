// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package analysis

import (
	q "go/analysis"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("go/analysis", func() *reg.Package {
		return &reg.Package{
			Name: "analysis",
			Path: "go/analysis",
			Deps: map[string]string{
				"flag":     "flag",
				"fmt":      "fmt",
				"go/ast":   "ast",
				"go/token": "token",
				"go/types": "types",
				"reflect":  "reflect",
				"time":     "time",
			},
			Interfaces: map[string]reflect.Type{
				"Fact":  reflect.TypeOf((*q.Fact)(nil)).Elem(),
				"Range": reflect.TypeOf((*q.Range)(nil)).Elem(),
			},
			NamedTypes: map[string]reflect.Type{
				"Analyzer":           reflect.TypeOf((*q.Analyzer)(nil)).Elem(),
				"Diagnostic":         reflect.TypeOf((*q.Diagnostic)(nil)).Elem(),
				"Module":             reflect.TypeOf((*q.Module)(nil)).Elem(),
				"ModuleError":        reflect.TypeOf((*q.ModuleError)(nil)).Elem(),
				"ObjectFact":         reflect.TypeOf((*q.ObjectFact)(nil)).Elem(),
				"PackageFact":        reflect.TypeOf((*q.PackageFact)(nil)).Elem(),
				"Pass":               reflect.TypeOf((*q.Pass)(nil)).Elem(),
				"RelatedInformation": reflect.TypeOf((*q.RelatedInformation)(nil)).Elem(),
				"SuggestedFix":       reflect.TypeOf((*q.SuggestedFix)(nil)).Elem(),
				"TextEdit":           reflect.TypeOf((*q.TextEdit)(nil)).Elem(),
			},
			AliasTypes:    map[string]reflect.Type{},
			Vars:          map[string]reflect.Value{},
			Funcs:         map[string]reflect.Value{},
			TypedConsts:   map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{},
		}
	})
}
