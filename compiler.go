package main

type Bytecode struct {
	Instructions Instruction
	Constants    []Object
}

type Compiler struct {
	instructions Instruction
	constants    []Object
	symbolTable  *SymbolTable
}

func NewCompiler() *Compiler {
	return &Compiler{
		instructions: Instruction{},
		constants:    []Object{},
		symbolTable:  NewSymbolTable(),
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
		constIndex := c.addConstant(&Integer{Value: 0})
		c.emit(OpConstant, constIndex)
		c.emit(OpSetVar, symbol.Index)
	}
	return nil
}

func (c *Compiler) addConstant(obj Object) int {
	c.constants = append(c.constants, obj)
	return len(c.constants) - 1
}

func (c *Compiler) emit(op Opcode, operands ...int) int {
	ins := append([]byte{byte(op)}, byte(operands[0]))
	pos := len(c.instructions)
	c.instructions = append(c.instructions, ins...)
	return pos
}

func (c *Compiler) Bytecode() *Bytecode {
	return &Bytecode{
		Instructions: c.instructions,
		Constants:    c.constants,
	}
}
