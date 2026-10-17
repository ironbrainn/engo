// Package compiler turns an AST into bytecode.
package compiler

import (
	"fmt"

	"engo/internal/ast"
	"engo/internal/code"
	"engo/internal/object"
	"engo/internal/token"
)

type Compiler struct {
	instructions code.Instruction
	constants    []object.Object
	symbolTable  *SymbolTable
	err          error // first limit error (operand too large); reported by Compile(*Program)
}

func New() *Compiler {
	return NewWithState(NewSymbolTable(), []object.Object{})
}

// NewWithState lets the REPL carry symbols and constants across lines.
func NewWithState(symbolTable *SymbolTable, constants []object.Object) *Compiler {
	return &Compiler{
		instructions: code.Instruction{},
		constants:    constants,
		symbolTable:  symbolTable,
	}
}

func posErr(tok token.Token, format string, args ...interface{}) error {
	return fmt.Errorf("line %d:%d: %s", tok.Line, tok.Col, fmt.Sprintf(format, args...))
}

func (c *Compiler) Compile(node ast.Node) error {
	switch node := node.(type) {
	case *ast.Program:
		for _, stmt := range node.Statements {
			if stmt != nil {
				if err := c.Compile(stmt); err != nil {
					return err
				}
			}
		}
		return c.err

	case *ast.VarDeclarationNode:
		if c.symbolTable.IsDeclaredInCurrentScope(node.Name) {
			return posErr(node.Token, "'%s' already exists; to change it write: %s is now <value>.", node.Name, node.Name)
		}

		// Compile the value BEFORE defining the name, so a variable can't
		// read itself in its own initializer.
		if node.Value != nil {
			if err := c.Compile(node.Value); err != nil {
				return err
			}
			symbol := c.symbolTable.Define(node.Name)
			c.emit(code.OpSetVar, symbol.Index)
		} else {
			// Declared but unassigned: reading it is an error until it is
			// given a value. Clearing the slot makes loops start fresh.
			symbol := c.symbolTable.Define(node.Name)
			c.emit(code.OpClearVar, symbol.Index)
		}

	case *ast.AssignStatement:
		if err := c.Compile(node.Value); err != nil {
			return err
		}
		symbol, ok := c.symbolTable.Resolve(node.Name)
		if !ok {
			return posErr(node.Token, "undefined variable '%s'; create it first with: create variable %s.", node.Name, node.Name)
		}
		c.emit(code.OpSetVar, symbol.Index)

	case *ast.ShowStatement:
		if err := c.Compile(node.Value); err != nil {
			return err
		}
		c.emit(code.OpPrint)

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

	case *ast.Identifier:
		symbol, ok := c.symbolTable.Resolve(node.Value)
		if !ok {
			return posErr(node.Token, "undefined variable '%s'", node.Value)
		}
		c.emit(code.OpGetVar, symbol.Index)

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
		c.emit(code.OpJump, startingPos)
		c.changeOperand(jumpIfFalsePos, len(c.instructions))
	}
	return nil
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
// always popped, even on error, so the REPL's symbol table stays consistent.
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

func (c *Compiler) addConstant(obj object.Object) int {
	c.constants = append(c.constants, obj)
	return len(c.constants) - 1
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
		Constants:    c.constants,
		VarNames:     c.symbolTable.Names(),
	}
}
