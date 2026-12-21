package bytecode_test

import (
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
)

func TestObjectRuntimePanic(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("panic.go", `package main
func check(convert bool) (msg string) {
 defer func() { msg = recover().(interface{ RuntimeError(); Error() string }).Error() }()
 s := make([]int, 1, 2)
 if convert { _ = (*[2]int)(s) } else { _ = s[1] }
 return
}`)
	if err != nil {
		t.Fatal(err)
	}
	i, err := bytecode.NewCompiler(ctx).Compile(pkg)
	if err != nil {
		t.Fatal(err)
	}
	if err := i.RunInit(); err != nil {
		t.Fatal(err)
	}
	for convert, want := range map[bool]string{true: "runtime error: cannot convert slice with length 1 to array or pointer to array with length 2", false: "runtime error: index out of range [1] with length 1"} {
		if got, err := i.RunFunc("check", convert); err != nil || got != want {
			t.Errorf("check(%t) = %v, %v; want %q", convert, got, err, want)
		}
	}
}
