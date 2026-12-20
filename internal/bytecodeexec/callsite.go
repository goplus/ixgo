package bytecodeexec

import (
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
)

// CallSite is the pre-bound static call path used by linked bytecode.
type CallSite struct {
	Body   *interp.Function
	Args   []obj.Register
	Dests  []obj.Register
	Result obj.Register
}

func (c *CallSite) Run(fr *interp.Frame) {
	c.Body.Call(fr, c.Result, c.Args, c.Dests, nil)
}
