//go:build !instruction

package bytecode

import "fmt"

func instructionRequired() error {
	return fmt.Errorf("ixgo bytecode requires an executable built with -tags instruction; rebuild with: go build -tags instruction ./cmd/ixgo")
}

func buildBytecode(input, output string) error {
	return instructionRequired()
}

func runBytecode(input string, args []string) (int, error) {
	return 2, instructionRequired()
}
