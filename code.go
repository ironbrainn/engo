package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

type Opcode byte

const (
	OpConstant Opcode = iota
	OpSetVar
	OpGetVar
	OpAdd
	OpSub
	OpMul
	OpDiv
	OpEqual
	OpGreaterThan
	OpLessThan
	OpJumpIfFalse
	OpJump
	OpPop
	OpNot
	OpPrint
)

type Definition struct {
	Name          string
	OperandWidths []int
}

var definitions = map[Opcode]*Definition{
	OpConstant:    {"OpConstant", []int{2}},
	OpSetVar:      {"OpSetVar", []int{2}},
	OpGetVar:      {"OpGetVar", []int{2}},
	OpAdd:         {"OpAdd", []int{}},
	OpSub:         {"OpSub", []int{}},
	OpMul:         {"OpMul", []int{}},
	OpDiv:         {"OpDiv", []int{}},
	OpEqual:       {"OpEqual", []int{}},
	OpGreaterThan: {"OpGreaterThan", []int{}},
	OpLessThan:    {"OpLessThan", []int{}},
	OpJumpIfFalse: {"OpJumpIfFalse", []int{2}},
	OpJump:        {"OpJump", []int{2}},
	OpPop:         {"OpPop", []int{}},
	OpNot:         {"OpNot", []int{}},
	OpPrint:       {"OpPrint", []int{}},
}

type Instruction []byte

func Lookup(op byte) (*Definition, error) {
	def, ok := definitions[Opcode(op)]
	if !ok {
		return nil, fmt.Errorf("opcode %d undefined", op)
	}
	return def, nil
}

func Make(op Opcode, operands ...int) Instruction {
	def, ok := definitions[op]
	if !ok {
		return Instruction{}
	}

	instructionLen := 1
	for _, width := range def.OperandWidths {
		instructionLen += width
	}

	instruction := make([]byte, instructionLen)
	instruction[0] = byte(op)

	offset := 1
	for i, o := range operands {
		width := def.OperandWidths[i]
		switch width {
		case 2:
			binary.BigEndian.PutUint16(instruction[offset:], uint16(o))
		case 1:
			instruction[offset] = byte(o)
		}
		offset += width
	}

	return instruction
}

// String disassembles the instructions. It stops at the first malformed
// instruction instead of looping forever.
func (ins Instruction) String() string {
	var out bytes.Buffer

	i := 0
	for i < len(ins) {
		def, err := Lookup(ins[i])
		if err != nil {
			fmt.Fprintf(&out, "%04d ERROR: %s\n", i, err)
			return out.String()
		}

		need := 0
		for _, w := range def.OperandWidths {
			need += w
		}
		if i+1+need > len(ins) {
			fmt.Fprintf(&out, "%04d ERROR: truncated %s\n", i, def.Name)
			return out.String()
		}

		operands, read := ReadOperands(def, ins[i+1:])
		fmt.Fprintf(&out, "%04d %s", i, def.Name)

		for _, o := range operands {
			fmt.Fprintf(&out, " %d", o)
		}
		out.WriteByte('\n')

		i += 1 + read
	}

	return out.String()
}

func ReadOperands(def *Definition, ins Instruction) ([]int, int) {
	operands := make([]int, len(def.OperandWidths))
	offset := 0

	for i, width := range def.OperandWidths {
		switch width {
		case 2:
			operands[i] = int(binary.BigEndian.Uint16(ins[offset:]))
		case 1:
			operands[i] = int(ins[offset])
		}
		offset += width
	}

	return operands, offset
}
