// Package vm executes Engo bytecode.
package vm

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"

	"engo/internal/code"
	"engo/internal/object"
)

const StackSize = 2048
const MaxFrames = 1024
const GlobalsSize = code.MaxOperand + 1

// vmError is the only panic value the VM raises on purpose; Run converts it
// into a normal error. Any other panic is a real bug and is re-raised.
type vmError struct{ msg string }

type VM struct {
	constants []object.Object
	varNames  []string
	stack     []object.Object
	sp        int
	globals   []object.Object

	frames      []*Frame
	framesIndex int

	// Out is where `show` writes. Defaults to os.Stdout.
	Out io.Writer

	// MaxSteps, when > 0, stops a run after that many instructions with an
	// error (a guard against infinite loops). 0 means unlimited.
	MaxSteps int64
}

func New(bytecode *code.Bytecode) *VM {
	vm := &VM{
		stack:   make([]object.Object, StackSize),
		globals: make([]object.Object, GlobalsSize),
		frames:  make([]*Frame, MaxFrames),
		Out:     os.Stdout,
	}
	vm.LoadProgram(bytecode)
	return vm
}

// LoadProgram points the VM at new bytecode and resets execution state
// (stack, frames) while keeping globals, so the REPL can run line after line.
func (vm *VM) LoadProgram(bytecode *code.Bytecode) {
	vm.constants = bytecode.Constants
	vm.varNames = bytecode.VarNames
	vm.frames[0] = NewFrame(bytecode.Instructions, 0)
	vm.framesIndex = 1
	vm.sp = 0
}

// StackDepth reports how many values are on the stack (0 between runs).
func (vm *VM) StackDepth() int { return vm.sp }

func (vm *VM) currentFrame() *Frame {
	return vm.frames[vm.framesIndex-1]
}

func (vm *VM) varName(slot int) string {
	if slot >= 0 && slot < len(vm.varNames) {
		return vm.varNames[slot]
	}
	return fmt.Sprintf("#%d", slot)
}

func (vm *VM) Run() (err error) {
	defer func() {
		if r := recover(); r != nil {
			if ve, ok := r.(vmError); ok {
				err = fmt.Errorf("runtime error: %s", ve.msg)
				return
			}
			panic(r)
		}
	}()

	vm.sp = 0
	var steps int64

	for vm.framesIndex > 0 {
		frame := vm.currentFrame()
		ins := frame.instructions

		if frame.ip >= len(ins)-1 {
			frame.ip = -1
		}

		for frame.ip < len(ins)-1 {
			frame.ip++
			ip := frame.ip
			op := code.Opcode(ins[ip])

			if vm.MaxSteps > 0 {
				steps++
				if steps > vm.MaxSteps {
					return fmt.Errorf("runtime error: the program ran for more than %d steps and was stopped (infinite loop?)", vm.MaxSteps)
				}
			}

			switch op {
			case code.OpConstant:
				constIndex := int(binary.BigEndian.Uint16(ins[ip+1 : ip+3]))
				frame.ip += 2
				vm.push(vm.constants[constIndex])

			case code.OpTrue:
				vm.push(object.True)

			case code.OpFalse:
				vm.push(object.False)

			case code.OpNull:
				vm.push(object.Nothing)

			case code.OpSetVar:
				slot := int(binary.BigEndian.Uint16(ins[ip+1 : ip+3]))
				frame.ip += 2
				vm.globals[slot] = vm.pop()

			case code.OpClearVar:
				slot := int(binary.BigEndian.Uint16(ins[ip+1 : ip+3]))
				frame.ip += 2
				vm.globals[slot] = nil

			case code.OpGetVar:
				slot := int(binary.BigEndian.Uint16(ins[ip+1 : ip+3]))
				frame.ip += 2
				val := vm.globals[slot]
				if val == nil {
					name := vm.varName(slot)
					return fmt.Errorf("runtime error: '%s' has no value yet (give it one with: %s is now <value>.)", name, name)
				}
				vm.push(val)

			case code.OpAdd, code.OpSub, code.OpMul, code.OpDiv, code.OpMod:
				right := vm.pop()
				left := vm.pop()
				res, err := object.Arith(arithOps[op], left, right)
				if err != nil {
					return fmt.Errorf("runtime error: %s", err)
				}
				vm.push(res)

			case code.OpEqual, code.OpGreaterThan, code.OpLessThan:
				right := vm.pop()
				left := vm.pop()
				res, err := object.Compare(compareOps[op], left, right)
				if err != nil {
					return fmt.Errorf("runtime error: %s", err)
				}
				vm.push(res)

			case code.OpNot:
				vm.push(object.Not(vm.pop()))

			case code.OpMinus:
				res, err := object.Negate(vm.pop())
				if err != nil {
					return fmt.Errorf("runtime error: %s", err)
				}
				vm.push(res)

			case code.OpJump:
				pos := int(binary.BigEndian.Uint16(ins[ip+1 : ip+3]))
				frame.ip = pos - 1

			case code.OpJumpIfFalse:
				pos := int(binary.BigEndian.Uint16(ins[ip+1 : ip+3]))
				frame.ip += 2
				if !object.IsTruthy(vm.pop()) {
					frame.ip = pos - 1
				}

			case code.OpPrint:
				fmt.Fprintln(vm.Out, object.Display(vm.pop()))

			case code.OpPop:
				vm.pop()

			default:
				return fmt.Errorf("runtime error: unknown opcode %d at offset %d", op, ip)
			}
		}
		vm.framesIndex--
	}
	return nil
}

var arithOps = map[code.Opcode]string{
	code.OpAdd: "+", code.OpSub: "-", code.OpMul: "*", code.OpDiv: "/", code.OpMod: "%",
}

var compareOps = map[code.Opcode]string{
	code.OpEqual: "==", code.OpGreaterThan: ">", code.OpLessThan: "<",
}

func (vm *VM) push(o object.Object) {
	if vm.sp >= StackSize {
		panic(vmError{"stack overflow"})
	}
	vm.stack[vm.sp] = o
	vm.sp++
}

func (vm *VM) pop() object.Object {
	if vm.sp == 0 {
		panic(vmError{"stack underflow (compiler bug)"})
	}
	o := vm.stack[vm.sp-1]
	vm.sp--
	return o
}
