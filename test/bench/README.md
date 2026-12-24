# Benchmarks

This directory contains the shared stack/bytecode benchmarks.

- `perf_test.go`: Numeric, Host, HostPlain, Tick, Leaves, Copies, and Composite workloads.
- `compare_test.go`: load, compile, startup, and run comparison cases.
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
