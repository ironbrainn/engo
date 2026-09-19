package main

const StackSize = 2048

type VM struct {
	constants    []Object
	instructions Instruction
	stack        []Object
	sp           int
	globals      []Object
}

func NewVM(bytecode *Bytecode) *VM {
	return &VM{
		instructions: bytecode.Instructions,
		constants:    bytecode.Constants,
		stack:        make([]Object, StackSize),
		sp:           0,
		globals:      make([]Object, 65536),
	}
}
