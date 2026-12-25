package bench_test

import (
	"testing"

	"github.com/goplus/ixgo/internal/bytecodeexec"
)

var perfBackends = [...]string{"stack", "bytecode"}

var perfSink float64

func TestPerfWorkloads(t *testing.T) {
	const n = 1024
	for _, backend := range perfBackends {
		t.Run(backend, func(t *testing.T) {
			numeric := perfFrame(t, compilePerfFrame(t, backend, perfNumericSrc))
			if got, want := numeric(n), 16871.0; got != want {
				t.Fatalf("Numeric(%d) = %v, want %v", n, got, want)
			}
			host := perfFrame(t, compilePerfFrame(t, backend, perfHostSrc))
			if got, want := host(n), 3840.0; got != want {
				t.Fatalf("Host(%d) = %v, want %v", n, got, want)
			}
			plainHost := perfFrame(t, compilePerfFrame(t, backend, perfPlainHostSrc))
			if got, want := plainHost(n), 3840.0; got != want {
				t.Fatalf("PlainHost(%d) = %v, want %v", n, got, want)
			}
			tick := perfFrame(t, compilePerfFrame(t, backend, perfTickSrc))
			x, y, vx, vy := 0.0, 0.0, 3.25, -2.0
			for step := 1; step <= n; step++ {
				x += vx
				y += vy
				if x > 240 || x < -240 {
					vx = -vx
				}
				if y > 160 || y < -160 {
					vy = -vy
				}
				if got, want := tick(1), x+y; got != want {
					t.Fatalf("Tick(%d) = %v, want %v", step, got, want)
				}
			}
		})
	}
}

func TestPerfLeavesAndCopies(t *testing.T) {
	const n = 1024
	for _, backend := range perfBackends {
		t.Run(backend, func(t *testing.T) {
			leaves := compilePerfFrame(t, backend, perfLeavesSrc)
			for _, tc := range []struct {
				name string
				want float64
			}{{"norm", 25 * n}, {"get", 3 * n}} {
				sym, _ := leaves.GetSymbol(tc.name)
				if got := sym.(func(int) float64)(n); got != tc.want {
					t.Fatalf("%s(%d) = %v, want %v", tc.name, n, got, tc.want)
				}
			}
			sym, _ := leaves.GetSymbol("series")
			if got, want := sym.(func(int) int)(n), 357389824; got != want {
				t.Fatalf("series(%d) = %v, want %v", n, got, want)
			}
			copies := compilePerfFrame(t, backend, perfCopiesSrc)
			sym, _ = copies.GetSymbol("sum")
			if got, want := sym.(func(int) int)(n), 523776; got != want {
				t.Fatalf("sum(%d) = %v, want %v", n, got, want)
			}
			sym, _ = copies.GetSymbol("mixed")
			if got := sym.(func(int, string, string) string)(n, "a", "b"); got != "b" {
				t.Fatalf("mixed(%d) = %q, want b", n, got)
			}
			for _, tc := range perfComposites {
				frame := perfFrame(t, compilePerfFrame(t, backend, tc.Source))
				for _, m := range []int{0, 1, n, n} {
					if got, want := frame(m), float64(m*m); got != want {
						t.Fatalf("%s(%d) = %v, want %v", tc.Name, m, got, want)
					}
				}
			}
		})
	}
}

func BenchmarkPerfNumeric(b *testing.B) {
	const want = 16871.0
	for _, backend := range perfBackends {
		b.Run(backend, func(b *testing.B) {
			frame := perfFrame(b, compilePerfFrame(b, backend, perfNumericSrc))
			if got := frame(1024); got != want {
				b.Fatalf("warmup = %v, want %v", got, want)
			}
			b.ReportAllocs()
			for b.Loop() {
				if got := frame(1024); got != want {
					b.Fatalf("Frame = %v, want %v", got, want)
				}
			}
		})
	}
}

func BenchmarkPerfHost(b *testing.B) {
	const want = 3840.0
	for _, backend := range perfBackends {
		b.Run(backend, func(b *testing.B) {
			frame := perfFrame(b, compilePerfFrame(b, backend, perfHostSrc))
			if got := frame(1024); got != want {
				b.Fatalf("warmup = %v, want %v", got, want)
			}
			b.ReportAllocs()
			for b.Loop() {
				if got := frame(1024); got != want {
					b.Fatalf("Frame = %v, want %v", got, want)
				}
			}
		})
	}
}

func BenchmarkPerfHostPlain(b *testing.B) {
	const want = 3840.0
	for _, backend := range perfBackends {
		b.Run(backend, func(b *testing.B) {
			frame := perfFrame(b, compilePerfFrame(b, backend, perfPlainHostSrc))
			if got := frame(1024); got != want {
				b.Fatalf("warmup = %v, want %v", got, want)
			}
			b.ReportAllocs()
			for b.Loop() {
				if got := frame(1024); got != want {
					b.Fatalf("Frame = %v, want %v", got, want)
				}
			}
		})
	}
}

func BenchmarkPerfTick(b *testing.B) {
	for _, backend := range perfBackends {
		b.Run(backend, func(b *testing.B) {
			frame := perfFrame(b, compilePerfFrame(b, backend, perfTickSrc))
			if got := frame(1); got != 1.25 {
				b.Fatalf("warmup = %v, want 1.25", got)
			}
			b.ReportAllocs()
			for b.Loop() {
				perfSink = frame(1)
			}
		})
	}
}

func BenchmarkPerfLeaves(b *testing.B) {
	const n = 1024
	for _, backend := range perfBackends {
		b.Run(backend, func(b *testing.B) {
			i := compilePerfFrame(b, backend, perfLeavesSrc)
			for _, tc := range []struct {
				name string
				want float64
			}{{"norm", 25 * n}, {"get", 3 * n}} {
				b.Run(tc.name, func(b *testing.B) {
					sym, _ := i.GetSymbol(tc.name)
					frame := sym.(func(int) float64)
					if got := frame(n); got != tc.want {
						b.Fatalf("warmup = %v, want %v", got, tc.want)
					}
					b.ReportAllocs()
					for b.Loop() {
						if got := frame(n); got != tc.want {
							b.Fatalf("got %v, want %v", got, tc.want)
						}
					}
				})
			}
			b.Run("series", func(b *testing.B) {
				sym, _ := i.GetSymbol("series")
				frame := sym.(func(int) int)
				if got := frame(n); got != 357389824 {
					b.Fatalf("warmup = %v", got)
				}
				b.ReportAllocs()
				for b.Loop() {
					if got := frame(n); got != 357389824 {
						b.Fatalf("got %v", got)
					}
				}
			})
		})
	}
}

func BenchmarkPerfCopies(b *testing.B) {
	const n = 1024
	for _, backend := range perfBackends {
		b.Run(backend, func(b *testing.B) {
			i := compilePerfFrame(b, backend, perfCopiesSrc)
			b.Run("word", func(b *testing.B) {
				sym, _ := i.GetSymbol("sum")
				frame := sym.(func(int) int)
				if got := frame(n); got != 523776 {
					b.Fatalf("warmup = %v", got)
				}
				b.ReportAllocs()
				for b.Loop() {
					if got := frame(n); got != 523776 {
						b.Fatalf("got %v", got)
					}
				}
			})
			b.Run("mixed", func(b *testing.B) {
				sym, _ := i.GetSymbol("mixed")
				frame := sym.(func(int, string, string) string)
				if got := frame(n, "a", "b"); got != "b" {
					b.Fatalf("warmup = %q", got)
				}
				b.ReportAllocs()
				for b.Loop() {
					if got := frame(n, "a", "b"); got != "b" {
						b.Fatalf("got %q", got)
					}
				}
			})
		})
	}
}

func BenchmarkPerfComposite(b *testing.B) {
	const n = 1024
	for _, backend := range perfBackends {
		b.Run(backend, func(b *testing.B) {
			for _, tc := range perfComposites {
				b.Run(tc.Name, func(b *testing.B) {
					frame := perfFrame(b, compilePerfFrame(b, backend, tc.Source))
					if got, want := frame(n), float64(n*n); got != want {
						b.Fatalf("warmup = %v, want %v", got, want)
					}
					b.ReportAllocs()
					for b.Loop() {
						if got, want := frame(n), float64(n*n); got != want {
							b.Fatalf("got %v, want %v", got, want)
						}
					}
				})
			}
		})
	}
}

func TestPerfCompositesUseNumeric(t *testing.T) {
	for _, tc := range perfComposites {
		i := compilePerfFrame(t, "bytecode", tc.Source)
		sym, _ := i.GetSymbol("Frame")
		fn, _, _ := i.LookupFunctionValue(sym)
		if _, ok := fn.Dispatch.(*bytecodeexec.NumericCode); !ok {
			t.Errorf("%s dispatch = %T, want *bytecodeexec.NumericCode", tc.Name, fn.Dispatch)
		}
	}
}

func TestPerfPlainHostFastPath(t *testing.T) {
	i := compilePerfFrame(t, "bytecode", perfPlainHostSrc)
	sym, _ := i.GetSymbol("Frame")
	fn, _, _ := i.LookupFunctionValue(sym)
	plan, ok := fn.Dispatch.(*bytecodeexec.NumericCode)
	if !ok {
		t.Fatalf("Frame dispatch = %T, want *bytecodeexec.NumericCode", fn.Dispatch)
	}
	if len(plan.Hosts) == 0 {
		t.Fatal("Frame has no numeric host site")
	}
	for j := range plan.Hosts {
		if plan.Hosts[j].Fast == nil {
			t.Fatalf("host %d has no fast thunk", j)
		}
	}
	fused := false
	for _, d := range plan.Code {
		if d.Op == bytecodeexec.NumberHostAddFloat64 {
			fused = true
		}
	}
	if !fused {
		t.Fatal("Frame did not fuse the fast host result into the accumulator")
	}
}

func TestPerfHostFastPath(t *testing.T) {
	i := compilePerfFrame(t, "bytecode", perfHostSrc)
	sym, _ := i.GetSymbol("Frame")
	fn, _, _ := i.LookupFunctionValue(sym)
	plan, ok := fn.Dispatch.(*bytecodeexec.NumericCode)
	if !ok {
		t.Fatalf("Frame dispatch = %T, want *bytecodeexec.NumericCode", fn.Dispatch)
	}
	if len(plan.Hosts) == 0 {
		t.Fatal("Frame has no numeric host site")
	}
	for j := range plan.Hosts {
		if plan.Hosts[j].FastDirect == nil {
			t.Fatalf("host %d has no direct fast thunk", j)
		}
	}
	fused := false
	for _, d := range plan.Code {
		if d.Op == bytecodeexec.NumberHostAddFloat64 {
			fused = true
		}
	}
	if !fused {
		t.Fatal("Frame did not fuse the direct host result into the accumulator")
	}
}
