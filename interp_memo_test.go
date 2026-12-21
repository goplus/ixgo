/*
 * Copyright (c) 2026 The GoPlus Authors (goplus.org). All rights reserved.
 * Licensed under the Apache License, Version 2.0.
 */

package ixgo

import (
	"os"
	"reflect"
	"sync"
	"testing"
	"time"
)

func loadMainMemo(t testing.TB, source []byte) *Interp {
	t.Helper()
	i, err := NewContext(0).LoadInterp("memo.go", source)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(i.UnsafeRelease)
	return i
}

func TestInterpreterMemoConcurrent(t *testing.T) {
	var interps []*Interp
	for j := 0; j < 4; j++ {
		interps = append(interps, loadMainMemo(t, []byte(`package main
func f(n int) int {if n<2{return n};return f(n-1)+f(n-2)}
`)))
	}
	var wg sync.WaitGroup
	for _, i := range interps {
		wg.Add(1)
		go func(i *Interp) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				v, err := i.RunFunc("f", 20)
				if err != nil || v != 6765 {
					t.Errorf("%v %v", v, err)
				}
			}
		}(i)
	}
	wg.Wait()
}

func TestInterpreterMemoInput40(t *testing.T) {
	for _, name := range []string{"fibish", "fibish_closure", "fibish_float32", "fibish_float64"} {
		src, err := os.ReadFile("testdata/fibish/" + name + ".go")
		if err != nil {
			t.Fatal(err)
		}
		entry := "f"
		if name == "fibish_closure" {
			src = append(src, []byte("\nfunc runMemoInput(n int) (int, int) { return f(n, f) }\n")...)
			entry = "runMemoInput"
		}
		i := loadMainMemo(t, src)
		var x Value = 40
		var want Value = Tuple{39088169, 126491972}
		if name == "fibish_float32" {
			x = float32(40)
			want = Tuple{float32(39088168), float32(126491968)}
		}
		if name == "fibish_float64" {
			x = float64(40)
			want = Tuple{float64(39088169), float64(126491972)}
		}
		start := time.Now()
		v, err := i.RunFunc(entry, x)
		elapsed := time.Since(start)
		if err != nil || !reflect.DeepEqual(v, want) {
			t.Fatal(name, v, err)
		}
		t.Logf("%s ordinary interpreter f(40): %s (load excluded)", name, elapsed)
	}
}

func TestInterpreterReceiverConcurrent(t *testing.T) {
	var interps []*Interp
	for j := 0; j < 4; j++ {
		interps = append(interps, loadMainMemo(t, []byte(`package main
 type S struct{v int}
 func(p *S) f(n int)int{if n<2{return n+p.v};return p.f(n-1)+p.f(n-2)}
 func run(n int)int{return (&S{}).f(n)}
 `)))
	}
	var wg sync.WaitGroup
	for _, i := range interps {
		wg.Add(1)
		go func(i *Interp) {
			defer wg.Done()
			for n := 0; n < 10; n++ {
				v, err := i.RunFunc("run", 16)
				if err != nil || v != 987 {
					t.Errorf("%v %v", v, err)
				}
			}
		}(i)
	}
	wg.Wait()
}
