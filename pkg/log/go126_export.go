// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26

package log

import (
	q "github.com/goplus/ixgo/x/log"

	"go/constant"
	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackage(&reg.Package{
		Name:     "log",
		Path:     "log",
		HostPath: "github.com/goplus/ixgo/x/log",
		Deps: map[string]string{
			"fmt":                                   "fmt",
			"github.com/goplus/ixgo/x/log/internal": "internal",
			"io":                                    "io",
			"os":                                    "os",
			"runtime":                               "runtime",
			"sync":                                  "sync",
			"sync/atomic":                           "atomic",
			"time":                                  "time",
		},
		Interfaces: map[string]reflect.Type{},
		NamedTypes: map[string]reflect.Type{
			"Logger": reflect.TypeOf((*q.Logger)(nil)).Elem(),
		},
		AliasTypes: map[string]reflect.Type{},
		Vars:       map[string]reflect.Value{},
		Funcs: map[string]reflect.Value{
			"Default":   reflect.ValueOf(q.Default),
			"Fatal":     reflect.ValueOf(q.Fatal),
			"Fatalf":    reflect.ValueOf(q.Fatalf),
			"Fatalln":   reflect.ValueOf(q.Fatalln),
			"Flags":     reflect.ValueOf(q.Flags),
			"New":       reflect.ValueOf(q.New),
			"Output":    reflect.ValueOf(q.Output),
			"Panic":     reflect.ValueOf(q.Panic),
			"Panicf":    reflect.ValueOf(q.Panicf),
			"Panicln":   reflect.ValueOf(q.Panicln),
			"Prefix":    reflect.ValueOf(q.Prefix),
			"Print":     reflect.ValueOf(q.Print),
			"Printf":    reflect.ValueOf(q.Printf),
			"Println":   reflect.ValueOf(q.Println),
			"SetFlags":  reflect.ValueOf(q.SetFlags),
			"SetOutput": reflect.ValueOf(q.SetOutput),
			"SetPrefix": reflect.ValueOf(q.SetPrefix),
			"Writer":    reflect.ValueOf(q.Writer),
		},
		TypedConsts: map[string]reg.TypedConst{},
		UntypedConsts: map[string]reg.UntypedConst{
			"LUTC":          {Typ: "untyped int", Value: constant.MakeInt64(int64(q.LUTC))},
			"Ldate":         {Typ: "untyped int", Value: constant.MakeInt64(int64(q.Ldate))},
			"Llongfile":     {Typ: "untyped int", Value: constant.MakeInt64(int64(q.Llongfile))},
			"Lmicroseconds": {Typ: "untyped int", Value: constant.MakeInt64(int64(q.Lmicroseconds))},
			"Lmsgprefix":    {Typ: "untyped int", Value: constant.MakeInt64(int64(q.Lmsgprefix))},
			"Lshortfile":    {Typ: "untyped int", Value: constant.MakeInt64(int64(q.Lshortfile))},
			"LstdFlags":     {Typ: "untyped int", Value: constant.MakeInt64(int64(q.LstdFlags))},
			"Ltime":         {Typ: "untyped int", Value: constant.MakeInt64(int64(q.Ltime))},
		},
	})
}
