package testing

import (
	"github.com/goplus/ixgo/load/test"
	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterTestProcessor(test.Processor{})
}
