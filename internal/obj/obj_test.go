package obj

import (
	"go/token"
	"testing"
)

func TestOpcodeAndSource(t *testing.T) {
	for op := OpInvalid; op <= OpDebugRef; op++ {
		if op.String() == "unknown" || op.String() == "" {
			t.Fatalf("unnamed opcode %d", op)
		}
	}
	if Opcode(65535).String() != "unknown" {
		t.Fatal("invalid opcode name")
	}
	s := Source{Position: token.Pos(17), Text: "return 42", Function: "main.Run", Opcode: uint16(OpReturn)}
	if s.Pos() != 17 || s.String() != "return 42" || s.FunctionName() != "main.Run" {
		t.Fatal("source metadata lost")
	}
	s.Text = ""
	if s.String() != "bytecode return" {
		t.Fatal(s.String())
	}
	if OperandAbsent != 0 || OperandRegister != 1 || OperandFunction != 2 || OperandBuiltin != 3 || OperandUnallocated != 4 {
		t.Fatal("operand wire values changed")
	}
}
