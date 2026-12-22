//go:build go1.24

package main

import (
	"github.com/goplus/ixgo"
	_ "github.com/goplus/ixgo/backend/stack"
	_ "github.com/goplus/ixgo/pkg/crypto/pbkdf2"
	_ "github.com/goplus/ixgo/pkg/crypto/sha256"
	"os"
	"testing"
)

func TestPatch(t *testing.T) {
	src, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = ixgo.NewContext(0).RunFile("main.go", src, nil); err != nil {
		t.Fatal(err)
	}
}
