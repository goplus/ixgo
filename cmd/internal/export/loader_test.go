package export

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"sync"
	"testing"

	"golang.org/x/tools/go/loader"
)

func TestConcurrentTypeCheckImports(t *testing.T) {
	for _, source := range []bool{false, true} {
		t.Run(strconv.FormatBool(source), func(t *testing.T) {
			p := NewProgram(nil)
			const packages = 32
			infos := make([]loader.PackageInfo, packages)
			var wg sync.WaitGroup
			for i := range infos {
				for batch := 0; batch < 2; batch++ {
					file, err := parser.ParseFile(token.NewFileSet(), "p.go", `package p; import "fmt"; func F(){fmt.Println("ok")}`, 0)
					if err != nil {
						t.Fatal(err)
					}
					wg.Add(1)
					go func(info *loader.PackageInfo, file *ast.File) {
						defer wg.Done()
						if source {
							p.typeCheck(info, []*ast.File{file})
							if file.Decls[1].(*ast.FuncDecl).Body != nil {
								t.Error("exported function body retained")
							}
						} else {
							p.typeCheckCode(info, []*ast.File{file})
							if file.Decls[1].(*ast.FuncDecl).Body == nil {
								t.Error("code export removed body")
							}
						}
					}(&infos[i], file)
				}
			}
			wg.Wait()
			for i := range infos {
				imports := p.imps[&infos[i]]
				if len(imports) != 2 {
					t.Fatalf("package %d: %d imports", i, len(imports))
				}
				for _, spec := range imports {
					if spec.Path.Value != `"fmt"` {
						t.Fatalf("unexpected import %s", spec.Path.Value)
					}
				}
			}
		})
	}
}
