// Package replstate tracks live state across successive SSA revisions.
package replstate

import (
	"fmt"
	"go/types"
	"maps"
	"strings"

	"github.com/goplus/ixgo/internal/interp"
	"golang.org/x/tools/go/ssa"
)

const replInitBoundary = "__ixgo_repl_init_boundary__"

type Layout struct {
	Regs map[ssa.Value]interp.Register
	Code []ssa.Instruction
}

// Local values are indexed by their defining SSA instruction in the retained
// main-body prefix. Debug refs and the synthetic boundary don't define locals.
func (l Layout) LocalsIn(fr *interp.Frame, saved map[int]any, restore bool) map[int]any {
	out := make(map[int]any)
	n := 0
	for _, in := range l.Code {
		if Marker(in) {
			if restore {
				break
			}
			continue
		}
		v, ok := in.(ssa.Value)
		if !ok {
			continue
		}
		if r, ok := l.Regs[v]; ok {
			if restore {
				if x, ok := saved[n]; ok {
					fr.Stack[r] = x
				}
			} else {
				out[n] = fr.Stack[r]
			}
		}
		n++
	}
	return out
}
func Marker(in ssa.Instruction) bool {
	c, ok := in.(*ssa.Call)
	if !ok {
		return false
	}
	f := c.Call.StaticCallee()
	return f != nil && f.Pkg == in.Parent().Pkg && f.Name() == replInitBoundary
}

type State struct {
	Globals   map[string]any
	imports   map[string]bool
	locals    map[int]any
	initCalls int
}

func Next(prev *State) *State {
	s := &State{Globals: make(map[string]any), imports: make(map[string]bool)}
	if prev != nil {
		maps.Copy(s.Globals, prev.Globals)
		maps.Copy(s.imports, prev.imports)
	}
	return s
}

// Run executes imported initializers once, then resumes the two main-package entries.
// Suppress replaces an already executed explicit init call in the new revision.
func (s *State) Run(prev *State, pkg *ssa.Package, i *interp.Interp, fn func(*ssa.Function) *interp.Function, layouts map[string]Layout, suppress func(*interp.Function, int)) error {
	for _, im := range pkg.Pkg.Imports() {
		path := im.Path()
		if s.imports[path] {
			continue
		}
		if sp := pkg.Prog.ImportedPackage(path); sp != nil {
			if f := fn(sp.Func("init")); f != nil {
				if err := f.NewFrame().Run(); err != nil {
					return err
				}
				if i.Exited() {
					return nil
				}
			}
		}
		s.imports[path] = true
	}
	for _, name := range []string{"init", "main"} {
		f, l := fn(pkg.Func(name)), layouts[name]
		if f == nil {
			return fmt.Errorf("ixgo: missing REPL %s", name)
		}
		fr := f.NewFrame()
		found := false
		for pc, in := range l.Code {
			if Marker(in) {
				fr.PC = interp.PC(pc + 1)
				fr.Block = int32(in.Block().Index)
				found = true
			}
			if name == "init" {
				if c, ok := in.(*ssa.Call); ok {
					if f0 := c.Call.StaticCallee(); f0 != nil && f0.Pkg == pkg && strings.HasPrefix(f0.Name(), "init#") {
						if prev != nil && s.initCalls < prev.initCalls {
							suppress(f, pc)
						}
						s.initCalls++
					}
				}
			}
		}
		if !found {
			return fmt.Errorf("ixgo: missing REPL %s boundary", name)
		}
		if name == "main" && prev != nil {
			l.LocalsIn(fr, prev.locals, true)
		}
		if err := fr.Run(); err != nil {
			return err
		}
		if i.Exited() {
			return nil
		}
		if name == "main" {
			s.locals = l.LocalsIn(fr, nil, false)
		}
	}
	return nil
}

// CallResults identifies expression-statement calls whose results the REPL prints.
func CallResults(call *ssa.Call) *types.Tuple {
	if Marker(call) {
		return nil
	}
	results := call.Call.Signature().Results()
	if results.Len() == 0 {
		return nil
	}
	for _, ref := range *call.Referrers() {
		if _, ok := ref.(*ssa.DebugRef); !ok {
			return nil
		}
	}
	return results
}
