package main

type Opcode byte

const (
	OpConstant Opcode = iota
	OpSetVar
	OpGetVar
	OpCompare
	OpJumpIfFalse
	OpCall
)

type Instruction []byte
