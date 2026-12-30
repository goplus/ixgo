# Direct funcs

On gc and LLGo, importing the root `github.com/goplus/ixgo` package
registers common callback signatures automatically through
`github.com/goplus/ixgo/backend/runtime/directfunc`, so callers using `ixgo`
need no extra import. Standalone backend embedders such as
`backend/bytecode/runner` must import `backend/runtime/directfunc` themselves
(`cmd/ixbc` does this). On LLGo, architectures supported by `funcval` can recover interpreter state
from built-in method values and ixgo's own `reflect.MakeFunc` wrappers.
Custom LLGo makers use an interpreter-local function identity map; on other
LLGo architectures the map also handles built-ins and reflection wrappers.
Use this package when registering a custom signature or
result type by embedding `directfunc.Val` and binding a method. Custom
registrations override built-ins regardless of package initialization order.

Customize a signature with `Register`:

```go
package myint

import "github.com/goplus/ixgo/directfunc"

type fn struct{ directfunc.Val }

func (c fn) Int(n int) int {
	return c.Call(n).(int)
}

func init() {
	directfunc.Register(func(c directfunc.Val) func(int) int {
		return fn{c}.Int
	})
}
```

Register a custom zero-argument result type with `RegisterResult`:

```go
directfunc.RegisterResult[MyResult]()
```

For zero-argument receivers, `directfunc.Result[T]` provides `Get() T`:

```go
type resultFn struct{ directfunc.Result[string] }
```

```go
src := `package main
func main() {
	add := func(x int) int { return x + 1 }
	println(add(41))
}
`
ixgo.RunFile("main.go", src, nil, 0)
```

Built-in signatures (gc and LLGo):

- `func()`
- `func() bool`
- `func() int` / `int8` / `int16` / `int32` / `int64`
- `func() uint` / `uint8` / `uint16` / `uint32` / `uint64` / `uintptr`
- `func() float32` / `float64`
- `func() string`
- `func() error`
- `func(int) int` / `float64` / `bool` / `string`
- `func(int64) int64`
- `func(float64) float64` / `int` / `bool`
- `func(string) string`
- `func(int, int) int` / `float64` / `bool`
- `func(float64, float64) float64` / `bool`
- `func(string, string) string`
- `func(int, int, int) int`
- `func(float64, float64, float64) float64`
- `func(int, string, string) string`
- void variants: `func(int)`, `func(float64)`, `func(string)`, `func(int, int)`, `func(float64, float64)`

Named types (for example `type Action func()`) stay on `reflect.MakeFunc`
unless the host registers them.

A later registration for the same signature replaces an earlier one. Existing
function values retain their entry identity after replacement or removal; the
registration need not remain active. Passing a nil function to
`directfunc.Register`, or a nil maker to `directfunc.RegisterType`, removes the
registration. Portable custom makers must return a method value whose receiver
embeds `directfunc.Val` as its first field. LLGo accepts other closures and uses
the interpreter identity map for them.
