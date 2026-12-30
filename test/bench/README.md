# Benchmarks

This directory contains the shared stack/bytecode benchmarks.

- `perf_test.go`: Numeric, Host, HostPlain, Tick, Leaves, Copies, and Composite workloads.
- `compare_test.go`: load, compile, startup, and run comparison cases.
- `logging_test.go`: one interpreted call per operation, covering source-enabled log/text and slog/JSON output, discarded log output, and filtered slog calls. Run with `go test -run ^$ -bench ^BenchmarkLogging -benchmem -count=5 ./test/bench`.
- `calls_test.go`: frame call, execution description, and stack compile benchmarks.
- `workloads_test.go`: shared sources and compile helpers.

Run all benchmarks:

```bash
go test -bench . -benchmem -benchtime=1s -count=5 ./test/bench
```

Run only one backend:

```bash
go test -bench 'BenchmarkPerf.*/bytecode' ./test/bench
go test -bench 'BenchmarkBackendComparison/.*/stack/run' ./test/bench
```

Load is backend-independent; `BenchmarkBackendComparison/.*/load` measures the
shared SSA load step once per case, while
`BenchmarkBackendComparison/<case>/<stack|bytecode>/{compile,startup,run}`
compares the stack and bytecode backends. Select those with:

```bash
go test -bench 'BenchmarkBackendComparison/.*/(stack|bytecode)/(compile|startup|run)' ./test/bench
```

## Performance workload mode

The `BenchmarkPerf*` workloads compile with
`ixgo.EnableCachedReg | ixgo.SupportMultipleInterp`. `EnableCachedReg` is an
opt-in mode that enables the stack backend's `CacheFieldAddr` path, while the
CLI and embedding examples use `ixgo.NewContext(0)`. `SupportMultipleInterp`
keeps multiple benchmark interpreters alive safely. Compare stack and bytecode
numbers within this mode, and measure `NewContext(0)` separately before treating
them as default-mode results.

`BenchmarkPerfTick` invokes the interpreted `Frame` once per iteration from Go,
so it primarily measures the host-to-interpreter call path rather than loop
throughput.
