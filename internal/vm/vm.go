package vm

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strings"

	"engo/internal/code"
	"engo/internal/object"
	"engo/internal/stdlib"
)

const (
	StackSize   = 1 << 16
	MaxFrames   = 10000
	GlobalsSize = code.MaxOperand + 1
)

type vmError struct{ msg string }

type VM struct {
	constants []object.Object
	varNames  []string
	functions []*code.Function
	lines     code.LineTable
	stack     []object.Object
	sp        int
	globals   []object.Object

	frames      []*Frame
	framesIndex int

	In       io.Reader
	inReader *bufio.Reader
	inSource io.Reader
	Out      io.Writer
	MaxSteps int64
}

func New(bytecode *code.Bytecode) *VM {
	vm := &VM{
		stack:   make([]object.Object, StackSize),
		globals: make([]object.Object, GlobalsSize),
		frames:  make([]*Frame, MaxFrames),
		In:      os.Stdin,
		Out:     os.Stdout,
	}
	vm.LoadProgram(bytecode)
	return vm
}

func (vm *VM) LoadProgram(bytecode *code.Bytecode) {
	vm.constants = bytecode.Constants
	vm.varNames = bytecode.VarNames
	vm.functions = bytecode.Functions
	vm.lines = bytecode.Lines
	vm.frames[0] = NewFrame(bytecode.Instructions, 0)
	vm.framesIndex = 1
	vm.sp = 0
}

func (vm *VM) StackDepth() int { return vm.sp }

func (vm *VM) readLine() (string, error) {
	src := vm.In
	if src == nil {
		src = os.Stdin
	}
	if vm.inReader == nil || vm.inSource != src {
		vm.inReader = bufio.NewReader(src)
		vm.inSource = src
	}
	line, err := vm.inReader.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}
	line = strings.TrimRight(line, "\r\n")
	return line, nil
}

func nameOf(names []string, slot int) string {
	if slot >= 0 && slot < len(names) {
		return names[slot]
	}
	return fmt.Sprintf("#%d", slot)
}

func (vm *VM) fail(format string, args ...interface{}) error {
	e := &RuntimeError{Message: fmt.Sprintf(format, args...)}
	for i := vm.framesIndex - 1; i >= 0; i-- {
		f := vm.frames[i]
		entry := TraceEntry{}
		if f.fn != nil {
			entry.Function = f.fn.Name
			entry.Line = f.fn.Lines.LineAt(f.ip)
		} else {
			entry.Line = vm.lines.LineAt(f.ip)
		}
		e.Trace = append(e.Trace, entry)
	}
	return e
}

func (vm *VM) Run() (err error) {
	defer func() {
		if r := recover(); r != nil {
			if ve, ok := r.(vmError); ok {
				err = vm.fail("%s", ve.msg)
				return
			}
			panic(r)
		}
	}()

	vm.sp = 0
	var steps int64

	for {
		frame := vm.frames[vm.framesIndex-1]
		ins := frame.instructions

		if frame.ip >= len(ins)-1 {
			if vm.framesIndex == 1 {
				return nil
			}
			return vm.fail("a function ended without giving back a value (compiler bug)")
		}

		frame.ip++
		ip := frame.ip
		op := code.Opcode(ins[ip])

		if vm.MaxSteps > 0 {
			steps++
			if steps > vm.MaxSteps {
				return vm.fail("the program ran for more than %d steps and was stopped (infinite loop?)", vm.MaxSteps)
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
				name := nameOf(vm.varNames, slot)
				return vm.fail("'%s' has no value yet (give it one with: %s is now <value>.)", name, name)
			}
			vm.push(val)

		case code.OpSetLocal:
			slot := int(binary.BigEndian.Uint16(ins[ip+1 : ip+3]))
			frame.ip += 2
			vm.stack[frame.basePointer+slot] = vm.pop()

		case code.OpClearLocal:
			slot := int(binary.BigEndian.Uint16(ins[ip+1 : ip+3]))
			frame.ip += 2
			vm.stack[frame.basePointer+slot] = nil

		case code.OpGetLocal:
			slot := int(binary.BigEndian.Uint16(ins[ip+1 : ip+3]))
			frame.ip += 2
			val := vm.stack[frame.basePointer+slot]
			if val == nil {
				name := nameOf(frame.fn.LocalNames, slot)
				return vm.fail("'%s' has no value yet (give it one with: %s is now <value>.)", name, name)
			}
			vm.push(val)

		case code.OpCall:
			fnIndex := int(binary.BigEndian.Uint16(ins[ip+1 : ip+3]))
			frame.ip += 2
			if fnIndex >= len(vm.functions) {
				return vm.fail("call to unknown function #%d (compiler bug)", fnIndex)
			}
			fn := vm.functions[fnIndex]
			if vm.framesIndex >= MaxFrames {
				return vm.fail("too many nested calls (limit %d); is a function calling itself forever?", MaxFrames)
			}
			base := vm.sp - len(fn.Params)
			if base < 0 {
				return vm.fail("missing call arguments (compiler bug)")
			}
			if base+fn.NumLocals > StackSize {
				return vm.fail("out of room for variables; calls are nested too deeply")
			}
			for i := vm.sp; i < base+fn.NumLocals; i++ {
				vm.stack[i] = nil
			}
			vm.sp = base + fn.NumLocals
			vm.frames[vm.framesIndex] = NewFunctionFrame(fn, base)
			vm.framesIndex++

		case code.OpCallBuiltin:
			bIdx := int(binary.BigEndian.Uint16(ins[ip+1 : ip+3]))
			frame.ip += 2
			b, ok := stdlib.ByIndex(bIdx)
			if !ok {
				return vm.fail("call to unknown built-in #%d (compiler bug)", bIdx)
			}
			nArgs := len(b.Params)
			if vm.sp < nArgs {
				return vm.fail("missing call arguments (compiler bug)")
			}
			args := make([]object.Object, nArgs)
			copy(args, vm.stack[vm.sp-nArgs:vm.sp])
			vm.sp -= nArgs
			res, err := b.Fn(args...)
			if err != nil {
				return vm.fail("%s", err)
			}
			vm.push(res)

		case code.OpReturn:
			result := vm.pop()
			vm.sp = frame.basePointer
			vm.framesIndex--
			vm.push(result)

		case code.OpBuildList:
			n := int(binary.BigEndian.Uint16(ins[ip+1 : ip+3]))
			frame.ip += 2
			if vm.sp < n {
				return vm.fail("stack underflow (compiler bug)")
			}
			elems := make([]object.Object, n)
			copy(elems, vm.stack[vm.sp-n:vm.sp])
			vm.sp -= n
			vm.push(&object.List{Elements: elems})

		case code.OpBuildMap:
			n := int(binary.BigEndian.Uint16(ins[ip+1 : ip+3]))
			frame.ip += 2
			total := n * 2
			if vm.sp < total {
				return vm.fail("stack underflow (compiler bug)")
			}
			start := vm.sp - total
			pairs := make(map[object.MapKey]object.MapPair, n)
			for i := 0; i < total; i += 2 {
				kObj := vm.stack[start+i]
				vObj := vm.stack[start+i+1]
				mk, err := object.MakeMapKey(kObj)
				if err != nil {
					vm.sp = start
					return vm.fail("%s", err)
				}
				pairs[mk] = object.MapPair{Key: kObj, Value: vObj}
			}
			vm.sp = start
			vm.push(&object.Map{Pairs: pairs})

		case code.OpIndex:
			idx := vm.pop()
			target := vm.pop()
			res, err := object.Index(target, idx)
			if err != nil {
				return vm.fail("%s", err)
			}
			vm.push(res)

		case code.OpSetIndex:
			val := vm.pop()
			idx := vm.pop()
			target := vm.pop()
			if err := object.SetIndex(target, idx, val); err != nil {
				return vm.fail("%s", err)
			}

		case code.OpIterInit:
			col := vm.pop()
			items, err := object.IterableItems(col)
			if err != nil {
				return vm.fail("%s", err)
			}
			vm.push(&object.Iterator{Items: items})

		case code.OpIterNext:
			jumpDone := int(binary.BigEndian.Uint16(ins[ip+1 : ip+3]))
			frame.ip += 2
			if vm.sp == 0 {
				return vm.fail("stack underflow (compiler bug)")
			}
			it, ok := vm.stack[vm.sp-1].(*object.Iterator)
			if !ok {
				return vm.fail("expected iterator on stack (compiler bug)")
			}
			if it.Index >= len(it.Items) {
				vm.pop()
				frame.ip = jumpDone - 1
			} else {
				item := it.Items[it.Index]
				it.Index++
				vm.push(item)
			}

		case code.OpAsk:
			prompt := vm.pop()
			fmt.Fprint(vm.Out, object.Display(prompt))
			line, err := vm.readLine()
			if err != nil {
				return vm.fail("could not read input: %s", err)
			}
			vm.push(&object.String{Value: line})

		case code.OpAdd, code.OpSub, code.OpMul, code.OpDiv, code.OpMod:
			right := vm.pop()
			left := vm.pop()
			res, err := object.Arith(arithOps[op], left, right)
			if err != nil {
				return vm.fail("%s", err)
			}
			vm.push(res)

		case code.OpEqual, code.OpGreaterThan, code.OpLessThan:
			right := vm.pop()
			left := vm.pop()
			res, err := object.Compare(compareOps[op], left, right)
			if err != nil {
				return vm.fail("%s", err)
			}
			vm.push(res)

		case code.OpNot:
			vm.push(object.Not(vm.pop()))

		case code.OpMinus:
			res, err := object.Negate(vm.pop())
			if err != nil {
				return vm.fail("%s", err)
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
			return vm.fail("unknown opcode %d at offset %d", op, ip)
		}
	}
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
