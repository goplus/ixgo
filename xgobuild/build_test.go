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

package xgobuild

import (
	"bytes"
	"errors"
	"fmt"
	"go/constant"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/goplus/gogen"
	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/xgobuild/typesdata"
	"github.com/goplus/mod/modfile"
	"github.com/goplus/xgo/parser"
	"github.com/goplus/xgo/parser/fsx"
	"github.com/goplus/xgo/parser/fsx/memfs"
	"golang.org/x/tools/go/gcexportdata"

	_ "github.com/goplus/ixgo/backend/stack"
	_ "github.com/goplus/ixgo/pkg/bytes"
	_ "github.com/goplus/ixgo/xgobuild/pkg/dql"
	_ "github.com/goplus/ixgo/xgobuild/pkg/encoding"
	_ "github.com/goplus/ixgo/xgobuild/pkg/gsh"
	_ "github.com/goplus/ixgo/xgobuild/pkg/tpl"
)

func gopClTest(t *testing.T, gopcode, expected string) {
	gopClTestEx(t, "main.xgo", gopcode, expected)
}

func gopClTestEx(t *testing.T, filename string, gopcode, expected string) {
	gopClTestWith(t, ixgo.NewContext(0), filename, gopcode, expected)
}

func gopClTestWith(t *testing.T, ctx *ixgo.Context, filename string, gopcode, expected string) {
	data, err := BuildFile(ctx, filename, gopcode)
	if err != nil {
		t.Fatalf("build xgo error: %v", err)
	}
	if string(data) != expected {
		fmt.Println("build xgo error:")
		fmt.Println(string(data))
		t.Fail()
	}
}

func TestXGo(t *testing.T) {
	gopClTest(t, `
echo "XGo"
`, `package main

import "fmt"
//line main.xgo:2
func main() {
//line main.xgo:2:1
	fmt.Println("XGo")
}
`)
}

func TestModeFlags(t *testing.T) {
	ixgoModes := ixgo.LastMode | (ixgo.LastMode - 1)
	if overlap := (StaticLoad | NormalizeExport) & ixgoModes; overlap != 0 {
		t.Fatalf("xgobuild mode flags overlap ixgo flags: %#x", overlap)
	}
	if StaticLoad&NormalizeExport != 0 {
		t.Fatal("xgobuild mode flags overlap")
	}
	for _, tc := range []struct {
		name string
		mode ixgo.Mode
	}{
		{"dynamic", ixgo.DisableMemo | ixgo.EnableGCExecutionPlan},
		{"static", StaticLoad | NormalizeExport},
		{"combined", StaticLoad | NormalizeExport | ixgo.DisableMemo | ixgo.EnableGCExecutionPlan},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := NewContext(ixgo.NewContext(tc.mode))
			if got, want := ctx.Importer == nil, tc.mode&StaticLoad != 0; got != want {
				t.Fatalf("static loader = %v; want %v", got, want)
			}
			if got, want := ctx.Context.Mode, tc.mode|ixgo.CheckGopOverloadFunc; got != want {
				t.Fatalf("mode = %#x; want %#x", got, want)
			}
		})
	}
}

func TestCustomAutoLambdas(t *testing.T) {
	const pkgPath = "example.com/tspx"
	ctx := ixgo.NewContext(StaticLoad)
	err := ctx.AddImportFile(pkgPath, "tspx.go", `package tspx

type MyGame struct{}

func (*MyGame) Main() {}

func (*MyGame) Step(n int) {}

func OnStart(body func()) {
	body()
}

func RepeatUntil(__xgo_autoclosure_cond func() bool, body func()) {
	for !__xgo_autoclosure_cond() {
		body()
	}
}

func When(__xgo_autoclosure_cond func() bool, body func()) {
	if __xgo_autoclosure_cond() {
		body()
	}
}

func ForEver(body func()) {
	for {
		body()
	}
}
`)
	if err != nil {
		t.Fatal(err)
	}

	proj := RegisterClassFileType(".tspx", "MyGame", nil, pkgPath)
	proj.AutoLambdas = map[string]int{
		"forEver":     0,
		"onStart":     0,
		"repeatUntil": 1,
		"when":        1,
	}

	gopClTestWith(t, ctx, "main.tspx", `
onStart {
	x := 1
	repeatUntil x > 10 {
		echo "Hi"
		x++
	}
	when x == 11 {
		echo "x = 11"
	}
	forEver {
		step 1
	}
}
`, `package main

import (
	"example.com/tspx"
	"fmt"
)

type MyGame struct {
	tspx.MyGame
}
//line main.tspx:2
func (this *MyGame) MainEntry() {
//line main.tspx:2:1
	tspx.OnStart(func() {
//line main.tspx:3:1
		x := 1
//line main.tspx:4:1
		tspx.RepeatUntil(func() bool {
//line main.tspx:4:1
			return x > 10
		}, func() {
//line main.tspx:5:1
			fmt.Println("Hi")
//line main.tspx:6:1
			x++
		})
//line main.tspx:8:1
		tspx.When(func() bool {
//line main.tspx:8:1
			return x == 11
		}, func() {
//line main.tspx:9:1
			fmt.Println("x = 11")
		})
//line main.tspx:11:1
		tspx.ForEver(func() {
//line main.tspx:12:1
			this.Step(1)
		})
	})
}
func (this *MyGame) Main() {
	(*tspx.MyGame).Main(&this.MyGame)
}
func main() {
	new(MyGame).Main()
}
`)
}

func TestXGoInit(t *testing.T) {
	gopClTestEx(t, `Rect.gox`, `
var (
	w,h = 10,20
	color int
	border float64 = 1.2
)

echo *this
`, `package main

import "fmt"

type Rect struct {
	w      int
	h      int
	color  int
	border float64
}
//line Rect.gox:8
func (this *Rect) Main() {
	this.XGo_Init()
//line Rect.gox:8:1
	fmt.Println(*this)
}
func (this *Rect) XGo_Init() *Rect {
	this.w, this.h = 10, 20
	this.border = 1.2
	return this
}
func main() {
	new(Rect).Main()
}
`)
}

func TestGox(t *testing.T) {
	gopClTestEx(t, "Rect.gox", `
println "Go+"
`, `package main

import "fmt"

type Rect struct {
}
//line Rect.gox:2
func (this *Rect) Main() {
//line Rect.gox:2:1
	fmt.Println("Go+")
}
func main() {
	new(Rect).Main()
}
`)
	gopClTestEx(t, "Rect.gox", `
var (
	Buffer
	v int
)
type Buffer struct {
	buf []byte
}
println "Go+"
`, `package main

import "fmt"

type Buffer struct {
	buf []byte
}
type Rect struct {
	Buffer
	v int
}
//line Rect.gox:9
func (this *Rect) Main() {
//line Rect.gox:9:1
	fmt.Println("Go+")
}
func main() {
	new(Rect).Main()
}
`)
	gopClTestEx(t, "Rect.gox", `
var (
	*Buffer
	v int
)
type Buffer struct {
	buf []byte
}
println "Go+"
`, `package main

import "fmt"

type Buffer struct {
	buf []byte
}
type Rect struct {
	*Buffer
	v int
}
//line Rect.gox:9
func (this *Rect) Main() {
//line Rect.gox:9:1
	fmt.Println("Go+")
}
func main() {
	new(Rect).Main()
}
`)
	gopClTestEx(t, "Rect.gox", `
import "bytes"
var (
	*bytes.Buffer
	v int
)
println "Go+"
`, `package main

import (
	"bytes"
	"fmt"
)

type Rect struct {
	*bytes.Buffer
	v int
}
//line Rect.gox:7
func (this *Rect) Main() {
//line Rect.gox:7:1
	fmt.Println("Go+")
}
func main() {
	new(Rect).Main()
}
`)
	gopClTestEx(t, "Rect.gox", `
import "bytes"
var (
	bytes.Buffer
	v int
)
println "Go+"
`, `package main

import (
	"bytes"
	"fmt"
)

type Rect struct {
	bytes.Buffer
	v int
}
//line Rect.gox:7
func (this *Rect) Main() {
//line Rect.gox:7:1
	fmt.Println("Go+")
}
func main() {
	new(Rect).Main()
}
`)
}

func TestBig(t *testing.T) {
	gopClTest(t, `
a := 1/2r
echo a+1/2r
`, `package main

import (
	"fmt"
	"github.com/qiniu/x/xgo/ng"
	"math/big"
)
//line main.xgo:2
func main() {
//line main.xgo:2:1
	a := ng.Bigrat_Init__2(big.NewRat(1, 2))
//line main.xgo:3:1
	fmt.Println((ng.Bigrat).XGo_Add(a, ng.Bigrat_Init__2(big.NewRat(1, 2))))
}
`)
}

func TestBuiltin(t *testing.T) {
	ixgo.RegisterCustomBuiltin("typeof", reflect.TypeOf)
	gopClTest(t, `
v := typeof(100)
echo(v)
`, `package main

import "fmt"
//line main.xgo:2
func main() {
//line main.xgo:2:1
	v := typeof(100)
//line main.xgo:3:1
	fmt.Println(v)
}
`)
}

func TestIoxLines(t *testing.T) {
	gopClTest(t, `
import "io"

var r io.Reader

for line <- lines(r) {
	println line
}
`, `package main

import (
	"fmt"
	"github.com/qiniu/x/osx"
	"io"
)

var r io.Reader
//line main.xgo:6
func main() {
	for
//line main.xgo:6:1
	line := range osx.Lines(r) {
//line main.xgo:7:1
		fmt.Println(line)
	}
}
`)
}

func TestErrorWrap(t *testing.T) {
	gopClTest(t, `
import (
    "strconv"
)

func add(x, y string) (int, error) {
    return strconv.Atoi(x)? + strconv.Atoi(y)?, nil
}

func addSafe(x, y string) int {
    return strconv.Atoi(x)?:0 + strconv.Atoi(y)?:0
}

echo add("100", "23")!

sum, err := add("10", "abc")
echo sum, err

echo addSafe("10", "abc")
`, `package main

import (
	"fmt"
	"github.com/qiniu/x/errors"
	"strconv"
)
//line main.xgo:6:1
func add(x string, y string) (int, error) {
//line main.xgo:7:1
	var _autoGo_1 int
//line main.xgo:7:1
	{
//line main.xgo:7:1
		var _xgo_err error
//line main.xgo:7:1
		_autoGo_1, _xgo_err = strconv.Atoi(x)
//line main.xgo:7:1
		if _xgo_err != nil {
//line main.xgo:7:1
			_xgo_err = errors.NewFrame(_xgo_err, "strconv.Atoi(x)", "main.xgo", 7, "main.add")
//line main.xgo:7:1
			return 0, _xgo_err
		}
//line main.xgo:7:1
		goto _autoGo_2
	_autoGo_2:
//line main.xgo:7:1
	}
//line main.xgo:7:1
	var _autoGo_3 int
//line main.xgo:7:1
	{
//line main.xgo:7:1
		var _xgo_err error
//line main.xgo:7:1
		_autoGo_3, _xgo_err = strconv.Atoi(y)
//line main.xgo:7:1
		if _xgo_err != nil {
//line main.xgo:7:1
			_xgo_err = errors.NewFrame(_xgo_err, "strconv.Atoi(y)", "main.xgo", 7, "main.add")
//line main.xgo:7:1
			return 0, _xgo_err
		}
//line main.xgo:7:1
		goto _autoGo_4
	_autoGo_4:
//line main.xgo:7:1
	}
//line main.xgo:7:1
	return _autoGo_1 + _autoGo_3, nil
}
//line main.xgo:10:1
func addSafe(x string, y string) int {
//line main.xgo:11:1
	return func() (_xgo_ret int) {
//line main.xgo:11:1
		var _xgo_err error
//line main.xgo:11:1
		_xgo_ret, _xgo_err = strconv.Atoi(x)
//line main.xgo:11:1
		if _xgo_err != nil {
//line main.xgo:11:1
			return 0
		}
//line main.xgo:11:1
		return
	}() + func() (_xgo_ret int) {
//line main.xgo:11:1
		var _xgo_err error
//line main.xgo:11:1
		_xgo_ret, _xgo_err = strconv.Atoi(y)
//line main.xgo:11:1
		if _xgo_err != nil {
//line main.xgo:11:1
			return 0
		}
//line main.xgo:11:1
		return
	}()
}
//line main.xgo:14
func main() {
//line main.xgo:14:1
	fmt.Println(func() (_xgo_ret int) {
//line main.xgo:14:1
		var _xgo_err error
//line main.xgo:14:1
		_xgo_ret, _xgo_err = add("100", "23")
//line main.xgo:14:1
		if _xgo_err != nil {
//line main.xgo:14:1
			_xgo_err = errors.NewFrame(_xgo_err, "add(\"100\", \"23\")", "main.xgo", 14, "main.main")
//line main.xgo:14:1
			panic(_xgo_err)
		}
//line main.xgo:14:1
		return
	}())
//line main.xgo:16:1
	sum, err := add("10", "abc")
//line main.xgo:17:1
	fmt.Println(sum, err)
//line main.xgo:19:1
	fmt.Println(addSafe("10", "abc"))
}
`)
}

func TestGsh(t *testing.T) {
	gopClTestEx(t, "exec.gsh", `
gop "run", "./foo"
exec "gop run ./foo"
exec "FOO=100 gop run ./foo"
exec {"FOO": "101"}, "gop", "run", "./foo"
exec "gop", "run", "./foo"
exec "ls $HOME"
ls "${HOME}"

`, `package main

import "github.com/qiniu/x/gsh"

type exec struct {
	gsh.App
}
//line exec.gsh:2
func (this *exec) MainEntry() {
//line exec.gsh:2:1
	this.XGo_Exec("gop", "run", "./foo")
//line exec.gsh:3:1
	this.Exec__1("gop run ./foo")
//line exec.gsh:4:1
	this.Exec__1("FOO=100 gop run ./foo")
//line exec.gsh:5:1
	this.Exec__0(map[string]string{"FOO": "101"}, "gop", "run", "./foo")
//line exec.gsh:6:1
	this.Exec__2("gop", "run", "./foo")
//line exec.gsh:7:1
	this.Exec__1("ls $HOME")
//line exec.gsh:8:1
	this.XGo_Exec("ls", this.XGo_Env("HOME"))
}
func (this *exec) Main() {
	gsh.XGot_App_Main(this)
}
func main() {
	new(exec).Main()
}
`)
}

var patch_data = `package gsh

import (
	"fmt"
	"github.com/qiniu/x/gsh"
)

const (
	Version = "ver@patch"
)

var Zero = &Point{0,0}

type MyPoint = Point

type Point struct {
	X int
	Y int
}

func (p *Point) Info() {
	println(p.X, p.Y)
}

type Info interface {
	Info()
}

func Dump(i Info) {
	i.Info()
}

func XGot_App_XGox_GetWidget[T any](app any, name string) {
	var _ gsh.App
	fmt.Printf("%T, %T, %v\n", app, (*T)(nil), name)
}
`

func TestPackagePatch(t *testing.T) {
	ctx := ixgo.NewContext(0)
	err := ctx.RegisterPatch("github.com/qiniu/x/gsh", patch_data)
	if err != nil {
		t.Fatal(err)
	}
	gopClTestWith(t, ctx, "main.gsh", `
getWidget(int,"info")
pt := &Point{100,200}
pt.Info()
println(pt.X)
dump(pt)

// var
dump(Zero)
// const
println(Version)
// alias
pt2 := &MyPoint{1,2}
dump(pt2)
`, `package main

import (
	"fmt"
	"github.com/qiniu/x/gsh"
	gsh1 "github.com/qiniu/x/gsh@patch"
)

type App struct {
	gsh.App
}
//line main.gsh:2
func (this *App) MainEntry() {
//line main.gsh:2:1
	gsh1.XGot_App_XGox_GetWidget[int](this, "info")
//line main.gsh:3:1
	pt := &gsh1.Point{100, 200}
//line main.gsh:4:1
	pt.Info()
//line main.gsh:5:1
	fmt.Println(pt.X)
//line main.gsh:6:1
	gsh1.Dump(pt)
//line main.gsh:9:1
	gsh1.Dump(gsh1.Zero)
//line main.gsh:11:1
	fmt.Println(gsh1.Version)
//line main.gsh:13:1
	pt2 := &gsh1.MyPoint{1, 2}
//line main.gsh:14:1
	gsh1.Dump(pt2)
}
func (this *App) Main() {
	gsh.XGot_App_Main(this)
}
func main() {
	new(App).Main()
}
`)
}

func TestPackagePatchNormalize(t *testing.T) {
	ctx := ixgo.NewContext(NormalizeExport)
	err := ctx.RegisterPatch("github.com/qiniu/x/gsh", patch_data)
	if err != nil {
		t.Fatal(err)
	}
	gopClTestWith(t, ctx, "main.gsh", `
getWidget(int,"info")
pt := &Point{100,200}
pt.Info()
println(pt.X)
dump(pt)

// var
dump(Zero)
// const
println(Version)
// alias
pt2 := &MyPoint{1,2}
dump(pt2)
`, `package main

import (
	"fmt"
	"github.com/qiniu/x/gsh"
)

type App struct {
	gsh.App
}
//line main.gsh:2
func (this *App) MainEntry() {
//line main.gsh:2:1
	gsh.XGot_App_XGox_GetWidget[int](this, "info")
//line main.gsh:3:1
	pt := &gsh.Point{100, 200}
//line main.gsh:4:1
	pt.Info()
//line main.gsh:5:1
	fmt.Println(pt.X)
//line main.gsh:6:1
	gsh.Dump(pt)
//line main.gsh:9:1
	gsh.Dump(gsh.Zero)
//line main.gsh:11:1
	fmt.Println(gsh.Version)
//line main.gsh:13:1
	pt2 := &gsh.MyPoint{1, 2}
//line main.gsh:14:1
	gsh.Dump(pt2)
}
func (this *App) Main() {
	gsh.XGot_App_Main(this)
}
func main() {
	new(App).Main()
}
`)
}

func TestPackagePatchNoUse(t *testing.T) {
	ctx := ixgo.NewContext(0)
	err := ctx.RegisterPatch("github.com/qiniu/x/gsh", patch_data)
	if err != nil {
		t.Fatal(err)
	}
	gopClTestWith(t, ctx, "main.gsh", `
ls "${HOME}"
`, `package main

import "github.com/qiniu/x/gsh"

type App struct {
	gsh.App
}
//line main.gsh:2
func (this *App) MainEntry() {
//line main.gsh:2:1
	this.XGo_Exec("ls", this.XGo_Env("HOME"))
}
func (this *App) Main() {
	gsh.XGot_App_Main(this)
}
func main() {
	new(App).Main()
}
`)
}

var (
	gshDemo = `
getWidget(int,"info")
pt := &Point{100,200}
pt.Info()
println(pt.X)
dump(pt)

// var
dump(Zero)
// const
println(Version)
// alias
pt2 := &MyPoint{1,2}
dump(pt2)
`
)

func TestPackagePatchRun(t *testing.T) {
	ctx := ixgo.NewContext(0)
	err := ctx.RegisterPatch("github.com/qiniu/x/gsh", patch_data)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ctx.RunFile("main.gsh", gshDemo, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestPackagePatchNormalizeRun(t *testing.T) {
	ctx := ixgo.NewContext(NormalizeExport)
	err := ctx.RegisterPatch("github.com/qiniu/x/gsh", patch_data)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ctx.RunFile("main.gsh", gshDemo, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestStringSlice(t *testing.T) {
	gopClTest(t, `
println "a".repeat(10)
println "hello".toTitle
`, `package main

import (
	"fmt"
	"strings"
)
//line main.xgo:2
func main() {
//line main.xgo:2:1
	fmt.Println(strings.Repeat("a", 10))
//line main.xgo:3:1
	fmt.Println(strings.ToTitle("hello"))
}
`)
}

func TestEcho(t *testing.T) {
	gopClTest(t, `
echo type(100)
`, `package main

import (
	"fmt"
	"reflect"
)
//line main.xgo:2
func main() {
//line main.xgo:2:1
	fmt.Println(reflect.TypeOf(100))
}
`)
}

var (
	tplDemo = `import "gop/tpl"

cl := tpl` + "`" + `
expr = INT % "," => {
    return tpl.ListOp[int](self, v => {
        return v.(*tpl.Token).Lit.int!
    })
}
` + "`" + `!

echo cl.parseExpr("1, 2, 3", nil)!
`
	tplGo = `package main

import (
	"fmt"
	"github.com/goplus/xgo/tpl"
	"github.com/qiniu/x/errors"
	"strconv"
)
//line main.xgo:3
func main() {
//line main.xgo:3:1
	cl := func() (_xgo_ret tpl.Compiler) {
//line main.xgo:3:1
		var _xgo_err error
//line main.xgo:3:1
		_xgo_ret, _xgo_err = tpl.NewEx(` + "`" + `
expr = INT % "," => {
    return tpl.ListOp[int](self, v => {
        return v.(*tpl.Token).Lit.int!
    })
}
` + "`" + `, "main.xgo", 3, 10, "expr", func(self []interface{}) interface{} {
//line main.xgo:5:1
			return tpl.ListOp[int](self, func(v any) int {
//line main.xgo:6:1
				return func() (_xgo_ret int) {
//line main.xgo:6:1
					var _xgo_err error
//line main.xgo:6:1
					_xgo_ret, _xgo_err = strconv.Atoi(v.(*tpl.Token).Lit)
//line main.xgo:6:1
					if _xgo_err != nil {
//line main.xgo:6:1
						_xgo_err = errors.NewFrame(_xgo_err, "v.(*tpl.Token).Lit.int", "main.xgo", 6, "main.main")
//line main.xgo:6:1
						panic(_xgo_err)
					}
//line main.xgo:6:1
					return
				}()
			})
		})
//line main.xgo:3:1
		if _xgo_err != nil {
//line main.xgo:3:1
			_xgo_err = errors.NewFrame(_xgo_err, "tpl` + "`" + `\nexpr = INT % \",\" => {\n    return tpl.ListOp[int](self, v => {\n        return v.(*tpl.Token).Lit.int!\n    })\n}\n` + "`" + `", "main.xgo", 3, "main.main")
//line main.xgo:3:1
			panic(_xgo_err)
		}
//line main.xgo:3:1
		return
	}()
//line main.xgo:11:1
	fmt.Println(func() (_xgo_ret interface{}) {
//line main.xgo:11:1
		var _xgo_err error
//line main.xgo:11:1
		_xgo_ret, _xgo_err = cl.ParseExpr("1, 2, 3", nil)
//line main.xgo:11:1
		if _xgo_err != nil {
//line main.xgo:11:1
			_xgo_err = errors.NewFrame(_xgo_err, "cl.parseExpr(\"1, 2, 3\", nil)", "main.xgo", 11, "main.main")
//line main.xgo:11:1
			panic(_xgo_err)
		}
//line main.xgo:11:1
		return
	}())
}
`
)

func TestTplPatch(t *testing.T) {
	ctx := ixgo.NewContext(NormalizeExport)
	gopClTestWith(t, ctx, "main.xgo", tplDemo, tplGo)
}

func TestTplPatchRun(t *testing.T) {
	ctx := ixgo.NewContext(0)
	_, err := ctx.RunFile("main.xgo", tplDemo, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestTplPatchStaticLoad(t *testing.T) {
	ctx := ixgo.NewContext(StaticLoad | NormalizeExport)
	bctx := NewContext(ctx)
	if bctx.Importer != nil {
		t.Fatalf("bad static load")
	}
	for i := 0; i < 10; i++ {
		pkg, err := bctx.ParseFile("main.xgo", tplDemo)
		if err != nil {
			t.Fatal(err)
		}
		data, err := pkg.ToSource()
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != tplGo {
			t.Fatalf("bad result:\n%v", string(data))
		}
		_, err = ctx.RunFile("main.go", data, nil)
		if err != nil {
			t.Fatal(err)
		}
	}
}

var dqlXGo = `
doc := xgo` + "`" + `
x, y := "Hi", 123
echo x
print y
` + "`" + `!

stmts := doc.shadowEntry.body.list.*@(self.class == "ExprStmt")
for fn in stmts.x@(self.class == "CallExpr").fun@(self.class == "Ident") {
	echo fn.$name
}
`

func TestDqlXGo(t *testing.T) {
	ctx := ixgo.NewContext(0)
	_, err := ctx.RunFile("main.xgo", dqlXGo, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestImportIncompleteDependency(t *testing.T) {
	c := NewContext(ixgo.NewContext(0))
	c.pkgs["bytes"] = types.NewPackage("bytes", "bytes")

	pkg, err := c.Import("bytes")
	if err != nil {
		t.Fatalf("Import(bytes): %v", err)
	}
	if !pkg.Complete() {
		t.Fatal("Import(bytes) returned an incomplete package")
	}
	if pkg.Scope().Lookup("NewBuffer") == nil {
		t.Fatal("missing bytes.NewBuffer")
	}
	if again, err := c.Import("bytes"); err != nil || again != pkg {
		t.Fatalf("second Import(bytes) = %p, %v, want %p, nil", again, err, pkg)
	}
}

func registerExportData(t *testing.T, pkg *types.Package, deps map[string]string) {
	t.Helper()
	pkg.MarkComplete()
	var data bytes.Buffer
	if err := gcexportdata.Write(&data, token.NewFileSet(), pkg); err != nil {
		t.Fatal(err)
	}
	ixgo.RegisterPackage(&ixgo.Package{
		Path:   pkg.Path(),
		Name:   pkg.Name(),
		Deps:   deps,
		Import: typesdata.ImportFunc(pkg.Path(), data.Bytes()),
	})
}

// registerSourceExports records all direct imports in Deps, including imports
// used only inside function bodies, just as the package exporter does.
func registerSourceExports(t *testing.T, files map[string]string, paths ...string) {
	t.Helper()
	src := ixgo.NewContext(0)
	for p, code := range files {
		if err := src.AddImportFile(p, "src.go", code); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range paths {
		pkg := src.SourcePackage(path)
		if err := pkg.Load(); err != nil {
			t.Fatal(err)
		}
		deps := make(map[string]string)
		for _, dep := range pkg.Package.Imports() {
			deps[dep.Path()] = dep.Name()
		}
		registerExportData(t, pkg.Package, deps)
	}
}

func TestImportExportDependency(t *testing.T) {
	dep, err := ixgo.NewContext(0).Loader.Import("bytes")
	if err != nil {
		t.Fatal(err)
	}
	// The outer package uses both a loader-backed type and a type from
	// another export reader. Importing either dependency must preserve it.
	inner := types.NewPackage("ixgo.test/inner", "inner")
	name := types.NewTypeName(token.NoPos, inner, "ID", nil)
	id := types.NewNamed(name, types.Typ[types.Int], nil)
	inner.Scope().Insert(name)
	inner.Scope().Insert(types.NewVar(token.NoPos, inner, "Buf", dep.Scope().Lookup("Buffer").Type()))
	registerExportData(t, inner, map[string]string{"bytes": "bytes"})

	outer := types.NewPackage("ixgo.test/outer", "outer")
	outer.Scope().Insert(types.NewVar(token.NoPos, outer, "Key", id))
	outer.Scope().Insert(types.NewVar(token.NoPos, outer, "Buf", dep.Scope().Lookup("Buffer").Type()))
	// The export data also mentions bytes, although only inner is declared.
	registerExportData(t, outer, map[string]string{inner.Path(): inner.Name()})

	ctx := ixgo.NewContext(NormalizeExport)
	if err := ctx.RegisterPatch("bytes", "package bytes\nconst Patched = 1"); err != nil {
		t.Fatal(err)
	}
	c := NewContext(ctx)
	if _, err := c.Import(outer.Path()); err != nil {
		t.Fatalf("Import(outer): %v", err)
	}
	_, err = c.ParseFile("main.xgo", `
import (
	"ixgo.test/outer"
	"ixgo.test/inner"
	"bytes"
)
var key inner.ID = outer.Key
var buf bytes.Buffer = outer.Buf
println key, buf, inner.Buf, bytes.NewBuffer(nil), bytes.Patched
`)
	if err != nil {
		t.Fatal(err)
	}
}

func TestImportUnlistedDependency(t *testing.T) {
	// Export data can reference a type that isn't listed in Package.Deps.
	dep, err := ixgo.NewContext(0).Loader.Import("bytes")
	if err != nil {
		t.Fatal(err)
	}
	helper := types.NewPackage("ixgo.test/helper", "helper")
	buf := types.NewPointer(dep.Scope().Lookup("Buffer").Type())
	helper.Scope().Insert(types.NewVar(token.NoPos, helper, "Buf", buf))
	registerExportData(t, helper, nil)

	c := NewContext(ixgo.NewContext(0))
	if _, err := c.Import(helper.Path()); err != nil {
		t.Fatal(err)
	}
	_, err = c.ParseFile("main.xgo", `
import (
	"ixgo.test/helper"
	"bytes"
)
var _ *bytes.Buffer = helper.Buf
var _ *bytes.Buffer = bytes.NewBuffer(nil)
`)
	if err != nil {
		t.Fatal(err)
	}
}

func TestImportIdentityAcrossParses(t *testing.T) {
	const depPath = "ixgo.test/separate"
	const depSource = "package separate\ntype ID int\n"
	// Export identity with a dependency that the importing context cannot
	// resolve yet. Only some of its declarations depend on separate.ID.
	src := ixgo.NewContext(0)
	if err := src.AddImportFile(depPath, "separate.go", depSource); err != nil {
		t.Fatal(err)
	}
	if err := src.AddImportFile("ixgo.test/identity", "identity.go", `package identity
import "ixgo.test/separate"
type ID int
var Other separate.ID
type List[T ~int | ~string] []T
type Box struct { Values List[separate.ID] }
type Node struct { Next *Node; IDs map[ID]List[ID] }
type Reader interface { Read() separate.ID }
type Handle int
func (Handle) Get() separate.ID { return Other }
`); err != nil {
		t.Fatal(err)
	}
	identity, err := src.Loader.Import("ixgo.test/identity")
	if err != nil {
		t.Fatal(err)
	}
	registerExportData(t, identity, map[string]string{depPath: "separate"})

	ctx := ixgo.NewContext(0)
	ctx.Lookup = func(string, string) (string, bool) { return "", false }
	c := NewContext(ctx)
	parse := func(file, src string) types.Type {
		t.Helper()
		pkg, err := c.ParseFile(file, src)
		if err != nil {
			t.Fatal(err)
		}
		return pkg.MainPkg().Types.Scope().Lookup("Value").Type()
	}
	const source = `
import "ixgo.test/identity"
var Value identity.ID
`
	first, second := parse("a.xgo", source), parse("b.xgo", source)
	if !types.Identical(first, second) {
		t.Error("identity.ID changed between parses")
	}
	pkg, err := c.Import(identity.Path())
	if err != nil {
		t.Fatal(err)
	}
	if !types.Identical(first, pkg.Scope().Lookup("ID").Type()) {
		t.Error("Import returned a different identity.ID than ParseFile")
	}
	if _, err := c.Import(depPath); err == nil {
		t.Error("incomplete dependency satisfied an explicit import")
	}

	// Resolving Other later must not change the independent ID declaration.
	if err := ctx.AddImportFile(depPath, "separate.go", depSource); err != nil {
		t.Fatal(err)
	}
	third := parse("c.xgo", `
import "ixgo.test/identity"
import "ixgo.test/separate"
var Value identity.ID
var _ separate.ID = identity.Other
var _ separate.ID = identity.Box{}.Values[0]
var _ separate.ID = identity.Handle(0).Get()
var reader identity.Reader
var _ separate.ID = reader.Read()
var _ identity.ID = identity.Node{}.IDs[0][0]
`)
	if !types.Identical(first, third) {
		t.Error("identity.ID changed after resolving separate")
	}
}

func TestImportNestedDependencyAcrossParses(t *testing.T) {
	const (
		base       = "ixgo.test/nested/"
		leafSource = "package leaf\ntype ID int\nfunc NewID() ID { return 1 }"
	)
	// Top's export data contains mid.Box, while viaalias refers only to
	// mid.Alias and mid.Key. Neither export includes mid.NewBox or leaf.NewID.
	registerSourceExports(t, map[string]string{
		base + "leaf": leafSource,
		base + "mid": `package mid
import "ixgo.test/nested/leaf"
type Key int
type Box struct { ID leaf.ID }
type Alias = leaf.ID
func NewBox() Box { return Box{} }`,
		base + "top": `package top
import "ixgo.test/nested/mid"
var Item mid.Box
var Key mid.Key`,
		base + "viaalias": `package viaalias
import "ixgo.test/nested/mid"
var Item mid.Alias
var Key mid.Key`,
	}, base+"mid", base+"top", base+"viaalias")

	for _, tc := range []struct {
		name  string
		mode  ixgo.Mode
		first string
	}{
		{"transitive", 0, "import \"ixgo.test/nested/top\"\nvar K = top.Key"},
		{"alias", 0, "import \"ixgo.test/nested/viaalias\"\nvar K = viaalias.Key"},
		{"static", StaticLoad, "import \"ixgo.test/nested/mid\"\nvar K mid.Key"},
	} {
		for _, order := range [][2]string{{"mid", "leaf"}, {"leaf", "mid"}} {
			t.Run(tc.name+"/"+order[0]+"-first", func(t *testing.T) {
				ctx := ixgo.NewContext(tc.mode)
				c := NewContext(ctx)
				first, err := c.ParseFile("first.xgo", tc.first)
				if err != nil {
					t.Fatal(err)
				}
				if tc.mode == StaticLoad {
					// A failed explicit import must leave the cache ready for a retry.
					if _, err := c.ParseFile("missing.xgo", `import "ixgo.test/nested/leaf"
var _ leaf.ID`); err == nil {
						t.Fatal("a stub satisfied the missing import")
					}
				}
				if err := ctx.AddImportFile(base+"leaf", "leaf.go", leafSource); err != nil {
					t.Fatal(err)
				}
				program := fmt.Sprintf(`import %q
import %q
var K mid.Key
var a mid.Alias
var _ leaf.ID = a
var _ leaf.ID = mid.Box{}.ID
var _ leaf.ID = mid.NewBox().ID
var _ leaf.ID = leaf.NewID()
`, base+order[0], base+order[1])
				second, err := c.ParseFile("second.xgo", program)
				if err != nil {
					t.Fatal(err)
				}
				key := func(p *Package) types.Type { return p.MainPkg().Types.Scope().Lookup("K").Type() }
				if !types.Identical(key(first), key(second)) {
					t.Error("resolving leaf changed the unrelated type mid.Key")
				}
			})
		}
	}
}

func TestImportUnusedDependency(t *testing.T) {
	const unused = "ixgo.test/unused"
	helper := types.NewPackage("ixgo.test/inthelper", "inthelper")
	helper.Scope().Insert(types.NewVar(token.NoPos, helper, "Value", types.Typ[types.Int]))
	registerExportData(t, helper, map[string]string{unused: "unused"})

	ctx := ixgo.NewContext(0)
	ctx.Lookup = func(_, path string) (string, bool) {
		if path == unused {
			t.Errorf("unexpected lookup for unused dependency %s", path)
		}
		return "", false
	}
	if _, err := NewContext(ctx).Import(helper.Path()); err != nil {
		t.Fatal(err)
	}
}

func TestImportImplementationOnlyDependency(t *testing.T) {
	const (
		leaf      = "ixgo.test/impl/leaf"
		middle    = "ixgo.test/impl/middle"
		helper    = "ixgo.test/impl/helper"
		leafSrc   = "package leaf\ntype ID int\nconst X ID = 1"
		middleSrc = `package middle
import "ixgo.test/impl/leaf"
var X = leaf.X`
	)
	registerSourceExports(t, map[string]string{
		leaf:   leafSrc,
		middle: middleSrc,
		helper: `package helper
import "ixgo.test/impl/middle"
func Value() int { return int(middle.X) }`,
	}, helper)

	ctx := ixgo.NewContext(0)
	if err := ctx.AddImportFile(middle, "middle.go", middleSrc); err != nil {
		t.Fatal(err)
	}
	ctx.Lookup = func(_, path string) (string, bool) {
		if path == leaf {
			t.Errorf("unexpected lookup for %s", path)
		}
		return "", false
	}
	if _, err := BuildFile(ctx, "first.xgo", `import "ixgo.test/impl/helper"
var _ int = helper.Value()`); err != nil {
		t.Fatal(err)
	}
	// An early load would leave middle.X with an invalid type.
	if err := ctx.AddImportFile(leaf, "leaf.go", leafSrc); err != nil {
		t.Fatal(err)
	}
	if _, err := BuildFile(ctx, "second.xgo", `import "ixgo.test/impl/middle"
import "ixgo.test/impl/leaf"
var _ leaf.ID = middle.X`); err != nil {
		t.Fatal(err)
	}
}

func TestImportLookupDependency(t *testing.T) {
	const path = "ixgo.test/reviewdep"
	dir := t.TempDir()
	src := []byte("package reviewdep\ntype ID int\nfunc NewID() ID { return 1 }\n")
	if err := os.WriteFile(filepath.Join(dir, "dep.go"), src, 0600); err != nil {
		t.Fatal(err)
	}
	lookup := func(_, pkgPath string) (string, bool) {
		return dir, pkgPath == path
	}
	lookupContext := func() *Context {
		ctx := ixgo.NewContext(0)
		ctx.Lookup = lookup
		return NewContext(ctx)
	}

	// Produce export data without warming the importing context's cache.
	dep, err := lookupContext().Import(path)
	if err != nil {
		t.Fatal(err)
	}
	helper := types.NewPackage("ixgo.test/reviewhelper", "reviewhelper")
	helper.Scope().Insert(types.NewVar(token.NoPos, helper, "Value", dep.Scope().Lookup("ID").Type()))
	registerExportData(t, helper, map[string]string{path: dep.Name()})

	const program = `
import (
	"ixgo.test/reviewhelper"
	"ixgo.test/reviewdep"
)
var _ reviewdep.ID = reviewhelper.Value
var _ reviewdep.ID = reviewdep.NewID()
`
	const helperOnly = `
import "ixgo.test/reviewhelper"
println reviewhelper.Value
`
	// Export data alone suffices when the source only imports the helper.
	ctx := ixgo.NewContext(0)
	ctx.Lookup = func(_, pkgPath string) (string, bool) {
		if pkgPath == path {
			t.Errorf("unexpected lookup for %s", path)
		}
		return "", false
	}
	if _, err := BuildFile(ctx, "main.xgo", helperOnly); err != nil {
		t.Fatal(err)
	}

	c := NewContext(ctx)
	if _, err := c.ParseFile("main.xgo", helperOnly); err != nil {
		t.Fatal(err)
	}
	// Reusing the context must not bind the next file to the first file's stub.
	ctx.Lookup = lookup
	if _, err := c.ParseFile("main.xgo", program); err != nil {
		t.Fatalf("parsing both imports after helper alone: %v", err)
	}

	for _, first := range []string{helper.Path(), path} {
		c := lookupContext()
		if _, err := c.Import(first); err != nil {
			t.Fatalf("Import(%q): %v", first, err)
		}
		if _, err := c.ParseFile("main.xgo", program); err != nil {
			t.Errorf("importing %s first: %v", first, err)
		}
	}
}

func TestImportIncompleteResult(t *testing.T) {
	const path = "ixgo.test/partial"
	ixgo.RegisterPackage(&ixgo.Package{
		Path: path,
		Name: "partial",
		Import: func(*token.FileSet, map[string]*types.Package) (*types.Package, error) {
			return types.NewPackage(path, "partial"), nil
		},
	})
	ctx := ixgo.NewContext(StaticLoad | NormalizeExport)
	if err := ctx.RegisterPatch(path, "package partial\nconst Value = 1"); err != nil {
		t.Fatal(err)
	}
	dep := types.NewPackage(path, "partial")
	if err := ctx.Loader.SetImport(path, dep, nil); err != nil {
		t.Fatal(err)
	}
	c := NewContext(ctx)
	defer c.rewindPkgs()
	if _, err := c.Import(path); err == nil {
		t.Fatal("expected an error when both importers return incomplete packages")
	}
	if c.pkgs[path] != nil || len(c.resetPkgs) != 0 {
		t.Fatal("incomplete package was cached or patched")
	}
	dep.MarkComplete()
	if got, err := c.Import(path); err != nil || got != dep {
		t.Fatalf("retry: got %p, want %p, err=%v", got, dep, err)
	}
	if _, err := c.Import(path); err != nil {
		t.Fatal(err)
	}
	if len(c.resetPkgs) != 1 {
		t.Fatalf("patch applied %d times, want once", len(c.resetPkgs))
	}
}

func TestImportFallbackDependency(t *testing.T) {
	const depSrc = `package dep
type ID int
func NewID() ID { return 1 }
`
	for _, result := range []string{"incomplete", "error"} {
		base := "ixgo.test/fallback/" + result
		dep, helper := base+"/dep", base+"/helper"
		registerSourceExports(t, map[string]string{
			dep:    depSrc,
			helper: fmt.Sprintf("package helper\nimport %q\nvar Value dep.ID", dep),
		}, helper)
		read := typesdata.ImportFunc(dep, nil) // empty export data returns an error
		if result == "incomplete" {
			read = func(*token.FileSet, map[string]*types.Package) (*types.Package, error) {
				return types.NewPackage(dep, "dep"), nil
			}
		}
		ixgo.RegisterPackage(&ixgo.Package{Path: dep, Name: "dep", Import: read})

		for _, tc := range []struct {
			name, first, second string
			cached              bool
		}{
			{"helper-first", helper, dep, false},
			{"dep-first", dep, helper, false},
			{"cached-helper", helper, dep, true},
		} {
			t.Run(result+"/"+tc.name, func(t *testing.T) {
				ctx := ixgo.NewContext(0)
				c := NewContext(ctx)
				if tc.cached {
					if _, err := c.ParseFile("first.xgo", fmt.Sprintf("import %q\nvar _ = helper.Value", helper)); err != nil {
						t.Fatal(err)
					}
				}
				if err := ctx.AddImportFile(dep, "dep.go", depSrc); err != nil {
					t.Fatal(err)
				}
				src := fmt.Sprintf(`import %q
import %q
var _ dep.ID = helper.Value
var _ dep.ID = dep.NewID()
`, tc.first, tc.second)
				if _, err := c.ParseFile("main.xgo", src); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestBuildDirAndParseAPIs(t *testing.T) {
	dir := t.TempDir()
	src := []byte("echo \"hi\"\n")
	if err := os.WriteFile(filepath.Join(dir, "main.xgo"), src, 0644); err != nil {
		t.Fatal(err)
	}
	ctx := ixgo.NewContext(0)
	data, err := BuildDir(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 {
		t.Fatal("BuildDir empty")
	}
	data, err = BuildFSDir(ctx, fsx.Local, dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 {
		t.Fatal("BuildFSDir empty")
	}

	c := NewContext(ctx)
	pkg, err := c.ParseDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if pkg.MainPkg() == nil {
		t.Fatal("MainPkg")
	}
	ast, err := pkg.ToAst()
	if err != nil || ast == nil {
		t.Fatal("ToAst", err)
	}
	var n int
	pkg.ForEachFile(func(_ *gogen.Package, _ string) { n++ })
	if n == 0 {
		t.Fatal("ForEachFile")
	}
	files, err := c.ParseFiles([]string{filepath.Join(dir, "main.xgo")})
	if err != nil || files == nil {
		t.Fatal("ParseFiles", err)
	}

	empty := &Package{}
	if empty.MainPkg() != nil {
		t.Fatal("empty MainPkg")
	}
	if _, err := empty.ToSource(); err == nil {
		t.Fatal("empty ToSource")
	}
	if _, err := empty.ToAst(); err == nil {
		t.Fatal("empty ToAst")
	}
	empty.ForEachFile(func(_ *gogen.Package, _ string) {})

	eval := ixgo.NewContext(0)
	eval.SetEvalMode(true)
	_ = NewContext(eval)
	static := ixgo.NewContext(StaticLoad)
	cstatic := NewContext(static)
	if _, err := cstatic.Import("fmt"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Import("fmt"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Import("fmt"); err != nil {
		t.Fatal("cached import")
	}
	if _, err := BuildDir(ctx, filepath.Join(dir, "missing")); err == nil {
		t.Fatal("BuildDir missing")
	}
	if _, err := BuildFSDir(ctx, fsx.Local, filepath.Join(dir, "missing")); err == nil {
		t.Fatal("BuildFSDir missing")
	}
	if _, err := c.ParseDir(filepath.Join(dir, "missing")); err == nil {
		t.Fatal("ParseDir missing")
	}
	if _, err := c.ParseFiles([]string{filepath.Join(dir, "missing.xgo")}); err == nil {
		t.Fatal("ParseFiles missing")
	}

	ixgo.RegisterPackage(&ixgo.Package{
		Name: "coverimp",
		Path: "ixgo.test/coverimp",
		Import: func(fset *token.FileSet, pkgs map[string]*types.Package) (*types.Package, error) {
			p := types.NewPackage("ixgo.test/coverimp", "coverimp")
			p.MarkComplete()
			return p, nil
		},
	})
	if _, err := c.Import("ixgo.test/coverimp"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Import("ixgo.test/coverimp/missing"); err == nil {
		t.Fatal("expected import error")
	}

	norm := ixgo.NewContext(NormalizeExport)
	if err := RegisterPackagePatch(norm, "example.com/owned", "package owned\n"); err != nil {
		t.Fatal(err)
	}
	cn := NewContext(norm)
	if !cn.isOwnedPackage("example.com/owned") {
		t.Fatal("expected owned patch package")
	}
	ixgo.RegisterPackage(&ixgo.Package{
		Name: "goppkg",
		Path: "example.com/goppkg",
		UntypedConsts: map[string]ixgo.UntypedConst{
			"GopPackage": {Typ: "untyped bool", Value: constant.MakeBool(true)},
		},
	})
	ixgo.RegisterPackage(&ixgo.Package{
		Name: "xgopkg",
		Path: "example.com/xgopkg",
		UntypedConsts: map[string]ixgo.UntypedConst{
			"XGoPackage": {Typ: "untyped bool", Value: constant.MakeBool(true)},
		},
	})
	if !c.isOwnedPackage("example.com/goppkg") || !c.isOwnedPackage("example.com/xgopkg") {
		t.Fatal("isOwnedPackage consts")
	}
}

func TestClassKindAndRegister(t *testing.T) {
	if _, ok := ClassKind("app.gmx"); !ok {
		t.Fatal("gmx")
	}
	if _, ok := ClassKind("sprite.spx"); !ok {
		t.Fatal("spx")
	}
	if _, ok := ClassKind("main.go"); ok {
		t.Fatal("go")
	}
	info, isProj, ok := ClassInfo("app.gmx")
	if !ok || !isProj {
		t.Fatal("ClassInfo gmx", info, isProj)
	}
	RegisterProject(&modfile.Project{
		Ext:   ".coverx",
		Class: "App",
		Works: []*modfile.Class{
			{Ext: ".coverw", Class: "Work"},
		},
	})
	if _, ok := ClassKind("a.coverx"); !ok {
		t.Fatal("register project")
	}
	if err := RegisterPackagePatch(ixgo.NewContext(0), "example.com/p", "package p\n"); err != nil {
		t.Fatal(err)
	}
}

func TestBuildFileRecover(t *testing.T) {
	ctx := ixgo.NewContext(0)
	if _, err := BuildFile(ctx, "main.xgo", "this is not xgo $$$"); err == nil {
		t.Fatal("expected error")
	}
	if _, err := BuildFile(nil, "main.xgo", "echo 1"); err == nil {
		t.Fatal("BuildFile nil ctx")
	}
	if _, err := BuildDir(nil, "."); err == nil {
		t.Fatal("BuildDir nil ctx")
	}
	if _, err := BuildFSDir(nil, fsx.Local, "."); err == nil {
		t.Fatal("BuildFSDir nil ctx")
	}
}

func TestContextLookupClass(t *testing.T) {
	const filename = "main.scoped"
	const source = `onStart {
	println(words.Sprintf("%d", 42))
}
`
	config, err := modfile.Parse("gox.mod", []byte(`project main.scoped Game example.com/scoped
import words fmt
autolambda onStart(0)
`), nil)
	if err != nil {
		t.Fatal(err)
	}
	project := config.Projects[0]

	ctx := ixgo.NewContext(StaticLoad)
	if err := ctx.AddImportFile("example.com/scoped", "scoped.go", `package scoped

type Game struct{}

func (*Game) Main() {}

func OnStart(body func()) {
	body()
}
`); err != nil {
		t.Fatal(err)
	}
	newCompiler := func(project *Project) *Context {
		compiler := NewContext(ctx)
		compiler.LookupClass = func(ext string) (*Project, bool) {
			if ext == project.Ext {
				return project, true
			}
			return nil, false
		}
		return compiler
	}
	checkSource := func(t *testing.T, source []byte) {
		t.Helper()
		generated := string(source)
		if !strings.Contains(generated, ".OnStart(func()") || !strings.Contains(generated, `.Sprintf("%d", 42)`) {
			t.Fatalf("generated source is missing the auto-lambda or auto-import:\n%s", generated)
		}
	}

	dir := t.TempDir()
	name := filepath.Join(dir, filename)
	if err := os.WriteFile(name, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	sourceFS := memfs.SingleFile(".", filename, source)
	for _, tt := range []struct {
		name  string
		parse func(*Context) (*Package, error)
	}{
		{name: "ParseDir", parse: func(c *Context) (*Package, error) {
			return c.ParseDir(dir)
		}},
		{name: "ParseFSDir", parse: func(c *Context) (*Package, error) {
			return c.ParseFSDir(sourceFS, ".")
		}},
		{name: "ParseFile", parse: func(c *Context) (*Package, error) {
			return c.ParseFile(filename, source)
		}},
		{name: "ParseFiles", parse: func(c *Context) (*Package, error) {
			return c.ParseFiles([]string{name})
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			pkg, err := tt.parse(newCompiler(project))
			if err != nil {
				t.Fatal(err)
			}
			source, err := pkg.ToSource()
			if err != nil {
				t.Fatal(err)
			}
			checkSource(t, source)
		})
	}

	t.Run("IndependentBuilds", func(t *testing.T) {
		otherProject := *project
		otherProject.Import = []*Import{{Name: "text", Path: "fmt"}}
		first := newCompiler(project)
		second := newCompiler(&otherProject)
		for _, build := range []struct {
			compiler *Context
			source   string
		}{
			{compiler: first, source: source},
			{compiler: second, source: strings.ReplaceAll(source, "words.", "text.")},
			{compiler: first, source: source},
		} {
			fsys := memfs.SingleFile(".", filename, build.source)
			generated, err := build.compiler.BuildFSDir(fsys, ".")
			if err != nil {
				t.Fatalf("BuildFSDir for %q: %v", build.source, err)
			}
			checkSource(t, generated)
		}
	})

	t.Run("DoesNotRegisterProjectGlobally", func(t *testing.T) {
		if _, err := NewContext(ctx).ParseFile(filename, source); !errors.Is(err, parser.ErrUnknownFileKind) {
			t.Fatalf("ParseFile with default class lookup = %v, want %v", err, parser.ErrUnknownFileKind)
		}
	})

	t.Run("LookupDefinesAllClasses", func(t *testing.T) {
		if _, err := newCompiler(project).ParseFile("main.gsh", "echo 1"); !errors.Is(err, parser.ErrUnknownFileKind) {
			t.Fatalf("ParseFile with custom class lookup = %v, want %v", err, parser.ErrUnknownFileKind)
		}
	})

	t.Run("RecoversClassLookupPanic", func(t *testing.T) {
		compiler := newCompiler(project)
		compiler.LookupClass = func(string) (*Project, bool) { panic("lookup failed") }
		source, err := compiler.BuildFSDir(sourceFS, ".")
		if err == nil || !strings.Contains(err.Error(), "lookup failed") || source != nil {
			t.Fatalf("BuildFSDir with panicking class lookup = %q, %v", source, err)
		}
	})
}
