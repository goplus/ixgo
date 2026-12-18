// export by github.com/goplus/ixgo/cmd/qexp

package env

import (
	q "github.com/goplus/xgo/env"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("github.com/goplus/xgo/env", func() *reg.Package {
		return &reg.Package{
			Name: "env",
			Path: "github.com/goplus/xgo/env",
			Deps: map[string]string{
				"bytes":         "bytes",
				"log":           "log",
				"os":            "os",
				"os/exec":       "exec",
				"path/filepath": "filepath",
				"runtime/debug": "debug",
				"strings":       "strings",
				"syscall":       "syscall",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{},
			AliasTypes: map[string]reflect.Type{},
			Vars:       map[string]reflect.Value{},
			Funcs: map[string]reflect.Value{
				"BuildDate":   reflect.ValueOf(q.BuildDate),
				"HOME":        reflect.ValueOf(q.HOME),
				"Installed":   reflect.ValueOf(q.Installed),
				"MainVersion": reflect.ValueOf(q.MainVersion),
				"Version":     reflect.ValueOf(q.Version),
				"XGOROOT":     reflect.ValueOf(q.XGOROOT),
			},
			TypedConsts:   map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{},
		}
	})
}
