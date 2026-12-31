// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package testing

import (
	q "testing"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("testing", map[string]reg.DirectCallAdapter{
		"(*B).Elapsed":                         method_ptr_B_Elapsed,
		"(*B).Loop":                            method_ptr_B_Loop,
		"(*B).ReportAllocs":                    method_ptr_B_ReportAllocs,
		"(*B).ReportMetric":                    method_ptr_B_ReportMetric,
		"(*B).ResetTimer":                      method_ptr_B_ResetTimer,
		"(*B).Run":                             method_ptr_B_Run,
		"(*B).RunParallel":                     method_ptr_B_RunParallel,
		"(*B).SetBytes":                        method_ptr_B_SetBytes,
		"(*B).SetParallelism":                  method_ptr_B_SetParallelism,
		"(*B).StartTimer":                      method_ptr_B_StartTimer,
		"(*B).StopTimer":                       method_ptr_B_StopTimer,
		"(*BenchmarkResult).AllocedBytesPerOp": method_ptr_BenchmarkResult_AllocedBytesPerOp,
		"(*BenchmarkResult).AllocsPerOp":       method_ptr_BenchmarkResult_AllocsPerOp,
		"(*BenchmarkResult).MemString":         method_ptr_BenchmarkResult_MemString,
		"(*BenchmarkResult).NsPerOp":           method_ptr_BenchmarkResult_NsPerOp,
		"(*BenchmarkResult).String":            method_ptr_BenchmarkResult_String,
		"(*F).Add":                             method_ptr_F_Add,
		"(*F).Fail":                            method_ptr_F_Fail,
		"(*F).Fuzz":                            method_ptr_F_Fuzz,
		"(*F).Helper":                          method_ptr_F_Helper,
		"(*F).Skipped":                         method_ptr_F_Skipped,
		"(*M).Run":                             method_ptr_M_Run,
		"(*PB).Next":                           method_ptr_PB_Next,
		"(*T).Chdir":                           method_ptr_T_Chdir,
		"(*T).Parallel":                        method_ptr_T_Parallel,
		"(*T).Run":                             method_ptr_T_Run,
		"(*T).Setenv":                          method_ptr_T_Setenv,
		"(BenchmarkResult).AllocedBytesPerOp":  method_BenchmarkResult_AllocedBytesPerOp,
		"(BenchmarkResult).AllocsPerOp":        method_BenchmarkResult_AllocsPerOp,
		"(BenchmarkResult).MemString":          method_BenchmarkResult_MemString,
		"(BenchmarkResult).NsPerOp":            method_BenchmarkResult_NsPerOp,
		"(BenchmarkResult).String":             method_BenchmarkResult_String,
		"AllocsPerRun":                         func_AllocsPerRun,
		"Benchmark":                            func_Benchmark,
		"CoverMode":                            func_CoverMode,
		"Coverage":                             func_Coverage,
		"Init":                                 func_Init,
		"Main":                                 func_Main,
		"RegisterCover":                        func_RegisterCover,
		"RunBenchmarks":                        func_RunBenchmarks,
		"RunExamples":                          func_RunExamples,
		"RunTests":                             func_RunTests,
		"Short":                                func_Short,
		"Testing":                              func_Testing,
		"Verbose":                              func_Verbose,
	})
}

func func_AllocsPerRun(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AllocsPerRun(reg.DirectCallArg[int](ctx, 0), reg.DirectCallArg[func()](ctx, 1)))
}

func method_ptr_B_Elapsed(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.B).Elapsed(reg.DirectCallArg[*q.B](ctx, 0)))
}

func method_ptr_B_Loop(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.B).Loop(reg.DirectCallArg[*q.B](ctx, 0)))
}

func method_ptr_B_ReportAllocs(ctx reg.DirectCallContext) {
	(*q.B).ReportAllocs(reg.DirectCallArg[*q.B](ctx, 0))
}

func method_ptr_B_ReportMetric(ctx reg.DirectCallContext) {
	(*q.B).ReportMetric(reg.DirectCallArg[*q.B](ctx, 0), reg.DirectCallArg[float64](ctx, 1), reg.DirectCallArg[string](ctx, 2))
}

func method_ptr_B_ResetTimer(ctx reg.DirectCallContext) {
	(*q.B).ResetTimer(reg.DirectCallArg[*q.B](ctx, 0))
}

func method_ptr_B_Run(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.B).Run(reg.DirectCallArg[*q.B](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[func(b *q.B)](ctx, 2)))
}

func method_ptr_B_RunParallel(ctx reg.DirectCallContext) {
	(*q.B).RunParallel(reg.DirectCallArg[*q.B](ctx, 0), reg.DirectCallArg[func(*q.PB)](ctx, 1))
}

func method_ptr_B_SetBytes(ctx reg.DirectCallContext) {
	(*q.B).SetBytes(reg.DirectCallArg[*q.B](ctx, 0), reg.DirectCallArg[int64](ctx, 1))
}

func method_ptr_B_SetParallelism(ctx reg.DirectCallContext) {
	(*q.B).SetParallelism(reg.DirectCallArg[*q.B](ctx, 0), reg.DirectCallArg[int](ctx, 1))
}

func method_ptr_B_StartTimer(ctx reg.DirectCallContext) {
	(*q.B).StartTimer(reg.DirectCallArg[*q.B](ctx, 0))
}

func method_ptr_B_StopTimer(ctx reg.DirectCallContext) {
	(*q.B).StopTimer(reg.DirectCallArg[*q.B](ctx, 0))
}

func func_Benchmark(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Benchmark(reg.DirectCallArg[func(b *q.B)](ctx, 0)))
}

func method_BenchmarkResult_AllocedBytesPerOp(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BenchmarkResult.AllocedBytesPerOp(reg.DirectCallArg[q.BenchmarkResult](ctx, 0)))
}

func method_ptr_BenchmarkResult_AllocedBytesPerOp(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BenchmarkResult).AllocedBytesPerOp(reg.DirectCallArg[*q.BenchmarkResult](ctx, 0)))
}

func method_BenchmarkResult_AllocsPerOp(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BenchmarkResult.AllocsPerOp(reg.DirectCallArg[q.BenchmarkResult](ctx, 0)))
}

func method_ptr_BenchmarkResult_AllocsPerOp(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BenchmarkResult).AllocsPerOp(reg.DirectCallArg[*q.BenchmarkResult](ctx, 0)))
}

func method_BenchmarkResult_MemString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BenchmarkResult.MemString(reg.DirectCallArg[q.BenchmarkResult](ctx, 0)))
}

func method_ptr_BenchmarkResult_MemString(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BenchmarkResult).MemString(reg.DirectCallArg[*q.BenchmarkResult](ctx, 0)))
}

func method_BenchmarkResult_NsPerOp(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BenchmarkResult.NsPerOp(reg.DirectCallArg[q.BenchmarkResult](ctx, 0)))
}

func method_ptr_BenchmarkResult_NsPerOp(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BenchmarkResult).NsPerOp(reg.DirectCallArg[*q.BenchmarkResult](ctx, 0)))
}

func method_BenchmarkResult_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BenchmarkResult.String(reg.DirectCallArg[q.BenchmarkResult](ctx, 0)))
}

func method_ptr_BenchmarkResult_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BenchmarkResult).String(reg.DirectCallArg[*q.BenchmarkResult](ctx, 0)))
}

func func_CoverMode(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CoverMode())
}

func func_Coverage(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Coverage())
}

func method_ptr_F_Add(ctx reg.DirectCallContext) {
	(*q.F).Add(reg.DirectCallArg[*q.F](ctx, 0), reg.DirectCallArg[[]any](ctx, 1)...)
}

func method_ptr_F_Fail(ctx reg.DirectCallContext) {
	(*q.F).Fail(reg.DirectCallArg[*q.F](ctx, 0))
}

func method_ptr_F_Fuzz(ctx reg.DirectCallContext) {
	(*q.F).Fuzz(reg.DirectCallArg[*q.F](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1))
}

func method_ptr_F_Helper(ctx reg.DirectCallContext) {
	(*q.F).Helper(reg.DirectCallArg[*q.F](ctx, 0))
}

func method_ptr_F_Skipped(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.F).Skipped(reg.DirectCallArg[*q.F](ctx, 0)))
}

func func_Init(ctx reg.DirectCallContext) {
	q.Init()
}

func method_ptr_M_Run(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.M).Run(reg.DirectCallArg[*q.M](ctx, 0)))
}

func func_Main(ctx reg.DirectCallContext) {
	q.Main(reg.DirectCallArg[func(pat string, str string) (bool, error)](ctx, 0), reg.DirectCallArg[[]q.InternalTest](ctx, 1), reg.DirectCallArg[[]q.InternalBenchmark](ctx, 2), reg.DirectCallArg[[]q.InternalExample](ctx, 3))
}

func method_ptr_PB_Next(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PB).Next(reg.DirectCallArg[*q.PB](ctx, 0)))
}

func func_RegisterCover(ctx reg.DirectCallContext) {
	q.RegisterCover(reg.DirectCallArg[q.Cover](ctx, 0))
}

func func_RunBenchmarks(ctx reg.DirectCallContext) {
	q.RunBenchmarks(reg.DirectCallArg[func(pat string, str string) (bool, error)](ctx, 0), reg.DirectCallArg[[]q.InternalBenchmark](ctx, 1))
}

func func_RunExamples(ctx reg.DirectCallContext) {
	ctx.SetResult(q.RunExamples(reg.DirectCallArg[func(pat string, str string) (bool, error)](ctx, 0), reg.DirectCallArg[[]q.InternalExample](ctx, 1)))
}

func func_RunTests(ctx reg.DirectCallContext) {
	ctx.SetResult(q.RunTests(reg.DirectCallArg[func(pat string, str string) (bool, error)](ctx, 0), reg.DirectCallArg[[]q.InternalTest](ctx, 1)))
}

func func_Short(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Short())
}

func method_ptr_T_Chdir(ctx reg.DirectCallContext) {
	(*q.T).Chdir(reg.DirectCallArg[*q.T](ctx, 0), reg.DirectCallArg[string](ctx, 1))
}

func method_ptr_T_Parallel(ctx reg.DirectCallContext) {
	(*q.T).Parallel(reg.DirectCallArg[*q.T](ctx, 0))
}

func method_ptr_T_Run(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.T).Run(reg.DirectCallArg[*q.T](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[func(t *q.T)](ctx, 2)))
}

func method_ptr_T_Setenv(ctx reg.DirectCallContext) {
	(*q.T).Setenv(reg.DirectCallArg[*q.T](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2))
}

func func_Testing(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Testing())
}

func func_Verbose(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Verbose())
}
