package ixgo

import (
	"testing"

	"github.com/goplus/ixgo/reg"
)

func TestAutoPatchLoadsOnImport(t *testing.T) {
	const path = "example.com/ixgo-auto-patch"
	reg.RegisterPatch(path, "package autopatch\nconst Value = 42")

	ctx := NewContext(0)
	if err := ctx.AddImportFile(path, "base.go", "package autopatch\nvar Base = 1"); err != nil {
		t.Fatal(err)
	}
	if ctx.SourcePackage(path+"@patch") != nil {
		t.Fatal("automatic patch was parsed before its package was imported")
	}
	if _, err := ctx.Importer.Import(path); err != nil {
		t.Fatal(err)
	}
	if ctx.SourcePackage(path+"@patch") == nil {
		t.Fatal("automatic patch was not loaded on import")
	}

	ctx2 := NewContext(DisableAutoLoadPatchs)
	if err := ctx2.AddImportFile(path, "base.go", "package autopatch\nvar Base = 1"); err != nil {
		t.Fatal(err)
	}
	if _, err := ctx2.Importer.Import(path); err != nil {
		t.Fatal(err)
	}
	if ctx2.SourcePackage(path+"@patch") != nil {
		t.Fatal("disabled automatic patches were loaded")
	}
	reg.RegisterPatch(path, "package autopatch\nconst Other = 7")
	ctx3 := NewContext(0)
	ctx3.LoadAllAutoPatches()
	if ctx3.SourcePackage(path+"@patch") == nil {
		t.Fatal("explicit eager loading did not load automatic patches")
	}
}

func TestAutoPatchPreservesInvalidSourceHandling(t *testing.T) {
	const path = "example.com/ixgo-invalid-auto-patch"
	reg.RegisterPatch(path, "package invalid; func (")
	ctx := NewContext(0)
	if _, err := ctx.Importer.Import(path); err == nil {
		t.Fatal("invalid patch unexpectedly provided a package")
	}
}
