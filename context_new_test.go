//go:build !ixgo_legacy_stack

package ixgo

import (
	"strings"
	"testing"
)

func TestTestPkgBackendError(t *testing.T) {
	ctx := NewContext(0)
	ctx.Backend = "missing-test-backend"
	pkg, err := ctx.LoadFile("main.go", "package main; func main() {}")
	if err != nil {
		t.Fatal(err)
	}
	if err := ctx.TestPkg(pkg, "main.go", nil); err == nil || !strings.Contains(err.Error(), `compiler backend "missing-test-backend" is not registered`) {
		t.Fatalf("TestPkg error = %v", err)
	}
}
