# Persistent bytecode

Persistent bytecode is available in builds using `-tags instruction`. The disk
layer contains instructions, stable function/type/global references, constants,
frame layouts, garbage-collection data, memo installation plans and source
positions. Loading resolves references and creates fresh runtime types, function
pointers, executors, frame pools, dispatch and numeric plans. Execution uses the
same direct runtime references as source-compiled bytecode.

## Command line

```sh
go build -tags instruction -o /tmp/ixgo-bytecode ./cmd/ixgo
/tmp/ixgo-bytecode bytecode build -o program.ixbc main.go
/tmp/ixgo-bytecode bytecode run program.ixbc argument
```

`bytecode build` accepts a single source file or a package directory. It does not
run package initialization. Existing output files are preserved and cause an
error. `bytecode run` needs only the compiled file and compatible host bindings;
it runs package initialization and then `main`, and forwards arguments and exit
codes. Source files may be removed between building and running.

## Go API

Compile the following embedding application with `-tags instruction`. Register
the host packages required by your interpreted program in both the compiler and
the runner, as with ordinary ixgo execution.

```go
ctx := ixgo.NewContext(ixgo.EnableBytecodeDispatch)
i, err := ctx.LoadInterp("main.go", nil)
if err != nil { return err }
program, err := i.ExportBytecode()
if err != nil { return err }
_, err = program.WriteTo(output)
if err != nil { return err }

runner := ixgo.NewContext(ixgo.EnableBytecodeDispatch)
j, err := runner.LoadBytecode(input)
if err != nil { return err }
if err = j.RunInit(); err != nil { return err }
_, err = j.RunFunc("Run", 42)
return err
```

`ReadBytecode(io.Reader)` reads an artifact, `Bytecode.MarshalBinary()` returns its
encoded bytes, and `Bytecode.Load(ctx)` creates a new interpreter. Loading itself
runs no program initialization. Call `RunInit` once before program entry points.
A `Bytecode` can be loaded into independent interpreters; use
`SupportMultipleInterp` when those interpreters must coexist.

## Semantics and compatibility

- This is a compiled-program format. Globals receive fresh storage and execute
  their initialization code on `RunInit`. Mutable interpreter state, channels,
  live pointers, frame caches and invocation-local memo caches are excluded.
- Format version 2 uses a compact binary description codec. Version 1 JSON
  artifacts must be rebuilt. Files require the same format version, exact Go runtime version,
  compiler, operating system and architecture. Runtime layout options such as
  `DisableRecover`, `EnableCachedReg` and `ExperimentalSupportGC` must agree.
- Host functions, direct-call adapters, methods and variables are linked against
  the runner's registrations. Missing or incompatible bindings return an error.
- Loaded programs use lightweight SSA API shells with empty function bodies.
  `MainPkg`, `GetFunc`, `GetType`, `GetConst` and `GetVarAddr` remain available.
  Compiler-body inspection through `InstrForPC` is unavailable.
- Recursive functions/types, closures, interfaces, concrete generic instances,
  defer/recover, goroutines, source positions, experimental GC and the existing
  scalar/accumulator/receiver memo plans are preserved.
- Tracing, REPL evaluation, execution tracking, entry/leave hooks and
  runtime-only method filtering currently require source compilation. These
  configurations return explicit errors. DebugRef descriptions can be saved;
  debug objects are restored as descriptions, and expression text is reparsed.
- Export before releasing compiler metadata. Persistent files can be retained
  and loaded repeatedly without retaining the source interpreter.
- The envelope includes a bounded payload and SHA-256 checksum. The loader
  validates its structure and references. Only load trusted bytecode: loaded
  code executes with the host application's privileges. The checksum detects
  corruption and supplies no authentication or sandboxing.

## Verification

Tests include actual child-process loading, source removal in CLI tests,
independent interpreter instances, host calls and globals, generic/local type
identity, GC, source positions, memo plans and malformed artifacts.

Use `BenchmarkBytecodePersistenceExecution` to compare steady-state execution
from source and files. Compilation and linking remain outside the timed region.
`BenchmarkBytecodeLoading` compares the default stack source loader, the
bytecode source compiler, binary decoding plus linking, and linking an already
decoded artifact. It includes fresh context creation and excludes initialization,
execution and filesystem I/O. `BenchmarkBytecodeStartup` includes initialization
and a short execution to compare the complete in-process startup path against
the default stack mode. Memory-resident inputs isolate loader costs; cold process
startup and filesystem cache behavior require separate measurements.

Run performance measurements without concurrent tests or builds, for example:

```sh
GOMAXPROCS=1 go test -tags instruction -run '^$' \
  -bench '^BenchmarkBytecodePersistenceExecution$' -benchmem -count=10
```
