package main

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
	frame := vm.currentFrame()

	for frame.ip < len(frame.instructions)-1 {
		frame.ip++
		ip := frame.ip
		op := Opcode(frame.instructions[ip])

		switch op {
		case OpConstant:
			constIndex := int(frame.instructions[ip+1])
			frame.ip++

			obj := vm.constants[constIndex]
			vm.gc.Track(obj)
			vm.push(obj)

		case OpSetVar:
			symbolIndex := int(frame.instructions[ip+1])
			frame.ip++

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

func (vm *VM) RunGC() int {
	return vm.gc.MarkAndSweep(vm.stack, vm.sp, vm.globals)
}
