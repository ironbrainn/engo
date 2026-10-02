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

func (f *Frame) Instructions() Instruction {
	return f.instructions
}

func (f *Frame) IP() int {
	return f.ip
}

func (f *Frame) SetIP(newIP int) {
	f.ip = newIP
}

func (f *Frame) BasePointer() int {
	return f.basePointer
}

func (f *Frame) HasNext() bool {
	return f.ip < len(f.instructions)-1
}

func (f *Frame) NextOpcode() byte {
	f.ip++
	return f.instructions[f.ip]
}
