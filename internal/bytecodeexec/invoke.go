package bytecodeexec

import (
	"reflect"
	"sync"
	"sync/atomic"

	"github.com/goplus/ixgo/internal/hostbind"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/reg"
)

type invokePlan struct {
	directMethod func(reflect.Type, string) (reg.DirectCallAdapter, bool)
	version      func() uint64
	first        atomic.Pointer[invokeBinding]
	others       sync.Map // reflect.Type -> *invokeBinding
}

type invokeBinding struct {
	typ     reflect.Type
	version uint64
	target  interp.Value
}

// BindInvoke configures ordinary interface dispatch before publishing the call plan.
// A nil version leaves lookup uncached.
func (p *CallPlan) BindInvoke(direct func(reflect.Type, string) (reg.DirectCallAdapter, bool), version func() uint64) {
	p.invoke = &invokePlan{directMethod: direct, version: version}
}

func (d *Instruction) runInvoke(fr *interp.Frame) {
	p := d.Call
	typ := reflect.TypeOf(fr.Get(d.Target))
	if typ == nil {
		fr.RaiseRuntimeError(d.Source, "invalid memory address or nil pointer dereference")
	}
	var target interp.Value
	if p.invoke.version == nil {
		target = p.resolveInvoke(fr, typ, d.Source)
	} else {
		target = p.cachedInvoke(fr, typ, d.Source)
	}
	switch target := target.(type) {
	case *interp.Function:
		target.Call(fr, d.Result, d.Args, d.Dests, nil)
	case reg.DirectCallAdapter:
		hostbind.InvokeDirect(fr, target, d.Result, d.Args, d.Dests)
	case reflect.Value:
		fr.CallDynamic(target, d.Result, d.Args, d.Dests)
	}
}

func (p *CallPlan) cachedInvoke(fr *interp.Frame, typ reflect.Type, source interp.Source) interp.Value {
	c := p.invoke
	version := c.version()
	first := c.first.Load()
	if first != nil && first.typ == typ && first.version == version {
		return first.target
	}
	if v, ok := c.others.Load(typ); ok {
		if b := v.(*invokeBinding); b.version == version {
			return b.target
		}
	}
	target := p.resolveInvoke(fr, typ, source)
	b := &invokeBinding{typ: typ, version: version, target: target}
	c.others.Store(typ, b)
	if first == nil || first.version < version {
		c.first.CompareAndSwap(first, b)
	}
	return target
}

func (p *CallPlan) resolveInvoke(fr *interp.Frame, typ reflect.Type, source interp.Source) interp.Value {
	if target, ok := fr.LookupBoundMethod(typ, p.Method); ok {
		return target
	}
	if direct := p.invoke.directMethod; direct != nil {
		if adapter, ok := direct(typ, p.Method); ok {
			return adapter
		}
	}
	return fr.LookupNativeMethod(typ, p.Method, source)
}
