package main

import (
	"encoding/binary"
	"fmt"
)

const StackSize = 2048
const MaxFrames = 1024

type VM struct {
	constants []Object
	stack     []Object
	sp        int
	globals   []Object

	frames      []*Frame
	framesIndex int

	gc *GC
}

func NewVM(bytecode *Bytecode) *VM {
	mainFrame := NewFrame(bytecode.Instructions, 0)
	frames := make([]*Frame, MaxFrames)
	frames[0] = mainFrame

	return &VM{
		constants:   bytecode.Constants,
		stack:       make([]Object, StackSize),
		sp:          0,
		globals:     make([]Object, 65536),
		frames:      frames,
		framesIndex: 1,
		gc:          NewGC(),
	}
}

func (vm *VM) currentFrame() *Frame {
	return vm.frames[vm.framesIndex-1]
}

func (vm *VM) Run() error {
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
				obj := vm.constants[constIndex]
				vm.gc.Track(obj)
				vm.push(obj)

			case OpSetVar:
				symbolIndex := int(binary.BigEndian.Uint16(ins[ip+1 : ip+3]))
				frame.ip += 2
				vm.globals[symbolIndex] = vm.pop()

			case OpGetVar:
				symbolIndex := int(binary.BigEndian.Uint16(ins[ip+1 : ip+3]))
				frame.ip += 2
				vm.push(vm.globals[symbolIndex])

			case OpAdd, OpSub, OpMul, OpDiv:
				err := vm.executeBinaryOperation(op)
				if err != nil {
					return err
				}

			case OpEqual, OpGreaterThan, OpLessThan:
				err := vm.executeComparison(op)
				if err != nil {
					return err
				}

			case OpJump:
				pos := int(binary.BigEndian.Uint16(ins[ip+1 : ip+3]))
				frame.ip = pos - 1

			case OpJumpIfFalse:
				pos := int(binary.BigEndian.Uint16(ins[ip+1 : ip+3]))
				frame.ip += 2
				condition := vm.pop()
				if !vm.isTruthy(condition) {
					frame.ip = pos - 1
				}

			case OpPop:
				vm.pop()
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
				return fmt.Errorf("runtime exception: math execution division by zero prohibited")
			}
			result = leftVal / rightVal
		}

		resObj := &Integer{Value: result}
		vm.gc.Track(resObj)
		vm.push(resObj)
		return nil
	}

	if op == OpAdd && left.Type() == STRING_OBJ && right.Type() == STRING_OBJ {
		resObj := &String{Value: left.(*String).Value + right.(*String).Value}
		vm.gc.Track(resObj)
		vm.push(resObj)
		return nil
	}
	return fmt.Errorf("unsupported type execution alignment for binary operation: %s and %s", left.Type(), right.Type())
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

		var resObj *Integer
		if result {
			resObj = &Integer{Value: 1}
		} else {
			resObj = &Integer{Value: 0}
		}
		vm.gc.Track(resObj)
		vm.push(resObj)
		return nil
	}
	if op == OpEqual && left.Type() == STRING_OBJ && right.Type() == STRING_OBJ {
		var resObj *Integer
		if left.(*String).Value == right.(*String).Value {
			resObj = &Integer{Value: 1}
		} else {
			resObj = &Integer{Value: 0}
		}
		vm.gc.Track(resObj)
		vm.push(resObj)
		return nil
	}
	return fmt.Errorf("comparison operation type mismatch error: %s vs %s", left.Type(), right.Type())
}

func (vm *VM) isTruthy(obj Object) bool {
	if obj == nil || obj.Type() == NULL_OBJ {
		return false
	}
	if obj.Type() == NUMBER_OBJ {
		return obj.(*Integer).Value != 0
	}
	return true
}

func (vm *VM) push(o Object) {
	if vm.sp >= StackSize {
		panic("virtual machine stack overflow")
	}
	vm.stack[vm.sp] = o
	vm.sp++
}

func (vm *VM) pop() Object {
	if vm.sp == 0 {
		panic("virtual machine stack underflow")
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

func (vm *VM) RunGC() int {
	return vm.gc.MarkAndSweep(vm.stack, vm.sp, vm.globals)
}
