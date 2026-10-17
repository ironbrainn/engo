package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

const StackSize = 2048
const MaxFrames = 1024

// vmError is the only panic value the VM raises on purpose; Run converts it
// into a normal error. Any other panic is a real bug and is re-raised.
type vmError struct{ msg string }

type VM struct {
	constants []Object
	stack     []Object
	sp        int
	globals   []Object

	frames      []*Frame
	framesIndex int

	// Out is where `show` writes. Defaults to os.Stdout.
	Out io.Writer
}

func NewVM(bytecode *Bytecode) *VM {
	frames := make([]*Frame, MaxFrames)
	vm := &VM{
		stack:   make([]Object, StackSize),
		globals: make([]Object, 65536),
		frames:  frames,
		Out:     os.Stdout,
	}
	vm.LoadProgram(bytecode)
	return vm
}

// LoadProgram points the VM at new bytecode and resets execution state
// (stack, frames) while keeping globals, so the REPL can run line after line.
func (vm *VM) LoadProgram(bytecode *Bytecode) {
	vm.constants = bytecode.Constants
	vm.frames[0] = NewFrame(bytecode.Instructions, 0)
	vm.framesIndex = 1
	vm.sp = 0
}

func (vm *VM) currentFrame() *Frame {
	return vm.frames[vm.framesIndex-1]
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

	var frame *Frame
	var ip int
	var ins Instruction

	for vm.framesIndex > 0 {
		frame = vm.currentFrame()
		ins = frame.instructions

		if frame.ip >= len(ins)-1 {
			frame.ip = -1
		}

		for frame.ip < len(ins)-1 {
			frame.ip++
			ip = frame.ip
			op := Opcode(ins[ip])

			switch op {
			case OpConstant:
				constIndex := int(binary.BigEndian.Uint16(ins[ip+1 : ip+3]))
				frame.ip += 2
				vm.push(vm.constants[constIndex])

			case OpSetVar:
				symbolIndex := int(binary.BigEndian.Uint16(ins[ip+1 : ip+3]))
				frame.ip += 2
				vm.globals[symbolIndex] = vm.pop()

			case OpGetVar:
				symbolIndex := int(binary.BigEndian.Uint16(ins[ip+1 : ip+3]))
				frame.ip += 2
				val := vm.globals[symbolIndex]
				if val == nil {
					return fmt.Errorf("runtime error: a variable was used before it was given a value")
				}
				vm.push(val)

			case OpAdd, OpSub, OpMul, OpDiv:
				if err := vm.executeBinaryOperation(op); err != nil {
					return err
				}

			case OpEqual, OpGreaterThan, OpLessThan:
				if err := vm.executeComparison(op); err != nil {
					return err
				}

			case OpNot:
				operand := vm.pop()
				vm.push(nativeBoolToObj(!isTruthy(operand)))

			case OpJump:
				pos := int(binary.BigEndian.Uint16(ins[ip+1 : ip+3]))
				frame.ip = pos - 1

			case OpJumpIfFalse:
				pos := int(binary.BigEndian.Uint16(ins[ip+1 : ip+3]))
				frame.ip += 2
				condition := vm.pop()
				if !isTruthy(condition) {
					frame.ip = pos - 1
				}

			case OpPrint:
				fmt.Fprintln(vm.Out, displayString(vm.pop()))

			case OpPop:
				vm.pop()

			default:
				return fmt.Errorf("runtime error: unknown opcode %d at offset %d", op, ip)
			}
		}
		vm.framesIndex--
	}
	return nil
}

func (vm *VM) executeBinaryOperation(op Opcode) error {
	right := vm.pop()
	left := vm.pop()

	if left.Type() == NUMBER_OBJ && right.Type() == NUMBER_OBJ {
		leftVal := left.(*Integer).Value
		rightVal := right.(*Integer).Value

		var result int64
		switch op {
		case OpAdd:
			result = leftVal + rightVal
		case OpSub:
			result = leftVal - rightVal
		case OpMul:
			result = leftVal * rightVal
		case OpDiv:
			if rightVal == 0 {
				return fmt.Errorf("runtime error: division by zero is prohibited")
			}
			result = leftVal / rightVal
		}

		vm.push(&Integer{Value: result})
		return nil
	}

	if op == OpAdd && left.Type() == STRING_OBJ && right.Type() == STRING_OBJ {
		vm.push(&String{Value: left.(*String).Value + right.(*String).Value})
		return nil
	}
	return fmt.Errorf("runtime error: unsupported types for binary operation: %s and %s", left.Type(), right.Type())
}

func (vm *VM) executeComparison(op Opcode) error {
	right := vm.pop()
	left := vm.pop()

	if left.Type() == NUMBER_OBJ && right.Type() == NUMBER_OBJ {
		leftVal := left.(*Integer).Value
		rightVal := right.(*Integer).Value

		var result bool
		switch op {
		case OpEqual:
			result = leftVal == rightVal
		case OpGreaterThan:
			result = leftVal > rightVal
		case OpLessThan:
			result = leftVal < rightVal
		}
		vm.push(nativeBoolToObj(result))
		return nil
	}
	if op == OpEqual && left.Type() == STRING_OBJ && right.Type() == STRING_OBJ {
		vm.push(nativeBoolToObj(left.(*String).Value == right.(*String).Value))
		return nil
	}
	return fmt.Errorf("runtime error: cannot compare %s with %s", left.Type(), right.Type())
}

func (vm *VM) push(o Object) {
	if vm.sp >= StackSize {
		panic(vmError{"stack overflow"})
	}
	vm.stack[vm.sp] = o
	vm.sp++
}

func (vm *VM) pop() Object {
	if vm.sp == 0 {
		panic(vmError{"stack underflow (compiler bug)"})
	}
	o := vm.stack[vm.sp-1]
	vm.sp--
	return o
}

func (vm *VM) InspectGlobal(index int) Object {
	if index < 0 || index >= len(vm.globals) {
		return nil
	}
	return vm.globals[index]
}
