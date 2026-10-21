// Package compiler turns an AST into bytecode.
package compiler

import (
	"fmt"
	"strings"

	"engo/internal/ast"
	"engo/internal/code"
	"engo/internal/object"
	"engo/internal/token"
)

// State is everything a compile adds to and reads from the program so far:
// global variables, constants and declared functions. The REPL keeps one
// State across lines; Clone lets a failed compile be thrown away cleanly.
type State struct {
	Symbols   *SymbolTable
	Constants []object.Object
	Functions []*code.Function
	funcIndex map[string]int
}

func NewState() *State {
	return &State{
		Symbols:   NewSymbolTable(),
		Constants: []object.Object{},
		funcIndex: map[string]int{},
	}
}

// Clone returns an independent copy of the state.
func (s *State) Clone() *State {
	c := &State{
		Symbols:   s.Symbols.Clone(),
		Constants: append([]object.Object(nil), s.Constants...),
		Functions: append([]*code.Function(nil), s.Functions...),
		funcIndex: make(map[string]int, len(s.funcIndex)),
	}
	for k, v := range s.funcIndex {
		c.funcIndex[k] = v
	}
	return c
}

type Compiler struct {
	state        *State
	instructions code.Instruction
	lines        code.LineTable
	curLine      int
	symbolTable  *SymbolTable // the table in effect: global, or a function's locals
	inFunction   bool
	err          error // first limit error (operand too large); reported by Compile(*Program)
}

func New() *Compiler { return NewWithState(NewState()) }

// NewWithState compiles into (and mutates) the given state.
func NewWithState(state *State) *Compiler {
	return &Compiler{
		state:        state,
		instructions: code.Instruction{},
		symbolTable:  state.Symbols,
	}
}

func posErr(tok token.Token, format string, args ...interface{}) error {
	return fmt.Errorf("line %d:%d: %s", tok.Line, tok.Col, fmt.Sprintf(format, args...))
}

func (c *Compiler) Compile(node ast.Node) error {
	switch node := node.(type) {
	case *ast.Program:
		return c.compileProgram(node)

	case *ast.FunctionDefinition:
		return c.compileFunction(node)

	case *ast.VarDeclarationNode:
		c.setLine(node.Token.Line)
		if c.symbolTable.IsDeclaredInCurrentScope(node.Name) {
			return posErr(node.Token, "'%s' already exists; to change it write: %s is now <value>.", node.Name, node.Name)
		}

		// Compile the value BEFORE defining the name, so a variable can't
		// read itself in its own initializer.
		if node.Value != nil {
			if err := c.Compile(node.Value); err != nil {
				return err
			}
			c.storeSymbol(c.symbolTable.Define(node.Name))
		} else {
			// Declared but unassigned: reading it is an error until it is
			// given a value. Clearing the slot makes loops start fresh.
			c.clearSymbol(c.symbolTable.Define(node.Name))
		}

	case *ast.AssignStatement:
		c.setLine(node.Token.Line)
		if err := c.Compile(node.Value); err != nil {
			return err
		}
		symbol, ok := c.symbolTable.Resolve(node.Name)
		if !ok {
			return posErr(node.Token, "undefined variable '%s'; create it first with: create variable %s.", node.Name, node.Name)
		}
		c.storeSymbol(symbol)

	case *ast.ShowStatement:
		c.setLine(node.Token.Line)
		if err := c.Compile(node.Value); err != nil {
			return err
		}
		c.emit(code.OpPrint)

	case *ast.ExpressionStatement:
		c.setLine(node.Token.Line)
		if err := c.Compile(node.Expression); err != nil {
			return err
		}
		c.emit(code.OpPop) // a call used as a statement: drop its result

	case *ast.GiveBackStatement:
		c.setLine(node.Token.Line)
		if !c.inFunction {
			return posErr(node.Token, "'give back' can only be used inside a function")
		}
		if node.Value != nil {
			if err := c.Compile(node.Value); err != nil {
				return err
			}
		} else {
			c.emit(code.OpNull)
		}
		c.emit(code.OpReturn)

	case *ast.PrefixExpression:
		if err := c.Compile(node.Right); err != nil {
			return err
		}
		switch node.Operator {
		case "-":
			c.emit(code.OpMinus)
		case "not":
			c.emit(code.OpNot)
		default:
			return posErr(node.Token, "unknown operator: %s", node.Operator)
		}

	case *ast.InfixExpression:
		return c.compileInfix(node)

	case *ast.CallExpression:
		return c.compileCall(node)

	case *ast.Identifier:
		symbol, ok := c.symbolTable.Resolve(node.Value)
		if !ok {
			if _, isFn := c.state.funcIndex[node.Value]; isFn {
				return posErr(node.Token, "'%s' is a function, not a variable; did you mean: call %s?", node.Value, node.Value)
			}
			return posErr(node.Token, "undefined variable '%s'", node.Value)
		}
		c.loadSymbol(symbol)

	case *ast.IntegerLiteral:
		c.emit(code.OpConstant, c.addConstant(&object.Integer{Value: node.Value}))

	case *ast.FloatLiteral:
		c.emit(code.OpConstant, c.addConstant(&object.Float{Value: node.Value}))

	case *ast.StringLiteral:
		c.emit(code.OpConstant, c.addConstant(&object.String{Value: node.Value}))

	case *ast.BooleanLiteral:
		if node.Value {
			c.emit(code.OpTrue)
		} else {
			c.emit(code.OpFalse)
		}

	case *ast.NothingLiteral:
		c.emit(code.OpNull)

	case *ast.IfConditionNode:
		c.setLine(node.Token.Line)
		if err := c.Compile(node.Condition); err != nil {
			return err
		}
		jumpIfFalsePos := c.emit(code.OpJumpIfFalse, 9999)
		if err := c.compileBlock(node.Consequent); err != nil {
			return err
		}
		if len(node.Alternative) > 0 {
			jumpOverElsePos := c.emit(code.OpJump, 9999)
			c.changeOperand(jumpIfFalsePos, len(c.instructions))
			if err := c.compileBlock(node.Alternative); err != nil {
				return err
			}
			c.changeOperand(jumpOverElsePos, len(c.instructions))
		} else {
			c.changeOperand(jumpIfFalsePos, len(c.instructions))
		}

	case *ast.LoopBlockNode:
		c.setLine(node.Token.Line)
		startingPos := len(c.instructions)
		if err := c.Compile(node.Condition); err != nil {
			return err
		}
		if node.Until {
			// "repeat until X" keeps looping while X is NOT true.
			c.emit(code.OpNot)
		}
		jumpIfFalsePos := c.emit(code.OpJumpIfFalse, 9999)
		if err := c.compileBlock(node.Body); err != nil {
			return err
		}
		c.setLine(node.Token.Line)
		c.emit(code.OpJump, startingPos)
		c.changeOperand(jumpIfFalsePos, len(c.instructions))
	}
	return nil
}

// compileProgram first declares every top-level function (so calls may appear
// before the definition, and functions may call each other), then compiles
// the statements in order. A function body sees the global variables declared
// above it in the source.
func (c *Compiler) compileProgram(program *ast.Program) error {
	for _, stmt := range program.Statements {
		if def, ok := stmt.(*ast.FunctionDefinition); ok {
			if err := c.declareFunction(def); err != nil {
				return err
			}
		}
	}
	for _, stmt := range program.Statements {
		if stmt != nil {
			if err := c.Compile(stmt); err != nil {
				return err
			}
		}
	}
	return c.err
}

func (c *Compiler) declareFunction(def *ast.FunctionDefinition) error {
	if _, exists := c.state.funcIndex[def.Name]; exists {
		return posErr(def.Token, "a function named '%s' already exists", def.Name)
	}
	c.state.funcIndex[def.Name] = len(c.state.Functions)
	c.state.Functions = append(c.state.Functions, &code.Function{Name: def.Name, Params: def.Params})
	return nil
}

func (c *Compiler) compileFunction(def *ast.FunctionDefinition) error {
	idx, ok := c.state.funcIndex[def.Name]
	if !ok {
		if err := c.declareFunction(def); err != nil {
			return err
		}
		idx = c.state.funcIndex[def.Name]
	}
	fn := c.state.Functions[idx]

	// Swap in a fresh code buffer and a table of locals for the body.
	savedIns, savedLines, savedLine := c.instructions, c.lines, c.curLine
	savedTable, savedIn := c.symbolTable, c.inFunction
	defer func() {
		c.instructions, c.lines, c.curLine = savedIns, savedLines, savedLine
		c.symbolTable, c.inFunction = savedTable, savedIn
	}()

	locals := NewEnclosedSymbolTable(c.state.Symbols)
	c.instructions, c.lines, c.curLine = code.Instruction{}, nil, 0
	c.symbolTable, c.inFunction = locals, true

	for _, param := range def.Params {
		locals.Define(param)
	}
	c.setLine(def.Token.Line)
	for _, stmt := range def.Body {
		if stmt != nil {
			if err := c.Compile(stmt); err != nil {
				return err
			}
		}
	}
	// Falling off the end gives back nothing.
	c.emit(code.OpNull)
	c.emit(code.OpReturn)

	fn.NumLocals = locals.TotalDefinitions()
	fn.LocalNames = locals.Names()
	fn.Instructions = c.instructions
	fn.Lines = c.lines
	return nil
}

func (c *Compiler) compileCall(node *ast.CallExpression) error {
	idx, ok := c.state.funcIndex[node.Name]
	if !ok {
		return posErr(node.Token, "undefined function '%s'", node.Name)
	}
	fn := c.state.Functions[idx]
	if len(node.Arguments) != len(fn.Params) {
		return posErr(node.Token, "%s but was given %d", describeArity(fn), len(node.Arguments))
	}
	for _, arg := range node.Arguments {
		if err := c.Compile(arg); err != nil {
			return err
		}
	}
	c.emit(code.OpCall, idx)
	return nil
}

func describeArity(fn *code.Function) string {
	switch len(fn.Params) {
	case 0:
		return fmt.Sprintf("'%s' takes no values", fn.Name)
	case 1:
		return fmt.Sprintf("'%s' takes 1 value (%s)", fn.Name, fn.Params[0])
	}
	return fmt.Sprintf("'%s' takes %d values (%s)", fn.Name, len(fn.Params), strings.Join(fn.Params, ", "))
}

func (c *Compiler) compileInfix(node *ast.InfixExpression) error {
	switch node.Operator {
	case "and":
		// Short-circuit: the right side runs only if the left is truthy.
		if err := c.Compile(node.Left); err != nil {
			return err
		}
		jumpFalse1 := c.emit(code.OpJumpIfFalse, 9999)
		if err := c.Compile(node.Right); err != nil {
			return err
		}
		jumpFalse2 := c.emit(code.OpJumpIfFalse, 9999)
		c.emit(code.OpTrue)
		jumpEnd := c.emit(code.OpJump, 9999)
		falsePos := len(c.instructions)
		c.changeOperand(jumpFalse1, falsePos)
		c.changeOperand(jumpFalse2, falsePos)
		c.emit(code.OpFalse)
		c.changeOperand(jumpEnd, len(c.instructions))
		return nil

	case "or":
		// Short-circuit: the right side runs only if the left is falsy.
		// "jump if NOT x is false" == "jump if x is true".
		if err := c.Compile(node.Left); err != nil {
			return err
		}
		c.emit(code.OpNot)
		jumpTrue1 := c.emit(code.OpJumpIfFalse, 9999)
		if err := c.Compile(node.Right); err != nil {
			return err
		}
		c.emit(code.OpNot)
		jumpTrue2 := c.emit(code.OpJumpIfFalse, 9999)
		c.emit(code.OpFalse)
		jumpEnd := c.emit(code.OpJump, 9999)
		truePos := len(c.instructions)
		c.changeOperand(jumpTrue1, truePos)
		c.changeOperand(jumpTrue2, truePos)
		c.emit(code.OpTrue)
		c.changeOperand(jumpEnd, len(c.instructions))
		return nil
	}

	if err := c.Compile(node.Left); err != nil {
		return err
	}
	if err := c.Compile(node.Right); err != nil {
		return err
	}

	switch node.Operator {
	case "+":
		c.emit(code.OpAdd)
	case "-":
		c.emit(code.OpSub)
	case "*":
		c.emit(code.OpMul)
	case "/":
		c.emit(code.OpDiv)
	case "%":
		c.emit(code.OpMod)
	case "==":
		c.emit(code.OpEqual)
	case "!=":
		c.emit(code.OpEqual)
		c.emit(code.OpNot)
	case ">":
		c.emit(code.OpGreaterThan)
	case "<":
		c.emit(code.OpLessThan)
	case ">=": // a >= b  ==  not (a < b)
		c.emit(code.OpLessThan)
		c.emit(code.OpNot)
	case "<=": // a <= b  ==  not (a > b)
		c.emit(code.OpGreaterThan)
		c.emit(code.OpNot)
	default:
		return posErr(node.Token, "unknown operator: %s", node.Operator)
	}
	return nil
}

// compileBlock compiles statements in their own lexical scope. The scope is
// always popped, even on error, so the symbol table stays consistent.
func (c *Compiler) compileBlock(stmts []ast.Statement) error {
	c.symbolTable.EnterBlock()
	defer c.symbolTable.ExitBlock()
	for _, stmt := range stmts {
		if stmt != nil {
			if err := c.Compile(stmt); err != nil {
				return err
			}
		}
	}
	return nil
}

func (c *Compiler) loadSymbol(s Symbol) {
	if s.Scope == LocalScope {
		c.emit(code.OpGetLocal, s.Index)
	} else {
		c.emit(code.OpGetVar, s.Index)
	}
}

func (c *Compiler) storeSymbol(s Symbol) {
	if s.Scope == LocalScope {
		c.emit(code.OpSetLocal, s.Index)
	} else {
		c.emit(code.OpSetVar, s.Index)
	}
}

func (c *Compiler) clearSymbol(s Symbol) {
	if s.Scope == LocalScope {
		c.emit(code.OpClearLocal, s.Index)
	} else {
		c.emit(code.OpClearVar, s.Index)
	}
}

func (c *Compiler) addConstant(obj object.Object) int {
	c.state.Constants = append(c.state.Constants, obj)
	return len(c.state.Constants) - 1
}

// setLine records the source line that the next instructions come from.
func (c *Compiler) setLine(line int) {
	if line > 0 {
		c.curLine = line
	}
}

// checkOperands records an error instead of silently truncating a 16-bit operand.
func (c *Compiler) checkOperands(op code.Opcode, operands []int) {
	if c.err != nil {
		return
	}
	def := code.DefinitionOf(op)
	if def == nil {
		return
	}
	for i, o := range operands {
		if i < len(def.OperandWidths) && def.OperandWidths[i] == 2 && (o < 0 || o > code.MaxOperand) {
			c.err = fmt.Errorf("program too large: operand %d of %s does not fit in 16 bits (limit %d)", o, def.Name, code.MaxOperand)
			return
		}
	}
}

func (c *Compiler) emit(op code.Opcode, operands ...int) int {
	c.checkOperands(op, operands)
	ins := code.Make(op, operands...)
	pos := len(c.instructions)
	if c.curLine > 0 && (len(c.lines) == 0 || c.lines[len(c.lines)-1].Line != c.curLine) {
		c.lines = append(c.lines, code.LineEntry{Offset: pos, Line: c.curLine})
	}
	c.instructions = append(c.instructions, ins...)
	return pos
}

func (c *Compiler) changeOperand(opPos int, operand int) {
	op := code.Opcode(c.instructions[opPos])
	c.checkOperands(op, []int{operand})
	newInstruction := code.Make(op, operand)
	copy(c.instructions[opPos:], newInstruction)
}

func (c *Compiler) Bytecode() *code.Bytecode {
	return &code.Bytecode{
		Instructions: c.instructions,
		Constants:    c.state.Constants,
		VarNames:     c.state.Symbols.Names(),
		Functions:    c.state.Functions,
		Lines:        c.lines,
	}
}
