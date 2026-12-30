package bytecode

import (
	"fmt"

	"github.com/goplus/ixgo"
	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/bytecodebind"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/ssamemo"
	"golang.org/x/tools/go/ssa"
)

// LinkedProgram is a validated source compilation result. It keeps the
// portable artifact and its bound interpreter together, so callers can use
// the linked result without an image round trip.
type LinkedProgram struct {
	Artifact *bc.Program
	Interp   *interp.Interp
}

func (c *Compiler) CompileLinked(pkg *ssa.Package, configure func(*bytecodebind.Options)) (*LinkedProgram, error) {
	return c.compileLinked(pkg, configure, true)
}

func (c *Compiler) compileLinked(pkg *ssa.Package, configure func(*bytecodebind.Options), portable bool) (*LinkedProgram, error) {
	if c == nil || c.ctx == nil {
		return nil, fmt.Errorf("bytecode: nil compiler")
	}
	var source []*ssa.Function
	var collect func(*ssa.Function)
	var optimize ixgo.MemoPlugin
	if c.Config.ExecutionTracker == nil && c.Config.Hooks == nil && !c.Config.EnableTracing {
		optimize = c.ctx.MemoOptimizer()
	}
	if optimize != nil {
		collect = func(fn *ssa.Function) { source = append(source, fn) }
	}
	enc := bc.NewTypeEncoder()
	var callbacks callbackSources
	p, err := c.lowerSource(pkg, enc, nil, collect, &callbacks)
	if err != nil {
		return nil, err
	}
	if portable {
		if _, err := withFileSet(p, pkg.Prog.Fset); err != nil {
			return nil, err
		}
	}
	configureSource := func(opts *bytecodebind.Options) {
		if optimize != nil {
			opts.SourceMemo = func(index int, installer bytecodebind.MemoInstaller) {
				optimize(memoAdapter{installer}, source[index])
			}
		}
		if check := c.ctx.MethodChecker; check != nil {
			opts.MethodChecker = check(c.ctx, pkg.Prog)
		}
		opts.SourceFileSet = pkg.Prog.Fset
		callbacks.bind(c, opts)
		if configure != nil {
			configure(opts)
		}
	}
	var i *interp.Interp
	if index := enc.SourceIndex(); index != nil && len(p.RuntimeTypeNames) == 0 {
		// The program was built by lowerSource and its type index is already
		// available. Skip the artifact validator used for untrusted input; source
		// compilation has no decode boundary and Bind only needs the index.
		i, err = c.linkTypes(p, index, configureSource)
	} else {
		i, err = c.linkWithOptions(p, configureSource)
	}
	if err != nil {
		return nil, err
	}
	return &LinkedProgram{Artifact: p, Interp: i}, nil
}

type memoAdapter struct{ bytecodebind.MemoInstaller }

func (memoAdapter) InstallReceiverMemo(*ssamemo.MemoReceiverPlan) {}
