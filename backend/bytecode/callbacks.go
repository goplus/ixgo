package bytecode

import (
	"github.com/goplus/ixgo/internal/bytecodebind"
	"github.com/goplus/ixgo/internal/interp"
	"golang.org/x/tools/go/ssa"
)

type callbackSources struct {
	functions []*ssa.Function
	debug     map[int]map[int]interp.DebugRef
}

func (s *callbackSources) collect(index int, f *functionCompiler) {
	if f.compiler.funcHook != nil {
		s.functions = append(s.functions, f.fn)
	}
	if f.compiler.Config.Debug == nil {
		return
	}
	for pc, in := range f.sourceInstrs {
		if d, ok := in.(*ssa.DebugRef); ok {
			if s.debug == nil {
				s.debug = make(map[int]map[int]interp.DebugRef)
			}
			if s.debug[index] == nil {
				s.debug[index] = make(map[int]interp.DebugRef)
			}
			s.debug[index][pc] = interp.DebugRef{Function: f.fn.String(), Pos: d.Pos(), FileSet: f.fn.Prog.Fset, Expr: d.Expr, IsAddr: d.IsAddr, Object: d.Object()}
		}
	}
}

func (s *callbackSources) bind(c *Compiler, opts *bytecodebind.Options) {
	if hook := c.funcHook; hook != nil {
		opts.FuncHook = func(index int) (interp.Instruction, interp.Instruction) { return hook(s.functions[index]) }
	}
	if s.debug != nil {
		opts.SourceDebug = func(index, pc int) (interp.DebugRef, bool) { ref, ok := s.debug[index][pc]; return ref, ok }
	}
}
