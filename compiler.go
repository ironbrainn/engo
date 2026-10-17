package main

import (
	"fmt"
)

type Bytecode struct {
	Instructions Instruction
	Constants    []Object
}

type Compiler struct {
	instructions Instruction
	constants    []Object
	symbolTable  *SymbolTable
	err          error // first limit error (operand too large); reported by Compile(*Program)
}

func NewCompiler() *Compiler {
	return NewCompilerWithState(NewSymbolTable(), []Object{})
}

// NewCompilerWithState lets the REPL carry symbols and constants across lines.
func NewCompilerWithState(symbolTable *SymbolTable, constants []Object) *Compiler {
	return &Compiler{
		instructions: Instruction{},
		constants:    constants,
		symbolTable:  symbolTable,
	}
}

func posErr(tok Token, format string, args ...interface{}) error {
	return fmt.Errorf("line %d:%d: %s", tok.Line, tok.Col, fmt.Sprintf(format, args...))
}

func (c *Compiler) Compile(node Node) error {
	switch node := node.(type) {
	case *Program:
		for _, stmt := range node.Statements {
			if stmt != nil {
				if err := c.Compile(stmt); err != nil {
					return err
				}
			}
		}
		return c.err

	case *VarDeclarationNode:
		if c.symbolTable.IsDeclaredInCurrentScope(node.Name) {
			return posErr(node.Token, "'%s' already exists; to change it write: %s is now <value>.", node.Name, node.Name)
		}

		// Compile the value BEFORE defining the name, so a variable can't
		// read itself in its own initializer.
		if node.Value != nil {
			if err := c.Compile(node.Value); err != nil {
				return err
			}
		} else {
			c.emit(OpConstant, c.addConstant(&Null{}))
		}

		symbol := c.symbolTable.Define(node.Name)
		c.emit(OpSetVar, symbol.Index)

	case *AssignStatement:
		if err := c.Compile(node.Value); err != nil {
			return err
		}
		symbol, ok := c.symbolTable.Resolve(node.Name)
		if !ok {
			return posErr(node.Token, "undefined variable '%s'; create it first with: create variable %s.", node.Name, node.Name)
		}
		c.emit(OpSetVar, symbol.Index)

	case *ShowStatement:
		if err := c.Compile(node.Value); err != nil {
			return err
		}
		c.emit(OpPrint)

	case *InfixExpression:
		if err := c.Compile(node.Left); err != nil {
			return err
		}
		if err := c.Compile(node.Right); err != nil {
			return err
		}

		switch node.Operator {
		case "plus", "added with", "+":
			c.emit(OpAdd)
		case "minus", "subtracted by", "-":
			c.emit(OpSub)
		case "times", "multiplied by", "*":
			c.emit(OpMul)
		case "divided by", "/":
			c.emit(OpDiv)
		case "is equal to", "equals", "=":
			c.emit(OpEqual)
		case "is greater than", ">":
			c.emit(OpGreaterThan)
		case "is less than", "<":
			c.emit(OpLessThan)
		default:
			return posErr(node.Token, "unknown operator: %s", node.Operator)
		}

	case *Identifier:
		symbol, ok := c.symbolTable.Resolve(node.Value)
		if !ok {
			return posErr(node.Token, "undefined variable '%s'", node.Value)
		}
		c.emit(OpGetVar, symbol.Index)

	case *IntegerLiteral:
		c.emit(OpConstant, c.addConstant(&Integer{Value: node.Value}))

	case *StringLiteral:
		c.emit(OpConstant, c.addConstant(&String{Value: node.Value}))

	case *IfConditionNode:
		if err := c.Compile(node.Condition); err != nil {
			return err
		}
		jumpIfFalsePos := c.emit(OpJumpIfFalse, 9999)
		if err := c.compileBlock(node.Consequent); err != nil {
			return err
		}
		c.changeOperand(jumpIfFalsePos, len(c.instructions))

	case *LoopBlockNode:
		startingPos := len(c.instructions)
		if err := c.Compile(node.Condition); err != nil {
			return err
		}
		if node.Until {
			// "repeat until X" keeps looping while X is NOT true.
			c.emit(OpNot)
		}
		jumpIfFalsePos := c.emit(OpJumpIfFalse, 9999)
		if err := c.compileBlock(node.Body); err != nil {
			return err
		}
		c.emit(OpJump, startingPos)
		c.changeOperand(jumpIfFalsePos, len(c.instructions))
	}
	return nil
}

// compileBlock compiles statements in their own lexical scope. The scope is
// always popped, even on error, so the REPL's symbol table stays consistent.
func (c *Compiler) compileBlock(stmts []Statement) error {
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

func (c *Compiler) addConstant(obj Object) int {
	c.constants = append(c.constants, obj)
	return len(c.constants) - 1
}

// checkOperands records an error instead of silently truncating a 16-bit operand.
func (c *Compiler) checkOperands(op Opcode, operands []int) {
	if c.err != nil {
		return
	}
	def, ok := definitions[op]
	if !ok {
		return
	}
	for i, o := range operands {
		if i < len(def.OperandWidths) && def.OperandWidths[i] == 2 && (o < 0 || o > 0xFFFF) {
			c.err = fmt.Errorf("program too large: operand %d of %s does not fit in 16 bits (limit 65535)", o, def.Name)
			return
		}
	}
}

func (c *Compiler) emit(op Opcode, operands ...int) int {
	c.checkOperands(op, operands)
	ins := Make(op, operands...)
	pos := len(c.instructions)
	c.instructions = append(c.instructions, ins...)
	return pos
}

func (c *Compiler) changeOperand(opPos int, operand int) {
	op := Opcode(c.instructions[opPos])
	c.checkOperands(op, []int{operand})
	newInstruction := Make(op, operand)

	for i := 0; i < len(newInstruction); i++ {
		c.instructions[opPos+i] = newInstruction[i]
	}
}

func (c *Compiler) Bytecode() *Bytecode {
	return &Bytecode{
		Instructions: c.instructions,
		Constants:    c.constants,
	}
}
