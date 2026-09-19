package main

type Frame struct {
	instructions Instruction
	ip           int
	basePointer  int
}
