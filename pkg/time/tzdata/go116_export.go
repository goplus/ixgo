// export by github.com/goplus/ixgo/cmd/qexp

//+build go1.16,!go1.17

package tzdata

import (
	_ "time/tzdata"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackage(&reg.Package{
		Name: "tzdata",
		Path: "time/tzdata",
		Deps: map[string]string{
			"errors":  "errors",
			"syscall": "syscall",
			"unsafe":  "unsafe",
		},
	})
}
