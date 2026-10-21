// Package code defines Engo's bytecode: opcodes, encoding and disassembly.
package code

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"sort"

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
	OpGetLocal   // push the local variable in slot N of the current call
	OpSetLocal   // pop into local slot N
	OpClearLocal // mark local slot N as unassigned
	OpCall       // call function N; its arguments are already on the stack
	OpReturn     // pop the result, discard the call's frame, push the result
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
	OpGetLocal:    {"OpGetLocal", []int{2}},
	OpSetLocal:    {"OpSetLocal", []int{2}},
	OpClearLocal:  {"OpClearLocal", []int{2}},
	OpCall:        {"OpCall", []int{2}},
	OpReturn:      {"OpReturn", []int{}},
}

// LineEntry says: instructions from Offset onward come from source line Line.
type LineEntry struct {
	Offset int
	Line   int
}

// LineTable maps instruction offsets back to source lines (for runtime errors
// and stack traces). Entries are ordered by offset.
type LineTable []LineEntry

// LineAt returns the source line of the instruction at offset, or 0 if unknown.
func (t LineTable) LineAt(offset int) int {
	i := sort.Search(len(t), func(i int) bool { return t[i].Offset > offset })
	if i == 0 {
		return 0
	}
	return t[i-1].Line
}

// Function is a compiled Engo function. Parameters are its first locals.
type Function struct {
	Name         string
	Params       []string
	NumLocals    int      // parameters + every local variable the body declares
	LocalNames   []string // LocalNames[i] is the source name of local slot i
	Instructions Instruction
	Lines        LineTable
}

// Bytecode is a compiled program.
type Bytecode struct {
	Instructions Instruction
	Constants    []object.Object
	// VarNames[i] is the source name of global variable slot i (for error messages).
	VarNames  []string
	Functions []*Function
	Lines     LineTable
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
