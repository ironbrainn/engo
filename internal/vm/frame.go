package vm

import "engo/internal/code"

type Frame struct {
	instructions code.Instruction
	ip           int
	basePointer  int
}

func NewFrame(instructions code.Instruction, basePointer int) *Frame {
	return &Frame{
		instructions: instructions,
		ip:           -1,
		basePointer:  basePointer,
	}
}
