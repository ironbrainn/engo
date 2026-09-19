package main

const StackSize = 2048

type VM struct {
	constants    []Object
	instructions Instruction
	stack        []Object
	sp           int
	globals      []Object
}
