package main

type Frame struct {
	instructions Instruction
	ip           int
	basePointer  int
}

func NewFrame(instructions Instruction, basePointer int) *Frame {
	return &Frame{
		instructions: instructions,
		ip:           -1,
		basePointer:  basePointer,
	}
}
