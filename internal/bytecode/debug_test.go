package bytecode

import (
	"go/constant"
	"go/token"
	"go/types"
	"testing"
)

func TestDebugObjectRoundTrip(t *testing.T) {
	pkg := types.NewPackage("test/debug", "debug")
	for _, obj := range []types.Object{types.NewVar(7, pkg, "V", types.Typ[types.Int]), types.NewConst(9, pkg, "C", types.Typ[types.UntypedComplex], constant.BinaryOp(constant.MakeInt64(1), token.ADD, constant.MakeImag(constant.MakeInt64(2))))} {
		wire, err := EncodeDebugObject(obj, 1)
		if err != nil {
			t.Fatal(err)
		}
		got, err := DecodeDebugObject(wire, obj.Type())
		if err != nil {
			t.Fatal(err)
		}
		if got.Name() != obj.Name() || got.Pos() != obj.Pos() || got.Pkg().Path() != obj.Pkg().Path() || got.Type() != obj.Type() {
			t.Fatal("debug identity lost")
		}
		if c, ok := obj.(*types.Const); ok && got.(*types.Const).Val().ExactString() != c.Val().ExactString() {
			t.Fatal("constant lost")
		}
	}
	if _, err := EncodeDebugObject(types.NewTypeName(0, pkg, "T", types.Typ[types.Int]), 1); err == nil {
		t.Fatal("accepted unsupported object")
	}
	for _, wire := range []DebugObject{{Kind: DebugObjectKind(255)}, {Kind: DebugObjectConst, Constant: "1/0"}, {Kind: DebugObjectConst, Constant: "bad("}} {
		if _, err := DecodeDebugObject(wire, types.Typ[types.Int]); err == nil {
			t.Fatal("accepted invalid debug object")
		}
	}
}

func TestParseExactConstant(t *testing.T) {
	for _, text := range []string{"1/3", "(1/3 + 2/7i)", "true", "-42", "\"text\""} {
		v, err := ParseConstant(text)
		if err != nil || v.Kind() == constant.Unknown {
			t.Fatalf("%s: %v", text, err)
		}
	}
	if _, err := ParseConstant("1/0"); err == nil {
		t.Fatal("accepted invalid constant")
	}
}
