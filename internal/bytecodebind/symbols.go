package bytecodebind

import (
	"fmt"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"strings"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/hostbind"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
)

func bindMainSymbols(p *bc.Program, i *interp.Interp, funcs []*interp.Function, dec *bc.TypeIndex, rt runtimeType, opts Options) error {
	seen := make(map[string]bool)
	for j, f := range p.Functions {
		if f.Package != p.Main || f.Member == "" {
			continue
		}
		if seen[f.Member] {
			return fmt.Errorf("bytecodebind: duplicate entry %s", f.Member)
		}
		seen[f.Member] = true
		fn := funcs[j]
		if f.Signature != 0 {
			sig := fn.Metadata.Signature
			if sig == nil || f.Env != 0 || sig.Recv() != nil || sig.Params().Len() != f.Args || sig.Results().Len() != f.Results {
				return fmt.Errorf("bytecodebind: invalid entry signature for %s", f.Name)
			}
			typ, err := rt(f.Signature)
			if err != nil {
				return fmt.Errorf("bytecodebind: entry %s: %w", f.Name, err)
			}
			i.BindEntryType(f.Member, typ)
		}
		// Artifacts without a signature still have a RunFunc entry.
		i.BindEntry(f.Member, fn)
	}
	for _, e := range p.Externals {
		name := e.Name
		if e.Link {
			// Link descriptors store the target in Package and Name.
			local, ok := strings.CutPrefix(e.Symbol, p.Main+".")
			if !ok || !token.IsIdentifier(local) {
				continue
			}
			name = local
		} else if e.Package != p.Main {
			continue
		}
		if e.Receiver != 0 || name == "" || e.Signature == 0 || seen[name] {
			continue
		}
		host, err := resolveHost(opts, e.Symbol)
		if err != nil {
			continue // A declaration without a linked implementation is not callable.
		}
		t, err := dec.Type(e.Signature)
		if err != nil {
			return err
		}
		sig, ok := t.(*types.Signature)
		if !ok || sig.Recv() != nil {
			return fmt.Errorf("bytecodebind: invalid entry signature for %s", e.Symbol)
		}
		typ, err := rt(e.Signature)
		if err != nil {
			return fmt.Errorf("bytecodebind: entry %s: %w", e.Symbol, err)
		}
		fn, err := hostEntry(i, interp.Metadata{Signature: sig, Name: e.Symbol, ShortName: name}, typ, host)
		if err != nil {
			return err
		}
		seen[name] = true
		i.BindEntry(name, fn)
		i.BindEntryType(name, typ)
	}
	for _, m := range p.Members {
		if m.Package != p.Main {
			continue
		}
		if seen[m.Name] {
			return fmt.Errorf("bytecodebind: duplicate symbol %s", m.Name)
		}
		seen[m.Name] = true
		var v interp.Value
		var err error
		switch m.Kind {
		case bc.MemberGlobal:
			v, err = opts.ResolveValue(bc.Value{Kind: bc.ValueGlobal, Text: m.Package + "." + m.Name})
			if err == nil {
				addr := reflect.ValueOf(v)
				if addr.Kind() != reflect.Pointer || addr.IsNil() {
					err = fmt.Errorf("invalid global storage")
				}
			}
		case bc.MemberConstant:
			v, err = memberConstant(m, dec)
		case bc.MemberType:
			v, err = rt(m.Type)
		default:
			err = fmt.Errorf("invalid member kind %s", m.Kind)
		}
		if err != nil {
			return fmt.Errorf("bytecodebind: symbol %s: %w", m.Name, err)
		}
		i.BindSymbol(m.Name, v)
	}
	return nil
}

func hostEntry(i *interp.Interp, meta interp.Metadata, typ reflect.Type, host reflect.Value) (*interp.Function, error) {
	fn := i.ReserveFunction(typ.NumOut(), typ.NumIn(), 0, 0)
	fn.Metadata = meta
	return fn, bindHostEntry(fn, typ, host)
}

func bindHostEntry(fn *interp.Function, typ reflect.Type, host reflect.Value) error {
	if host.Kind() != reflect.Func || host.IsNil() {
		return fmt.Errorf("bytecodebind: external %s must be a function", fn.Metadata.Name)
	}
	ht := host.Type()
	offset := 0
	if interp.HasFrameParameter(ht) {
		offset = 1
	}
	args, results := typ.NumIn(), typ.NumOut()
	if args != fn.Args || results != fn.Results || ht.NumIn()-offset != args || ht.NumOut() != results || ht.IsVariadic() != typ.IsVariadic() {
		return fmt.Errorf("bytecodebind: external %s has incompatible signature %v; want %v", fn.Metadata.Name, ht, typ)
	}
	if v, err := hostbind.AdaptExternalCall(host, typ, fn.Metadata.Name); err == nil {
		host = v
	}
	fn.HostBound = true
	fn.Stack = make([]interp.Value, args+results)
	in, out := make([]obj.Register, args), make([]obj.Register, results)
	for j := range in {
		in[j] = obj.Register(results + j)
	}
	for j := range out {
		out[j] = obj.Register(j)
	}
	fn.Dispatch = bytecodeexec.Code{{Op: obj.OpCall, Target: -1, Host: host, Args: in, Dests: out, Result: -1}, {Op: obj.OpReturn, Args: out}}
	fn.AssignPCs(2)
	return nil
}

func memberConstant(m bc.Member, dec *bc.TypeIndex) (constant.Value, error) {
	var info types.BasicInfo
	if m.Type != 0 {
		t, err := dec.Type(m.Type)
		if err != nil {
			return nil, err
		}
		b, ok := t.Underlying().(*types.Basic)
		if !ok || b.Info()&types.IsConstType == 0 {
			return nil, fmt.Errorf("invalid constant type %v", t)
		}
		info = b.Info()
	}
	// ExactString writes a rational imaginary component as "a/bi", not "(a/b)*1i".
	if text, ok := strings.CutPrefix(m.Value, "("); ok {
		if text, ok := strings.CutSuffix(text, "i)"); ok {
			if re, im, ok := strings.Cut(text, " + "); ok {
				m.Value = "(" + re + ") + (" + im + ")*1i"
			}
		}
	}
	v, err := bc.ParseConstant(m.Value)
	if err != nil {
		return nil, err
	}
	if info&types.IsFloat != 0 {
		v = constant.ToFloat(v) // An integral float's exact spelling omits the decimal point.
	}
	if v.Kind() == constant.Unknown {
		return nil, fmt.Errorf("invalid constant %q", m.Value)
	}
	return v, nil
}
