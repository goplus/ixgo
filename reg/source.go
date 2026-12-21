package reg

import (
	"go/ast"
	"go/build"
	"go/token"
	"sync"
)

// EmbedProcessor processes embed directives into a generated AST file.
type EmbedProcessor interface {
	LoadPkg(bp *build.Package, fset *token.FileSet, files []*ast.File, test bool, xtest bool) (*ast.File, error)
	LoadFiles(pkgName string, dir string, fset *token.FileSet, files []*ast.File) (*ast.File, error)
}

// TestProcessor generates the entry point for a test package.
type TestProcessor interface {
	LoadMain(ctx *build.Context, bp *build.Package) ([]byte, error)
}

var sourceProcessors struct {
	sync.RWMutex
	embed EmbedProcessor
	test  TestProcessor
}

// RegisterEmbedProcessor sets the global embed processor. Passing nil clears it.
func RegisterEmbedProcessor(processor EmbedProcessor) {
	sourceProcessors.Lock()
	sourceProcessors.embed = processor
	sourceProcessors.Unlock()
}

// LookupEmbedProcessor returns the registered embed processor, or nil.
func LookupEmbedProcessor() EmbedProcessor {
	sourceProcessors.RLock()
	defer sourceProcessors.RUnlock()
	return sourceProcessors.embed
}

// RegisterTestProcessor sets the global test processor. Passing nil clears it.
func RegisterTestProcessor(processor TestProcessor) {
	sourceProcessors.Lock()
	sourceProcessors.test = processor
	sourceProcessors.Unlock()
}

// LookupTestProcessor returns the registered test processor, or nil.
func LookupTestProcessor() TestProcessor {
	sourceProcessors.RLock()
	defer sourceProcessors.RUnlock()
	return sourceProcessors.test
}
