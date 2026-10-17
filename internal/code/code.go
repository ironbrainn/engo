// Package code defines Engo's bytecode: opcodes, encoding and disassembly.
package code

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"engo/internal/object"
)

type Opcode byte

const (
	OpConstant Opcode = iota
	OpTrue
	OpFalse
	OpNull // pushes `nothing`
	OpSetVar
	OpGetVar
	OpClearVar // marks a variable as unassigned
	OpAdd
	OpSub
	OpMul
	OpDiv
	OpMod
	OpEqual
	OpGreaterThan
	OpLessThan
	OpNot
	OpMinus
	OpJumpIfFalse
	OpJump
	OpPop
	OpPrint
)

// MaxOperand is the largest value a 2-byte operand can hold.
const MaxOperand = 0xFFFF

type Definition struct {
	Name          string
	OperandWidths []int
}

var definitions = map[Opcode]*Definition{
	OpConstant:    {"OpConstant", []int{2}},
	OpTrue:        {"OpTrue", []int{}},
	OpFalse:       {"OpFalse", []int{}},
	OpNull:        {"OpNull", []int{}},
	OpSetVar:      {"OpSetVar", []int{2}},
	OpGetVar:      {"OpGetVar", []int{2}},
	OpClearVar:    {"OpClearVar", []int{2}},
	OpAdd:         {"OpAdd", []int{}},
	OpSub:         {"OpSub", []int{}},
	OpMul:         {"OpMul", []int{}},
	OpDiv:         {"OpDiv", []int{}},
	OpMod:         {"OpMod", []int{}},
	OpEqual:       {"OpEqual", []int{}},
	OpGreaterThan: {"OpGreaterThan", []int{}},
	OpLessThan:    {"OpLessThan", []int{}},
	OpNot:         {"OpNot", []int{}},
	OpMinus:       {"OpMinus", []int{}},
	OpJumpIfFalse: {"OpJumpIfFalse", []int{2}},
	OpJump:        {"OpJump", []int{2}},
	OpPop:         {"OpPop", []int{}},
	OpPrint:       {"OpPrint", []int{}},
}

// Bytecode is a compiled program.
type Bytecode struct {
	Instructions Instruction
	Constants    []object.Object
	// VarNames[i] is the source name of variable slot i (for error messages).
	VarNames []string
}

type Instruction []byte

// Lookup returns the definition of an opcode byte.
func Lookup(op byte) (*Definition, error) {
	def, ok := definitions[Opcode(op)]
	if !ok {
		return nil, fmt.Errorf("opcode %d undefined", op)
	}
	return def, nil
}

// DefinitionOf returns the definition for op, or nil if it is undefined.
func DefinitionOf(op Opcode) *Definition { return definitions[op] }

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
