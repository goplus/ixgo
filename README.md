# iXGo The Go/XGo Interpreter

[![Build Status](https://github.com/goplus/ixgo/workflows/Go/badge.svg)](https://github.com/goplus/ixgo/actions/workflows/go.yml)
[![Coverage Status](https://codecov.io/gh/goplus/ixgo/branch/main/graph/badge.svg)](https://codecov.io/gh/goplus/ixgo)
[![Go Reference](https://pkg.go.dev/badge/github.com/goplus/ixgo.svg)](https://pkg.go.dev/github.com/goplus/ixgo)

A fast Go interpreter that supports all Go language features, including generics and generic methods.

### Go Version

- Go 1.26 ~ 1.27

### Compilers

- Go (gc)
- [LLGo](https://github.com/xgo-dev/llgo)

### Platforms

- macOS
- Linux
- Windows
- WebAssembly

### Go ABI

- ABI0 stack-based ABI
- ABIInternal [register-based Go calling convention proposal](https://golang.org/design/40724-register-calling)

    - amd64 arm64 ppc64/ppc64le riscv64 loong64


### Generics

- Supports type parameters (generics)
- Supports generic type aliases
- Supports generic methods (Go 1.27)

### Interpreter backends

| Backend | Use it for | CLI example |
| --- | --- | --- |
| Stack | Run Go or XGo source with the default CLI interpreter. | `ixgo run main.go` |
| Bytecode | Run source with the bytecode interpreter, or use its Go API to export and load bytecode artifacts. | `ixgo run -backend=bytecode main.go` |

**Embedding one backend.** Register it with a blank import in the Go program
that uses `ixgo`. Choose one of these imports:

```go
import _ "github.com/goplus/ixgo/backend/stack"
```

```go
import _ "github.com/goplus/ixgo/backend/bytecode"
```

With one registered backend, `ixgo.RunFile` and `ixgo.NewContext` select it
automatically. The Go and XGo `RunFile` examples below use Stack; change the
backend import to use Bytecode.

**Embedding both backends.** Select one on the context before running code:

```go
package main

import (
    "github.com/goplus/ixgo"
    _ "github.com/goplus/ixgo/backend/bytecode"
    _ "github.com/goplus/ixgo/backend/stack"
)

func main() {
    ctx := ixgo.NewContext(0)
    ctx.Backend = "bytecode" // or "stack"
    _, err := ctx.RunFile("main.go", `package main; func main() { println(42) }`, nil)
    if err != nil {
        panic(err)
    }
}
```

Both backends support incremental REPL sessions. Select the backend before
the first executable revision; the session keeps that backend.

### install ixgo command line

```shell
go install github.com/goplus/ixgo/cmd/ixgo@latest
```

### install ixgo export command line
```shell
go install github.com/goplus/ixgo/cmd/qexp@latest
```

### ixgo command

```
ixgo             # ixgo repl mode
ixgo run         # run a Go/XGo package
ixgo build       # compile a Go/XGo package
ixgo info        # inspect a .ixbc file
ixgo test        # test a package
ixgo version     # print version
ixgo export      # export Go package to ixgo builtin package
```

The default interpreter is Stack. Use `-backend=bytecode` to select Bytecode
for `run`, `build`, `test`, or `repl`. The flag can also precede the command:

```shell
ixgo run -backend=bytecode main.go arg1
ixgo -backend=bytecode repl
```

### Inspect and run bytecode files with ixbc

```shell
go install github.com/goplus/ixgo/cmd/ixbc@latest
ixgo build -o program.ixbc ./main.go
ixbc program.ixbc
ixgo info program.ixbc
ixbc run program.ixbc arg1 arg2
ixbc run -ssa-trace program.ixbc arg1 arg2
ixgo run program.ixbc arg1 arg2
```

`ixgo build -o` exports standard bytecode. Add `-compact` for the compressed
format. `ixgo run` selects the Bytecode runtime for `.ixbc` input. `ixgo build`
enables runtime.GC support by default, matching `ixgo run` and `ixgo test`; pass
`-exp-gc=false` to omit GC metadata and reduce artifact size.
`ixgo build -ssa-trace -o program.ixbc` embeds trace metadata in the artifact,
and `ixgo run -ssa-trace program.ixbc` (or `ixbc run -ssa-trace program.ixbc`)
traces artifact execution. Trace output is written through the standard `log`
package (stderr by default); set `TraceOutput` on `runner.Config` (or
`ixgo.InterpConfig`) to send trace output to another writer. `ixbc program.ixbc`
and `ixgo info program.ixbc` report whether embedded SSA trace metadata is
present, along with the recover and GC control status. CLI-built artifacts keep
recover support enabled; `GC` reflects `-exp-gc`. Trace metadata is an optional
v1 extension field, so older v1 readers reject traced artifacts as an unknown
field.

The commands above auto-detect standard and compact artifacts when reading files.
`ixbc program.ixbc` and `ixgo info program.ixbc` validate the file and list
packages, types, function signatures, globals, and external symbols. `Imports`
appears after `Packages` and shows conventional ixgo binding paths for host
function and global references. The `Packages` list marks bytecode packages
with `<bytecode>`. Custom host
bindings and host type requirements are handled during linking. Both `run`
commands resolve the required host bindings and execute `init` and `main` with
the supplied arguments. Running requires a compatible Go runtime. It is not a
sandbox.

Go applications can import `github.com/goplus/ixgo/backend/bytecode/file` and use
`Read` to decode either format, or `Write` and `WriteCompact` to write a decoded
program. `github.com/goplus/ixgo/backend/bytecode/runner` provides `Link` to
configure and obtain an interpreter backed by registered host packages, and
`Run` to execute a command with arguments. The file API, runner, and `ixbc`
all build without SSA. The standalone `ixbc` registers standard library, XGo,
and interpreter-specific bindings. Applications embedding `runner` can choose
which bindings to register. `runner.Run` and its config variants derive
`DisableRecover` from the artifact structural mode; use `Link` or
`LinkWithTypes` when a caller-supplied mode must be validated strictly.

For example, given a decoded `program` and a writer `output` (the `DisableRecover` value must match the artifact mode):

```go
vm, err := runner.Link(program, runner.Config{Output: output, DisableRecover: program.Mode&file.ModeDisableRecover != 0})
if err != nil {
    return err
}
if err := vm.RunInit(); err != nil {
    return err
}
_, err = vm.RunFunc("Example")
return err
```

### ixgo run mode
```
Usage: ixgo run [build flags] [package or .ixbc file] [arguments...]
  -backend value
    	interpreter backend: stack, bytecode (default stack)
  -exp-gc
    	experimental support runtime.GC (default true)
  -mod value
    	module download mode to use: readonly, vendor, or mod.
  -ssa
    	print SSA instruction code
  -ssa-trace
    	record SSA trace metadata when building, trace interpreter code when running
  -tags value
    	a comma-separated list of build tags to consider satisfied during the build
  -v	print the names of packages as they are compiled.
  -x	print the commands.
```

### ixgo repl mode

```shell
ixgo                       # run repl mode, support Go/XGo
ixgo repl                  # run repl mode, support Go/XGo
ixgo repl -go              # run repl mode, disable XGo syntax
```

The REPL enables runtime.GC support by default; use `-exp-gc=false` to disable it.

### ixgo test unsupported features

- test -fuzz
- test -cover

### ifacefuncval (optional)

Alternative to reflectx icall stubs: methods share `makeFuncStub`.
reflectx stores an untagged `*makeFuncImpl` in `addReflectOff` and
sets `tflagIfaceFuncval` (`1<<6`). A patched runtime tags `itab.Fun`
(`makeFuncImpl*|1`) so interface calls unwrap.

Needs a **patched Go 1.26.x or 1.27.x** and `-tags goplus.ifacefuncval`.
Supported `GOARCH`: wasm, arm64, amd64, 386.

```
go install github.com/goplus/reflectx/cmd/iface_patch@latest
```
```shell
iface_patch /path/to/go   # 1.26.x or 1.27.x
cd /path/to/go/src && ./make.bash
export GOROOT=/path/to/go
export PATH="$GOROOT/bin:$PATH"
go test -tags goplus.ifacefuncval .
# wasip1: GOOS=wasip1 GOARCH=wasm go test -exec wasmtime -tags goplus.ifacefuncval .
```

Without the tag, a patched compiler matches official gc. An unpatched
compiler still accepts the tag; interface method calls then trap.

You can `export GOFLAGS='-tags=goplus.ifacefuncval'`, or prefix a command:
`GOFLAGS='-tags=goplus.ifacefuncval' go build` (also `go run` / `go test`).

See [goplus/reflectx cmd/iface_patch](https://github.com/goplus/reflectx/tree/main/cmd/iface_patch).

### packages (optional)

Optional optimization packages can be enabled with blank imports:

| Package | Purpose |
| --- | --- |
| [directcall](directcall/README.md) | Speeds up calls to supported standard-library functions with direct-call adapters. Import `ixgo/pkg` or individual export packages separately as needed. |
| [memo](memo/README.md) | Caches results and supported state transformations for eligible recursive functions and receiver methods. Use `ixgo.DisableMemo` to disable installation for a Context. |

On the default gc build, importing the root `ixgo` package registers common
DirectFunc callback signatures automatically. LLGo builds disable these
built-in makers, and standalone backend embedders must import
`backend/runtime/directfunc` themselves. See
[directfunc](directfunc/README.md) for registering custom signatures.

```go
import (
	_ "github.com/goplus/ixgo/backend/stack" // or backend/bytecode
	_ "github.com/goplus/ixgo/directcall"
	_ "github.com/goplus/ixgo/memo"
)
```

These packages work with the standard Go toolchain. See each package's documentation
for supported paths and limitations.

### ixgo demo

#### The XGo Playground (WebAssembly)

- <https://play.xgo.dev/>
- <https://github.com/goplusjs/play>

#### The XGo REPL Playground (WebAssembly)

- <https://repl.xgo.dev/>
- <https://github.com/goplusjs/repl>


#### run simple Go source demo

```go
package main

import (
	"github.com/goplus/ixgo"
	_ "github.com/goplus/ixgo/backend/stack"
	_ "github.com/goplus/ixgo/pkg/fmt"
)

var source = `
package main

import "fmt"

func main() {
	fmt.Println("Hello, World")
}
`

func main() {
	_, err := ixgo.RunFile("main.go", source, nil, 0)
	if err != nil {
		panic(err)
	}
}
```

#### run simple XGo source demo

```go
package main

import (
	"github.com/goplus/ixgo"
	_ "github.com/goplus/ixgo/backend/stack"
	_ "github.com/goplus/ixgo/xgobuild"
)

var source = `
languages := [
	"C",
	"Go",
	"Python",
	"JavaScript",
]

echo "XGo :=", languages.join(" * "), "+ Scratch"
`

func main() {
	_, err := ixgo.RunFile("main.xgo", source, nil, 0)
	if err != nil {
		panic(err)
	}
}
```

#### build linkname mode

```shell
go install -tags linknamefix -ldflags="-checklinkname=0" github.com/goplus/ixgo/cmd/ixgo@latest
```

use runtime linkname for faster performance `iter.Pull/iter.Pull2`

#### ixgo more demo

<https://github.com/visualfc/ixgo_demo>
