package printany_test

import (
	"bytes"
	"errors"
	"testing"
	"unsafe"

	"github.com/goplus/ixgo/internal/printany"
)

type namedInt int

type namedFloat float64

type namedComplex complex128

type namedString string

func TestWritevalueNamed(t *testing.T) {
	var buf bytes.Buffer
	printany.WriteValue(&buf, namedFloat(1.5), true)
	printany.WriteValue(&buf, namedComplex(1+2i), true)
	printany.WriteAny(&buf, namedInt(3))
	printany.WriteAny(&buf, namedFloat(1.25))
	printany.WriteAny(&buf, namedComplex(3+4i))
	printany.WriteAny(&buf, namedString("s"))
	printany.WriteValue(&buf, complex128(1+2i), true)
	printany.WriteValue(&buf, complex64(1+2i), true)
	printany.WriteValue(&buf, float32(1.5), true)
	printany.WriteValue(&buf, float64(1.5), true)
	var inner interface{ M() }
	var outer interface{} = inner
	printany.WriteValue(&buf, outer, true)
	type namedUintptr uintptr
	printany.WriteValue(&buf, namedUintptr(1), true)
	printany.WriteAny(&buf, errors.New("e"))
	printany.WriteInterface(&buf, 1)
	printany.WriteValue(&buf, []int{1}, false)
	printany.WriteValue(&buf, map[int]int{1: 1}, false)
	printany.WriteValue(&buf, (func())(nil), true)
	printany.WriteValue(&buf, (chan int)(nil), true)
	printany.WriteValue(&buf, unsafe.Pointer(nil), true)
	printany.WriteValue(&buf, [2]int{1, 2}, true)
	printany.WriteValue(&buf, namedString("s"), true)
	mustPanic(t, func() {
		var b bytes.Buffer
		printany.WriteValue(&b, struct{ A int }{1}, false)
	})
	printany.WriteValue(&buf, struct{ A int }{1}, true)
}

func mustPanic(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	fn()
}
