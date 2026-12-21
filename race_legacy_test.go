//go:build ixgo_legacy_stack

package ixgo_test

import (
	"context"
	"github.com/goplus/ixgo"
	"log"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

// TestTestdataFiles runs the interpreter on testdata/*.go.
func TestTestdataFilesRace3(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	ctx := ixgo.NewContext(ixgo.SupportMultipleInterp)
	var wg sync.WaitGroup
	for _, input := range testdataTests {
		wg.Add(1)
		go func() {
			file := filepath.Join(cwd, "testdata", input)
			_, err := ctx.Run(file, nil)
			if err != nil {
				t.Error(err)
			}
			wg.Done()
		}()
	}
	wg.Wait()
}

// TestTestdataFiles runs the interpreter on testdata/*.go.
func TestTestdataFilesRace4(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	ctx := ixgo.NewContext(ixgo.SupportMultipleInterp)
	ctx.RunContext = context.TODO()
	var wg sync.WaitGroup
	for _, input := range testdataTests {
		wg.Add(1)
		go func() {
			file := filepath.Join(cwd, "testdata", input)
			_, err := ctx.Run(file, nil)
			if err != nil {
				t.Error(err)
			}
			wg.Done()
		}()
	}
	wg.Wait()
}
