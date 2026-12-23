// Command ixbc inspects and runs ixgo bytecode artifacts.
package main

import (
	"os"

	"github.com/goplus/ixgo/cmd/internal/bytecode"

	_ "github.com/goplus/ixgo/backend/runtime"
	_ "github.com/goplus/ixgo/backend/runtime/directfunc"
	_ "github.com/goplus/ixgo/pkg"
	_ "github.com/goplus/ixgo/xgobuild/pkg"
)

func main() {
	os.Exit(bytecode.Main(os.Args[1:], os.Stdout, os.Stderr))
}
