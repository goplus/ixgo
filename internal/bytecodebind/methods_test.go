package bytecodebind

import (
	"go/types"
	"reflect"
	"strings"
	"testing"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
	"github.com/goplus/ixgo/reg"
)

func TestPrepareMethodsReceiverValidation(t *testing.T) {
	d, err := bc.NewTypeDecoder(bc.TypeTable{Types: []bc.TypeNode{
		{Kind: bc.TypeBasic, Basic: int(types.Int)},
		{Kind: bc.TypeNamed, Name: "T", Underlying: 1},
		{Kind: bc.TypePointer, Elem: 2},
		{Kind: bc.TypeNamed, Name: "U", Underlying: 1},
		{Kind: bc.TypeSignature, Receiver: 2, Results: []bc.TypeVar{{Type: 1}}},
		{Kind: bc.TypeSignature, Results: []bc.TypeVar{{Type: 1}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	reserve := func(functions ...bc.Function) []*interp.Function {
		i := interp.New(interp.Config{})
		funcs := make([]*interp.Function, len(functions))
		for j, f := range functions {
			funcs[j] = i.ReserveFunction(f.Results, f.Args, f.Env, len(f.Stack))
		}
		return funcs
	}
	run := func(signature bc.TypeID, args int, methods ...bc.Method) ([]*interp.Function, error) {
		f := bc.Function{Name: "(T).M", Signature: signature, Args: args, Results: 1, Stack: make([]bc.Value, 2)}
		funcs := reserve(f)
		_, err := prepareMethods(&bc.Program{Functions: []bc.Function{f}, Methods: methods}, &d.TypeIndex, funcs)
		return funcs, err
	}
	method := bc.Method{Type: 2, Name: "M", Function: 1}

	for _, tc := range []struct {
		name    string
		sig     bc.TypeID
		args    int
		methods []bc.Method
		want    string
	}{
		{"receiver mismatch", 5, 1, []bc.Method{{Type: 4, Name: "M", Function: 1}}, "invalid receiver"},
		{"conflicting receivers", 5, 1, []bc.Method{method, {Type: 3, Name: "M2", Function: 1}}, "conflicting receivers"},
		{"bad method layout", 5, 2, []bc.Method{method}, "invalid method layout"},
		{"invalid method function", 5, 1, []bc.Method{{Type: 2, Name: "M", Function: 2}}, "invalid method function"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := run(tc.sig, tc.args, tc.methods...); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("prepareMethods error = %v, want %q", err, tc.want)
			}
		})
	}

	funcs, err := run(5, 1, method)
	if err != nil {
		t.Fatal(err)
	}
	if sig := funcs[0].Metadata.Signature; sig == nil || sig.Recv() == nil || !types.Identical(sig.Recv().Type(), mustType(t, d, 2)) {
		t.Fatalf("bound signature = %v", sig)
	}
	funcs, err = run(6, 1, method)
	if err != nil {
		t.Fatal(err)
	}
	if sig := funcs[0].Metadata.Signature; sig == nil || sig.Recv() == nil || !types.Identical(sig.Recv().Type(), mustType(t, d, 2)) {
		t.Fatalf("reconstructed signature = %v", sig)
	}
}

func mustType(t *testing.T, d *bc.TypeDecoder, id bc.TypeID) types.Type {
	t.Helper()
	typ, err := d.Type(id)
	if err != nil {
		t.Fatal(err)
	}
	return typ
}

func TestBindInstructionCallArityFromSignature(t *testing.T) {
	d, err := bc.NewTypeDecoder(bc.TypeTable{Types: []bc.TypeNode{
		{Kind: bc.TypeBasic, Basic: int(types.Int)},
		{Kind: bc.TypeNamed, Name: "T", Underlying: 1},
		{Kind: bc.TypeSignature, Params: []bc.TypeVar{{Type: 1}}},
		{Kind: bc.TypeSignature, Receiver: 2},
	}})
	if err != nil {
		t.Fatal(err)
	}
	call := func(kind bc.AuxKind, symbol string, sig bc.TypeID, args []obj.Register) bc.Instruction {
		aux := bc.Aux{Kind: kind, Symbol: symbol, Call: bc.CallAux{
			DeferStack: -1, Target: -1, Signature: sig,
			Runtime: bc.CallRegisters{Target: -1, DeferStack: -1, Arguments: args},
		}}
		return bc.Instruction{Op: obj.OpCall, RuntimeResult: -1, Aux: bc.PackAux(aux)}
	}
	f := bc.Function{Stack: make([]bc.Value, 2)}
	target := interp.New(interp.Config{}).ReserveFunction(0, 0, 0, 2)
	direct := Options{ResolveDirect: func(string, *types.Signature) (reg.DirectCallAdapter, bool) {
		return func(reg.DirectCallContext) {}, true
	}}
	if _, err := bindInstruction(call(bc.AuxDirectCall, "main.f", 3, nil), f, nil, &d.TypeIndex, nil, direct, target); err == nil || !strings.Contains(err.Error(), "invalid operands") {
		t.Fatalf("direct call arity error = %v", err)
	}
	got, err := bindInstruction(call(bc.AuxDirectCall, "main.m", 4, []obj.Register{0}), f, nil, &d.TypeIndex, nil, direct, target)
	if err != nil || got.Direct == nil {
		t.Fatalf("receiver direct call = %v, %v", got.Direct, err)
	}

	host := Options{ResolveHost: func(string) (reflect.Value, bool) {
		return reflect.ValueOf(func() {}), true
	}}
	if _, err := bindInstruction(call(bc.AuxExternalCall, "host.f", 3, nil), f, nil, &d.TypeIndex, nil, host, target); err == nil || !strings.Contains(err.Error(), "host symbol") {
		t.Fatalf("host arity error = %v", err)
	}
	hostMethod := Options{ResolveHost: func(string) (reflect.Value, bool) {
		return reflect.ValueOf(func(int) {}), true
	}}
	if got, err = bindInstruction(call(bc.AuxExternalCall, "host.m", 4, []obj.Register{0}), f, nil, &d.TypeIndex, nil, hostMethod, target); err != nil || !got.Host.IsValid() {
		t.Fatalf("host method call = %v, %v", got.Host, err)
	}
}
