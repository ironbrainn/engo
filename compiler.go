package main

type Bytecode struct {
	Instructions Instruction
	Constants    []Object
}

type Compiler struct {
	instructions Instruction
	constants    []Object
	SymbolTable  *SymbolTable
}
