//go:build instruction

package ixgo

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func BenchmarkBytecodePersistenceExecution(b *testing.B) {
	for _, name := range []string{"arithmetic", "pairLoop", "pair2Loop", "fibish"} {
		for _, loaded := range []bool{false, true} {
			label := "source"
			if loaded {
				label = "file"
			}
			b.Run(name+"/"+label, func(b *testing.B) {
				mode := DisableMemo | EnableBytecodeDispatch
				i, err := NewContext(mode).LoadInterp("persist_bench.go", frameCallsSource)
				if err != nil {
					b.Fatal(err)
				}
				if loaded {
					b.Cleanup(i.UnsafeRelease)
					program, err := i.ExportBytecode()
					if err != nil {
						b.Fatal(err)
					}
					data, err := program.MarshalBinary()
					if err != nil {
						b.Fatal(err)
					}
					i, err = NewContext(mode).LoadBytecode(bytes.NewReader(data))
					if err != nil {
						b.Fatal(err)
					}
				}
				b.Cleanup(i.UnsafeRelease)
				if err = i.RunInit(); err != nil {
					b.Fatal(err)
				}
				n := 1000
				var want any = 499500
				switch name {
				case "pairLoop":
					want = 1000000
				case "pair2Loop":
					want = 999000
				case "fibish":
					n = 20
					want = Tuple{2584, 8362}
				}
				got, err := i.RunFunc(name, n)
				if err != nil || !reflect.DeepEqual(got, want) {
					b.Fatalf("got %v,%v", got, err)
				}
				b.ReportAllocs()
				b.ResetTimer()
				for b.Loop() {
					if _, err := i.RunFunc(name, n); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}

// BenchmarkBytecodeLoading excludes initialization and execution. Each iteration
// creates a context; bytecode input is memory-resident to isolate decoding.
func BenchmarkBytecodeLoading(b *testing.B) {
	for _, size := range []int{10, 100, 500} {
		var src strings.Builder
		src.WriteString("package main\n")
		for n := 0; n < size; n++ {
			fmt.Fprintf(&src, "func F%d(x int)int { s:=x;for j:=0;j<10;j++ {s+=j};return s }\n", n)
		}
		source := src.String()
		mode := EnableBytecodeDispatch
		i, err := NewContext(mode).LoadInterp("load_bench.go", source)
		if err != nil {
			b.Fatal(err)
		}
		program, err := i.ExportBytecode()
		if err != nil {
			b.Fatal(err)
		}
		data, err := program.MarshalBinary()
		if err != nil {
			b.Fatal(err)
		}
		i.UnsafeRelease()
		for _, kind := range []string{"stack", "source", "bytecode", "link"} {
			b.Run(fmt.Sprintf("funcs%d/%s", size, kind), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					loadMode := mode
					if kind == "stack" {
						loadMode = 0
					}
					ctx := NewContext(loadMode)
					var j *Interp
					var err error
					switch kind {
					case "stack", "source":
						j, err = ctx.LoadInterp("load_bench.go", source)
					case "bytecode":
						j, err = ctx.LoadBytecode(bytes.NewReader(data))
					case "link":
						j, err = program.Load(ctx)
					}
					if err != nil {
						b.Fatal(err)
					}
					j.UnsafeRelease()
				}
				b.ReportMetric(float64(len(data)), "artifact-B")
			})
		}
	}
}

// BenchmarkBytecodeStartup includes context creation, initialization and a short
// execution so the cache comparison covers the complete startup path.
func BenchmarkBytecodeStartup(b *testing.B) {
	programInterp, err := NewContext(EnableBytecodeDispatch).LoadInterp("startup.go", frameCallsSource)
	if err != nil {
		b.Fatal(err)
	}
	program, err := programInterp.ExportBytecode()
	if err != nil {
		b.Fatal(err)
	}
	data, err := program.MarshalBinary()
	if err != nil {
		b.Fatal(err)
	}
	programInterp.UnsafeRelease()
	for _, kind := range []string{"stack", "bytecode"} {
		b.Run(kind, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				mode := Mode(0)
				if kind == "bytecode" {
					mode = EnableBytecodeDispatch
				}
				ctx := NewContext(mode)
				var i *Interp
				var err error
				if kind == "stack" {
					i, err = ctx.LoadInterp("startup.go", frameCallsSource)
				} else {
					i, err = ctx.LoadBytecode(bytes.NewReader(data))
				}
				if err != nil {
					b.Fatal(err)
				}
				if err = i.RunInit(); err != nil {
					b.Fatal(err)
				}
				got, err := i.RunFunc("arithmetic", 1000)
				if err != nil || got != 499500 {
					b.Fatalf("got %v,%v", got, err)
				}
				i.UnsafeRelease()
			}
		})
	}
}
