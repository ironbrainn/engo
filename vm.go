package main

const StackSize = 2048
const MaxFrames = 1024

type VM struct {
	constants    []Object
	instructions Instruction
	stack        []Object
	sp           int
	globals      []Object
}

func NewVM(bytecode *Bytecode) *VM {
	return &VM{
		instructions: bytecode.Instructions,
		constants:    bytecode.Constants,
		stack:        make([]Object, StackSize),
		sp:           0,
		globals:      make([]Object, 65536),
	}
}

func (vm *VM) Run() error {
	for ip := 0; ip < len(vm.instructions); ip += 2 {
		op := Opcode(vm.instructions[ip])

		switch op {
		case OpConstant:
			constIndex := int(vm.instructions[ip+1])
			vm.push(vm.constants[constIndex])

		case OpSetVar:
			symbolIndex := int(vm.instructions[ip+1])
			vm.globals[symbolIndex] = vm.pop()
		}
	}
	return nil
}

func (vm *VM) push(o Object) {
	vm.stack[vm.sp] = o
	vm.sp++
}

func (vm *VM) pop() Object {
	o := vm.stack[vm.sp-1]
	vm.sp--
	return o
}

func (vm *VM) InspectGlobal(index int) Object {
	return vm.globals[index]
}
