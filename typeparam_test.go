//go:build go1.18
// +build go1.18

/*
 * Copyright (c) 2022 The GoPlus Authors (goplus.org). All rights reserved.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package ixgo_test

import (
	"runtime"
	"testing"

	"github.com/goplus/ixgo"
	_ "github.com/goplus/ixgo/pkg/go/token"
	_ "github.com/goplus/ixgo/pkg/path/filepath"
	_ "github.com/goplus/ixgo/pkg/reflect"
	_ "github.com/goplus/ixgo/pkg/sync/atomic"
)

func TestTypeParamNamed(t *testing.T) {
	src := `package main

import (
	"path/filepath"
	"reflect"
)

type N int
type _Nil[a any, b any] struct{}

func main() {
	var v1 _Nil[int, N]
	var v2 _Nil[filepath.WalkFunc, _Nil[int, N]]
	if s := reflect.TypeOf(v1).String(); s != "main._Nil[int,main.N]" {
		panic(s)
	}
	if s := reflect.TypeOf(v2).String(); s != "main._Nil[path/filepath.WalkFunc,main._Nil[int,main.N]]" {
		panic(s)
	}
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestNestedTypeParams(t *testing.T) {
	src := `package main

func T[N ~int](v N) {
	type T []N
	var t T
	println(t)
}

func main() {
	T(100)
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestTypeParamsRecursive(t *testing.T) {
	src := `package main

import "fmt"

func main() {
	recursive()
}	

func recursive() {
	type T int
	if got, want := recur1[T](5), T(110); got != want {
		panic(fmt.Sprintf("recur1[T](5) = %d, want = %d", got, want))
	}
}

type Integer interface {
	~int | ~int32 | ~int64
}

func recur1[T Integer](n T) T {
	if n == 0 || n == 1 {
		return T(1)
	} else {
		return n * recur2(n-1)
	}
}

func recur2[T Integer](n T) T {
	list := make([]T, n)
	for i, _ := range list {
		list[i] = T(i + 1)
	}
	var sum T
	for _, elt := range list {
		sum += elt
	}
	return sum + recur1(n-1)
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestAtomicPointer(t *testing.T) {
	if runtime.Version()[:6] == "go1.18" {
		t.Skip("skip go1.18")
	}
	src := `package main

import (
	"sync/atomic"
)

func main() {
	var i atomic.Int64
	i.Store(200)
	if i.Load() != 200 {
		panic("error atomic.Int64")
	}
	var v atomic.Pointer[int]
	var n int = 200
	v.Store(&n)
	if p := v.Load(); *p != 200 {
		panic("error atomic.Pointer[int]")
	}
	var v2 atomic.Pointer[string]
	var n2 string = "hello"
	v2.Store(&n2)
	if p := v2.Load(); *p != "hello" {
		panic("error atomic.Pointer[string]")
	}
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestAtomicTypeArgs(t *testing.T) {
	// type FileSet struct {
	// 	mutex sync.RWMutex         // protects the file set
	// 	base  int                  // base offset for the next file
	// 	files []*File              // list of files in the order added to the set
	// 	last  atomic.Pointer[File] // cache of last file looked up
	// }
	src := `package main

import (
	"go/token"
)

type CFG struct {
}

func (g *CFG) Format(fset *token.FileSet) {
}

func main() {
}`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}
