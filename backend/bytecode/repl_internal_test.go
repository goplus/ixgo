package bytecode

import (
	"go/types"
	"testing"
)

func TestReplHelperFallbacks(t *testing.T) {
	if rt := replBasicType(types.UntypedBool); rt != nil {
		t.Fatalf("replBasicType(UntypedBool) = %v; want nil", rt)
	}
	s := &replRevision{}
	if v, ok := s.LookupSymbol(nil); ok || v != nil {
		t.Fatalf("LookupSymbol(nil) = %v, %t; want nil, false", v, ok)
	}
	if rt := s.runtimeType(types.NewStruct(nil, nil)); rt != nil {
		t.Fatalf("runtimeType(empty struct) = %v; want nil", rt)
	}
}
