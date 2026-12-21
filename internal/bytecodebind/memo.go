package bytecodebind

import (
	"github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
)

type memoInstaller struct {
	fn                         *interp.Function
	scalar, accumulator, state bool
	output                     int
}

func (m *memoInstaller) InstallScalarMemo() {
	if m.fn.Args != 0 && m.fn.Results != 0 && !m.accumulator {
		m.scalar = true
	}
}

func (m *memoInstaller) InstallAccumulatorMemo(output int, state bool) {
	if m.fn.Results == 0 && output >= 0 && output < m.fn.Args && !m.scalar {
		m.accumulator, m.output, m.state = true, output, state
	}
}

// MemoInstaller receives memoization plans discovered by the bytecode analyzer.
type MemoInstaller interface {
	InstallScalarMemo()
	InstallAccumulatorMemo(output int, state bool)
}

func bindMemo(funcs []*interp.Function, analyze func(int, MemoInstaller)) {
	var plans []*memoInstaller
	for j, fn := range funcs {
		if fn.HostBound || fn.Env != 0 || fn.RunMode&interp.RunRecovery != 0 {
			continue
		}
		m := &memoInstaller{fn: fn}
		analyze(j, m)
		if m.scalar || m.accumulator {
			plans = append(plans, m)
		}
	}
	for _, m := range plans {
		fn := m.fn
		switch code := fn.Dispatch.(type) {
		case *bytecodeexec.NumericCode:
			if m.scalar {
				code.EnableScalarMemo(fn)
			}
		case bytecodeexec.Code:
			if m.scalar {
				fn.Dispatch = bytecodeexec.NewScalarMemo(fn, code)
			} else if memoBodyGraph(fn, make(map[*interp.Function]bool)) {
				fn.Dispatch = bytecodeexec.NewAccumulatorMemo(fn, code, m.output, m.state)
			}
		}
	}
}

// Source eligibility does not account for host replacements made during linking.
func memoBodyGraph(fn *interp.Function, seen map[*interp.Function]bool) bool {
	if fn == nil || fn.HostBound {
		return false
	}
	if seen[fn] {
		return true
	}
	seen[fn] = true
	var code bytecodeexec.Code
	switch d := fn.Dispatch.(type) {
	case bytecodeexec.Code:
		code = d
	case *bytecodeexec.MemoCode:
		code = d.Body
	default:
		return false
	}
	for _, d := range code {
		if d.Op == obj.OpCall && !memoBodyGraph(d.Body, seen) {
			return false
		}
	}
	return true
}
