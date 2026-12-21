//go:build !ixgo_legacy_stack

package stack_test

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	_ "github.com/goplus/ixgo/pkg/os"
	_ "github.com/goplus/ixgo/pkg/runtime"
)

func TestContextFuncHook(t *testing.T) {
	tests := []struct {
		name      string
		source    string
		want      []string
		wantPanic bool
		wantCode  int
	}{
		{
			name: "repeated_calls",
			source: `package main
func helper() int { return 1 }
func main() { _ = helper(); _ = helper() }`,
			want: []string{"entry:main", "entry:helper", "leave:helper", "entry:helper", "leave:helper", "leave:main"},
		},
		{
			name: "normal_defer",
			source: `package main
func cleanup() {}
func helper() int { defer cleanup(); return 42 }
func main() { if helper() != 42 { panic("result") } }`,
			want: []string{"entry:main", "entry:helper", "entry:cleanup", "leave:cleanup", "leave:helper", "leave:main"},
		},
		{
			name: "named_result_with_range_defer",
			source: `package main
func each(yield func(int) bool) { yield(2) }
func helper() (n int) {
 for v := range each { defer func() { n += v }() }
 return 40
}
func main() { if helper() != 42 { panic("result") } }`,
			want: []string{
				"entry:main", "entry:helper", "entry:each", "entry:helper$1",
				"leave:helper$1", "leave:each", "entry:helper$1$1", "leave:helper$1$1",
				"leave:helper", "leave:main",
			},
		},
		{
			name: "panic_without_user_defer",
			source: `package main
func helper() { panic("boom") }
func main() { helper() }`,
			want:      []string{"entry:main", "entry:helper", "leave:helper", "leave:main"},
			wantPanic: true,
		},
		{
			name: "panic_with_defers",
			source: `package main
func first() {}
func second() {}
func helper() { defer first(); defer second(); panic("boom") }
func main() { helper() }`,
			want: []string{
				"entry:main", "entry:helper", "entry:second", "leave:second",
				"entry:first", "leave:first", "leave:helper", "leave:main",
			},
			wantPanic: true,
		},
		{
			name: "recovered_in_caller",
			source: `package main
func helper() { panic("boom") }
func main() { defer func() { recover() }(); helper() }`,
			want: []string{
				"entry:main", "entry:helper", "leave:helper",
				"entry:main$1", "leave:main$1", "leave:main",
			},
		},
		{
			name: "runtime_panic",
			source: `package main
func helper(n int) int { return 42 / n }
func main() { _ = helper(0) }`,
			want:      []string{"entry:main", "entry:helper", "leave:helper", "leave:main"},
			wantPanic: true,
		},
		{
			name: "recovered_named_result",
			source: `package main
func helper() (n int) {
 defer func() { recover(); n = 42 }()
 panic("boom")
}
func main() { if helper() != 42 { panic("result") } }`,
			want: []string{"entry:main", "entry:helper", "entry:helper$1", "leave:helper$1", "leave:helper", "leave:main"},
		},
		{
			name: "panic_in_user_defer",
			source: `package main
func cleanup() { panic("boom") }
func helper() { defer cleanup() }
func main() { helper() }`,
			want:      []string{"entry:main", "entry:helper", "entry:cleanup", "leave:cleanup", "leave:helper", "leave:main"},
			wantPanic: true,
		},
		{
			name: "recursive",
			source: `package main
func helper(n int) { if n > 0 { helper(n-1) } }
func main() { helper(1) }`,
			want: []string{"entry:main", "entry:helper", "entry:helper", "leave:helper", "leave:helper", "leave:main"},
		},
		{
			name: "goexit_main",
			source: `package main
import "runtime"
func cleanup() {}
func main() { defer cleanup(); runtime.Goexit() }`,
			want:      []string{"entry:main", "entry:cleanup", "leave:cleanup", "leave:main"},
			wantPanic: true,
		},
		{
			name: "os_exit",
			source: `package main
import "os"
func helper() { os.Exit(7) }
func main() { helper() }`,
			want:     []string{"entry:main", "entry:helper", "leave:helper", "leave:main"},
			wantCode: 7,
		},
	}
	for _, backend := range []string{"stack", "bytecode"} {
		t.Run(backend, func(t *testing.T) {
			for _, mode := range []struct {
				name string
				mode ixgo.Mode
			}{
				{"default", 0},
				{"cached", ixgo.EnableCachedReg},
			} {
				for _, tt := range tests {
					t.Run(mode.name+"/"+tt.name, func(t *testing.T) {
						ctx := ixgo.NewContext(mode.mode)
						ctx.Backend = backend
						var events []string
						record := func(event string, info *ixgo.FuncInfo) {
							if info.Function == nil || info.Frame == nil {
								t.Fatalf("%s callback received incomplete FuncInfo", event)
							}
							_ = info.Position()
							if info.Name() != "init" {
								events = append(events, event+":"+info.Name())
							}
						}
						ctx.SetFuncHook(func(info *ixgo.FuncInfo) { record("entry", info) }, func(info *ixgo.FuncInfo) { record("leave", info) })
						code, err := ctx.RunFile("main.go", tt.source, nil)
						if (err != nil) != tt.wantPanic {
							t.Fatalf("RunFile error = %v, want panic = %v", err, tt.wantPanic)
						}
						if !tt.wantPanic && code != tt.wantCode {
							t.Fatalf("exit code = %d, want %d", code, tt.wantCode)
						}
						if !reflect.DeepEqual(events, tt.want) {
							t.Fatalf("events = %v, want %v", events, tt.want)
						}
					})
				}
			}
		})
	}
}

func TestContextDiagnostics(t *testing.T) {
	for _, backend := range []string{"stack", "bytecode"} {
		t.Run(backend, func(t *testing.T) {
			ctx := ixgo.NewContext(0)
			ctx.Backend = backend
			var positions, clears int
			ctx.SetExecutionTracker(ixgo.NewExecutionTracker(func(p ixgo.ExecutionPosition) {
				if p.Clear {
					clears++
				} else if p.Position.Filename == "diagnostic.go" {
					positions++
				}
			}))
			var observed, observedFunc bool
			ctx.SetDebug(func(info *ixgo.DebugInfo) {
				if v, value, ok := info.AsVar(); ok && v.Name() == "n" && !info.IsAddr {
					observed = info.Position().Filename == "diagnostic.go" && value == 41
				}
				if f, ok := info.AsFunc(); ok && f.Name() == "add" {
					observedFunc = true
				}
			})
			want := errors.New("replacement")
			var panics int
			ctx.SetPanic(func(info *ixgo.PanicInfo) {
				panics++
				if info.Parent() == nil || info.Position().Filename != "diagnostic.go" || info.FunctionName() == "" {
					t.Errorf("incomplete panic diagnostic: parent=%v pos=%v", info.Parent(), info.Position())
				}
				info.Error = want
			})
			i, err := ctx.LoadInterp("diagnostic.go", `package main
func add(n int) int { return n + 1 }
func Run(n int) int { return add(n) }
func Fail() { panic("script") }
func Host(f func()) { f() }
func Recover() (out any) { defer func(){ out = recover() }(); panic("original") }
`)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			ctx.SetDebug(nil)
			ctx.SetPanic(nil)
			if value, err := i.RunFunc("Run", 41); err != nil || value != 42 {
				t.Fatalf("Run = %v, %v", value, err)
			}
			if !observed || !observedFunc || positions == 0 || clears == 0 {
				t.Fatalf("observed var=%v func=%v positions=%d clears=%d", observed, observedFunc, positions, clears)
			}
			if _, err := i.RunFunc("Fail"); err != want {
				t.Fatalf("Fail = %v", err)
			}
			if _, err := i.RunFunc("Host", func() { panic("native") }); err != want {
				t.Fatalf("Host = %v", err)
			}
			if v, err := i.RunFunc("Recover"); err != nil || v != want {
				t.Fatalf("Recover = %v, %v", v, err)
			}
			if panics != 3 {
				t.Fatalf("panic callback count = %d", panics)
			}
		})
	}
}

func TestContextFuncHookSnapshot(t *testing.T) {
	for _, backend := range []string{"stack", "bytecode"} {
		t.Run(backend, func(t *testing.T) {
			ctx := ixgo.NewContext(0)
			ctx.Backend = backend
			var calls int
			ctx.SetFuncHook(func(*ixgo.FuncInfo) { calls++ }, nil)
			pkg, err := ctx.LoadFile("snapshot.go", "package main; func F() int { return 1 }")
			if err != nil {
				t.Fatal(err)
			}
			i, err := ctx.NewInterp(pkg)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			ctx.SetFuncHook(nil, nil)
			j, err := ctx.NewInterp(pkg)
			if err != nil {
				t.Fatal(err)
			}
			defer j.UnsafeRelease()
			for _, vm := range []*ixgo.Interp{i, j} {
				if _, err := vm.RunFunc("F"); err != nil {
					t.Fatal(err)
				}
			}
			if calls != 1 {
				t.Fatalf("hook calls = %d", calls)
			}
		})
	}
}

func TestContextCallbacksInREPL(t *testing.T) {
	for _, backend := range []string{"stack", "bytecode"} {
		t.Run(backend, func(t *testing.T) {
			ctx := ixgo.NewContext(0)
			ctx.Backend = backend
			var calls []string
			ctx.SetFuncHook(func(info *ixgo.FuncInfo) { calls = append(calls, "+"+info.Name()) },
				func(info *ixgo.FuncInfo) { calls = append(calls, "-"+info.Name()) })
			var debug, positions int
			ctx.SetDebug(func(*ixgo.DebugInfo) { debug++ })
			ctx.SetExecutionTracker(ixgo.NewExecutionTracker(func(p ixgo.ExecutionPosition) {
				if !p.Clear {
					positions++
				}
			}))
			wantPanic := errors.New("REPL panic")
			ctx.SetPanic(func(info *ixgo.PanicInfo) { info.Error = wantPanic })
			r := ixgo.NewRepl(ctx)
			for _, src := range []string{"x := 40", "x += 2"} {
				if err := r.Run(src); err != nil {
					t.Fatal(err)
				}
			}
			calls, debug, positions = nil, 0, 0
			_, values, err := r.Eval("x")
			if err != nil || fmt.Sprint(values) != "[42 int]" {
				t.Fatalf("Eval(x) = %v, %v", values, err)
			}
			if !reflect.DeepEqual(calls, []string{"+init", "-init", "+main", "-main"}) || debug == 0 || positions == 0 {
				t.Fatalf("REPL callbacks: hooks=%v debug=%d positions=%d", calls, debug, positions)
			}
			if err := r.Run(`panic("failure")`); !errors.Is(err, wantPanic) {
				t.Fatalf("REPL panic = %v", err)
			}
		})
	}
}

func TestBytecodeArtifactExecutionTracker(t *testing.T) {
	ctx := ixgo.NewContext(0)
	ctx.SetDebug(nil) // retain source events in the artifact
	pkg, err := ctx.LoadFile("tracked.go", `package main
func F(n int) int { return n + 1 }
`)
	if err != nil {
		t.Fatal(err)
	}
	image, err := bytecode.ExportCompact(bytecode.NewCompiler(ctx), pkg)
	if err != nil {
		t.Fatal(err)
	}
	loader := bytecode.NewCompiler(ixgo.NewContext(0))
	var hits int
	loader.Config.ExecutionTracker = ixgo.NewExecutionTracker(func(p ixgo.ExecutionPosition) {
		if p.Position.Filename == "tracked.go" {
			hits++
		}
	})
	i, err := loader.LoadCompact(image)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	if v, err := i.RunFunc("F", 41); err != nil || v != 42 || hits == 0 {
		t.Fatalf("F = %v, %v; position events = %d", v, err, hits)
	}
}
