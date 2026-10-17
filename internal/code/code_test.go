package code

import (
	"strings"
	"testing"
)

func TestDisassembleRoundTrip(t *testing.T) {
	ins := Instruction{}
	ins = append(ins, Make(OpConstant, 65535)...)
	ins = append(ins, Make(OpAdd)...)
	ins = append(ins, Make(OpJumpIfFalse, 7)...)
	want := "0000 OpConstant 65535\n0003 OpAdd\n0004 OpJumpIfFalse 7\n"
	if got := ins.String(); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestDisassemblerTerminatesOnBadBytecode(t *testing.T) {
	if s := (Instruction{255}).String(); !strings.Contains(s, "ERROR") {
		t.Errorf("unknown opcode: got %q", s)
	}
	if s := (Instruction{byte(OpConstant), 0}).String(); !strings.Contains(s, "truncated") {
		t.Errorf("truncated operand: got %q", s)
	}
}

func TestEveryOpcodeHasADefinition(t *testing.T) {
	for op := OpConstant; op <= OpPrint; op++ {
		if DefinitionOf(op) == nil {
			t.Errorf("opcode %d has no definition", op)
		}
	}
}
