package ixgo_test

import (
	"strings"
	"testing"

	"github.com/goplus/ixgo"
	_ "github.com/goplus/ixgo/pkg"
)

func TestLinknameSource(t *testing.T) {
	pkg := `package pkg
type point struct {
	x int
	y int
}
func (t point) scale(n int) point {
	return point{t.x*n,t.y*n}
}
func (t *point) setScale(n int) {
	t.x *= n
	t.y *= n
}
func (t *point) info() (int,int) {
	return t.x,t.y
}
func add(v ...int) (sum int) {
	for _, n := range v {
		sum += n
	}
	return
}
func New(x int, y int) *point {
	return &point{x,y}
}
`
	src := `package main
import (
	_ "unsafe"
	_ "pkg"
	"fmt"
)

//go:linkname add pkg.add
func add(v ...int) int

type point struct {
	x int
	y int
}

//go:linkname newPoint pkg.New
func newPoint(x int, y int) *point

//go:linkname scalePoint pkg.point.scale
func scalePoint(point,int) point

//go:linkname setScale pkg.(*point).setScale
func setScale(*point,int)

func main() {
	v := add(100,200,300)
	if v != 600 {
		panic(fmt.Errorf("add got %v, must 600",v))
	}
	pt := newPoint(100,200)
	if pt == nil || pt.x != 100 || pt.y != 200 {
		panic(fmt.Errorf("newPoint got %v, must &{100 200}",pt))
	}
	pt2 := scalePoint(*pt,2)
	if pt2.x != 200 || pt2.y != 400 {
		panic(fmt.Errorf("scalePoint got %v, must {200 400}",pt2))
	}
	setScale(pt,3)
	if pt.x != 300 || pt.y != 600 {
		panic(fmt.Errorf("setScale got %v, must &{300 600}",pt))
	}
}
`
	ctx := ixgo.NewContext(0)
	ctx.AddImportFile("pkg", "pkg.go", pkg)
	_, err := ctx.RunFile("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestLinknameExtern(t *testing.T) {
	pkg := `package pkg
func add(v ...int) (sum int) {
	for _, n := range v {
		sum += n
	}
	return
}
`
	src := `package main
import (
	_ "unsafe"
	_ "pkg"
	"fmt"
)

//go:linkname add pkg.add
func add(v ...int) int

type point struct {
	x int
	y int
}

//go:linkname newPoint pkg.New
func newPoint(x int, y int) *point

//go:linkname scalePoint pkg.point.scale
func scalePoint(point,int) point

//go:linkname setScale pkg.(*point).setScale
func setScale(*point,int)

func main() {
	v := add(100,200,300)
	if v != 600 {
		panic(fmt.Errorf("add got %v, must 600",v))
	}
	pt := newPoint(100,200)
	if pt == nil || pt.x != 100 || pt.y != 200 {
		panic(fmt.Errorf("newPoint got %v, must &{100 200}",pt))
	}
	pt2 := scalePoint(*pt,2)
	if pt2.x != 200 || pt2.y != 400 {
		panic(fmt.Errorf("scalePoint got %v, must {200 400}",pt2))
	}
	setScale(pt,3)
	if pt.x != 300 || pt.y != 600 {
		panic(fmt.Errorf("setScale got %v, must &{300 600}",pt))
	}
}
`
	type point struct {
		x int
		y int
	}
	ctx := ixgo.NewContext(0)
	ctx.AddImportFile("pkg", "pkg.go", pkg)
	ctx.RegisterExternal("pkg.New", func(x int, y int) *point {
		return &point{x, y}
	})
	ctx.RegisterExternal("pkg.point.scale", func(pt point, n int) point {
		return point{pt.x * n, pt.y * n}
	})
	ctx.RegisterExternal("pkg.(*point).setScale", func(pt *point, n int) {
		pt.x *= n
		pt.y *= n
	})
	_, err := ctx.RunFile("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestLinknameVar(t *testing.T) {
	pkg := `package pkg
var n int = 100
func N() int {
	return n
}
`
	src := `package main
import (
	_ "unsafe"
	"pkg"
	"fmt"
)

//go:linkname v pkg.n
var v int

//go:linkname e pkg.e
var e int

func main() {
	if v != 100 {
		panic(fmt.Errorf("v got %v, must 100",v))
	}
	v = 200
	if pkg.N() != 200 {
		panic(fmt.Errorf("pkg.N got %v, must 200",pkg.N()))
	}
	if e != 100 {
		panic(fmt.Errorf("3 got %v, must 100",e))
	}
}
`
	ctx := ixgo.NewContext(0)
	ctx.AddImportFile("pkg", "pkg.go", pkg)
	var e int = 100
	ctx.RegisterExternal("pkg.e", &e)
	_, err := ctx.RunFile("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestLinknamePkg(t *testing.T) {
	src := `package main
import (
	_ "unsafe"
	_ "strings"
	"os"
	"bytes"
)

//go:linkname stdout os.Stdout
var stdout *os.File

//go:linkname join strings.Join
func join(elems []string, sep string) string

//go:linkname writeBuffer bytes.(*Buffer).Write
func writeBuffer(buf *bytes.Buffer, data []byte) (n int, err error)

func main() {
	if stdout != os.Stdout {
		panic("error stdout")
	}
	if v := join([]string{"hello","world"},","); v != "hello,world" {
		panic("error join "+v)
	}
	var buf bytes.Buffer
	writeBuffer(&buf,[]byte("hello"))
	if v := buf.String(); v != "hello" {
		panic("error write buffer "+v)
	}
}
`
	ctx := ixgo.NewContext(0)
	_, err := ctx.RunFile("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestLinknameError3(t *testing.T) {
	pkg := `package pkg
var v int = 100
`
	src := `package main
import (
	_ "unsafe"
	_ "pkg"
)

//go:linkname a pkg.v
var a int = 200

func main() {
}
`
	ctx := ixgo.NewContext(0)
	ctx.AddImportFile("pkg", "pkg.go", pkg)
	_, err := ctx.RunFile("main.go", src, nil)
	if err == nil {
		t.Fatal("must error")
	}
	if !strings.Contains(err.Error(), `duplicated definition of symbol pkg.v, from main and pkg`) {
		t.Fatal(err)
	}
}
