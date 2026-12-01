//go:build instruction

package ixgo_test

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/goplus/ixgo"
	_ "github.com/goplus/ixgo/pkg/fmt"
	_ "github.com/goplus/ixgo/pkg/math"
	_ "github.com/goplus/ixgo/pkg/reflect"
	_ "github.com/goplus/ixgo/pkg/runtime"
	_ "github.com/goplus/ixgo/pkg/strings"
)

func TestBytecodeFeatures(t *testing.T) {
	const source = `package main
import (
 "fmt"
 "math"
 "reflect"
 "runtime"
 "strings"
)

type Node struct { Value int; Next *Node }
func (n *Node) Sum() int { if n == nil { return 0 }; return n.Value+n.Next.Sum() }
func namedRecursive(n *Node) int { if n == nil { return 0 }; return n.Value+namedRecursive(n.Next) }
type Base struct { N int }
func (b Base) Value() int { return b.N }
type Outer struct { Base }
func (o *Outer) Plus(x int) int { return o.N+x }
func generic[T any](v T) T { return v }
func methods() []int { o:=&Outer{Base{4}}; var v interface{Value() int}=o; return []int{o.Value(),o.Plus(3),v.Value()} }
func reflectCall() int { f:=func(a,b int) int{return a+b}; r:=reflect.ValueOf(f).Call([]reflect.Value{reflect.ValueOf(2),reflect.ValueOf(5)}); return int(r[0].Int()) }
func genericRun() string { return fmt.Sprint(generic(7), generic("x")) }
func localType() int { type pair struct { a,b int }; p:=pair{2,3}; return p.a+p.b }
func closure() func(int) int { n:=4; return func(x int) int { return n+x } }
func closureRun() int { return closure()(6) }
func ranges() int { m:=map[string]int{"a":2,"b":3}; n:=0; for _,v:=range m { n+=v }; for _,r:=range "go" { n+=int(r) }; return n }
func selectRun() int { c:=make(chan int,1); c<-9; select { case x:=<-c: return x; default:return 0 } }
func conversions() int { a:=[3]int{1,2,3}; s:=a[:]; return len([]int(s))+len([3]int(s)) }
func hostCalls() string { return fmt.Sprintf("%s:%.0f", strings.ToUpper("ok"), math.Sqrt(49)) }
func panicAt() { panic("bytecode feature panic") }
func big() int { s:=0; for i:=0;i<10000;i++ { s+=i; if i%997==0 { runtime.GC() } }; n:=&Node{Value:3,Next:&Node{Value:4}}; return s+n.Sum()+namedRecursive(n) }
func Run() []interface{} { return []interface{}{methods(),reflectCall(),genericRun(),localType(),closureRun(),ranges(),selectRun(),conversions(),hostCalls(),big()} }
`
	mode := ixgo.DisableMemo | ixgo.EnableBytecodeDispatch
	for _, extra := range []ixgo.Mode{0, ixgo.ExperimentalSupportGC | ixgo.EnableGCExecutionPlan} {
		t.Run(fmt.Sprintf("gc-%v", extra != 0), func(t *testing.T) {
			build := ixgo.NewContext(mode | extra)
			old, err := build.LoadInterp("bytecode_features.go", source)
			if err != nil {
				t.Fatal(err)
			}
			if err := old.RunInit(); err != nil {
				t.Fatal(err)
			}
			want, err := old.RunFunc("Run")
			if err != nil {
				t.Fatal(err)
			}
			panicWant, panicErr := old.RunFunc("panicAt")
			if panicWant != nil || panicErr == nil || !strings.Contains(panicErr.Error(), "bytecode feature panic") {
				t.Fatalf("panic result: %v, %v", panicWant, panicErr)
			}
			var wire bytes.Buffer
			b, err := old.ExportBytecode()
			if err != nil {
				t.Fatal(err)
			}
			if _, err := b.WriteTo(&wire); err != nil {
				t.Fatal(err)
			}

			loaded, err := ixgo.NewContext(mode | extra).LoadBytecode(&wire)
			if err != nil {
				t.Fatal(err)
			}
			defer loaded.UnsafeRelease()
			if err := loaded.RunInit(); err != nil {
				t.Fatal(err)
			}
			got, err := loaded.RunFunc("Run")
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("Run: got %#v want %#v", got, want)
			}
			if _, err := loaded.RunFunc("panicAt"); err == nil || err.Error() != panicErr.Error() {
				t.Fatalf("panic error: got %v want %v", err, panicErr)
			}
		})
	}
}
