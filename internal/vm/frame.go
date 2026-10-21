package vm

import "engo/internal/code"

// Frame is one active call. The main program is frame 0 (fn == nil).
// A function's locals live on the VM stack starting at basePointer; its
// parameters are the first locals.
type Frame struct {
	fn           *code.Function
	instructions code.Instruction
	ip           int
	basePointer  int
}

func NewFrame(instructions code.Instruction, basePointer int) *Frame {
	return &Frame{instructions: instructions, ip: -1, basePointer: basePointer}
}

func NewFunctionFrame(fn *code.Function, basePointer int) *Frame {
	return &Frame{fn: fn, instructions: fn.Instructions, ip: -1, basePointer: basePointer}
}
