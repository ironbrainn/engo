package main

import (
	"fmt"
)

type Bytecode struct {
	Instructions Instruction
	Constants    []Object
}

type EmittedInstruction struct {
	Opcode   Opcode
	Position int
}

type Compiler struct {
	instructions        Instruction
	constants           []Object
	symbolTable         *SymbolTable
	lastInstruction     EmittedInstruction
	previousInstruction EmittedInstruction
}

func NewCompiler() *Compiler {
	return &Compiler{
		instructions:        Instruction{},
		constants:           []Object{},
		symbolTable:         NewSymbolTable(),
		lastInstruction:     EmittedInstruction{},
		previousInstruction: EmittedInstruction{},
	}
}

func (c *Compiler) Compile(node Node) error {
	switch node := node.(type) {
	case *Program:
		for _, stmt := range node.Statements {
			if stmt != nil {
				err := c.Compile(stmt)
				if err != nil {
					return err
				}
			}
		}

	case *VarDeclarationNode:
		symbol := c.symbolTable.Define(node.Name)

		if node.Value != nil {
			err := c.Compile(node.Value)
			if err != nil {
				return err
			}
		} else {
			constIndex := c.addConstant(&Null{})
			c.emit(OpConstant, constIndex)
		}

		c.emit(OpSetVar, symbol.Index)

	case *InfixExpression:
		err := c.Compile(node.Left)
		if err != nil {
			return err
		}
		err = c.Compile(node.Right)
		if err != nil {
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
			return fmt.Errorf("unknown operator expression: %s", node.Operator)
		}

	case *Identifier:
		symbol, ok := c.symbolTable.Resolve(node.Value)
		if !ok {
			return fmt.Errorf("undefined variable identifier: %s", node.Value)
		}
		c.emit(OpGetVar, symbol.Index)

	case *IntegerLiteral:
		integer := &Integer{Value: node.Value}
		c.emit(OpConstant, c.addConstant(integer))

	case *StringLiteral:
		str := &String{Value: node.Value}
		c.emit(OpConstant, c.addConstant(str))

	case *IfConditionNode:
		err := c.Compile(node.Condition)
		if err != nil {
			return err
		}
		jumpIfFalsePos := c.emit(OpJumpIfFalse, 9999)
		for _, stmt := range node.Consequent {
			err := c.Compile(stmt)
			if err != nil {
				return err
			}
		}
		if c.lastInstruction.Opcode == OpConstant {
			c.emit(OpPop)
		}
		afterConsequentPos := len(c.instructions)
		c.changeOperand(jumpIfFalsePos, afterConsequentPos)

	case *LoopBlockNode:
		startingPos := len(c.instructions)
		err := c.Compile(node.Condition)
		if err != nil {
			return err
		}
		jumpIfFalsePos := c.emit(OpJumpIfFalse, 9999)
		for _, stmt := range node.Body {
			err := c.Compile(stmt)
			if err != nil {
				return err
			}
		}
		c.emit(OpJump, startingPos)
		afterBodyPos := len(c.instructions)
		c.changeOperand(jumpIfFalsePos, afterBodyPos)
	}
	return nil
}

func (c *Compiler) addConstant(obj Object) int {
	c.constants = append(c.constants, obj)
	return len(c.constants) - 1
}

func (c *Compiler) emit(op Opcode, operands ...int) int {
	ins := Make(op, operands...)
	pos := len(c.instructions)
	c.instructions = append(c.instructions, ins...)

	c.previousInstruction = c.lastInstruction
	c.lastInstruction = EmittedInstruction{Opcode: op, Position: pos}

	return pos
}

func (c *Compiler) changeOperand(opPos int, operand int) {
	op := Opcode(c.instructions[opPos])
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
