// export by github.com/goplus/ixgo/cmd/qexp

package time

import (
	_ "github.com/goplus/xgo/tpl/variant/time"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("github.com/goplus/xgo/tpl/variant/time", func() *reg.Package {
		return &reg.Package{
			Name: "time",
			Path: "github.com/goplus/xgo/tpl/variant/time",
			Deps: map[string]string{
				"github.com/goplus/xgo/tpl/variant": "variant",
				"time":                              "time",
			},
		}
	})
}
