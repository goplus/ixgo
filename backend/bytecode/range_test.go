package bytecode_test

import (
	"testing"

	"github.com/goplus/ixgo"
)

func TestRangeFusion(t *testing.T) {
	ctx := ixgo.NewContext(0)
	ctx.Backend = "bytecode"
	vm, err := ctx.LoadInterp("range.go", `package main
type Key int
type Val int

func CheckMap() bool {
	m := map[int]int{1: 10, 2: 20, 3: 30}
	s := 0
	for k, v := range m { s += k + v }
	t := 0
	for k := range m { t += k }
	u := 0
	for _, v := range m { u += v }
	var nilm map[int]int
	n := 0
	for range nilm { n++ }
	return s == 66 && t == 6 && u == 60 && n == 0
}

func CheckNamed() bool {
	m := map[Key]Val{1: 2, 3: 4}
	s := 0
	for k, v := range m { s += int(k) + int(v) }
	return s == 10
}

func CheckStringMap() bool {
	m := map[string]int{"a": 1, "b": 2}
	s := 0
	for k, v := range m { s += len(k) + v }
	return s == 5
}

func CheckStringRange() bool {
	s := "ab"
	sum := 0
	for i, r := range s { sum += i + int(r) }
	return sum == 196
}

func CheckContinue() bool {
	m := map[int]int{1: 1, 2: 2, 3: 3}
	s := 0
	for k, v := range m {
		if k == 2 { continue }
		s += k + v
	}
	return s == 8
}

func CheckNested() bool {
	m := map[int]int{1: 2, 3: 4}
	s := 0
	for k, v := range m {
		for k2, v2 := range m { s += k*v2 + k2*v }
	}
	return s == 48
}`)
	if err != nil {
		t.Fatal(err)
	}
	defer vm.UnsafeRelease()
	for _, name := range []string{"CheckMap", "CheckNamed", "CheckStringMap", "CheckStringRange", "CheckContinue", "CheckNested"} {
		got, err := vm.RunFunc(name)
		if err != nil || got != true {
			t.Fatalf("%s = %v, %v", name, got, err)
		}
	}
}
