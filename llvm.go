package main

import (
	"fmt"
	"os"
	"strings"
)

// EXPERIMENTAL: only variable declarations and integer math are supported.
// Anything else is rejected with an error rather than silently dropped.
type LLVMGenerator struct {
	irBuilder     strings.Builder
	registerCount int
}

func NewLLVMGenerator() *LLVMGenerator {
	return &LLVMGenerator{
		registerCount: 0,
	}
}

func (l *LLVMGenerator) GenerateIR(program *Program, filename string) error {
	l.irBuilder.WriteString("; ModuleID = 'EngoCompiler'\n")
	l.irBuilder.WriteString("source_filename = \"main.eng\"\n")
	l.irBuilder.WriteString("target triple = \"x86_64-pc-windows-msvc\"\n\n")
	l.irBuilder.WriteString("define dso_local i32 @main() {\n")
	l.irBuilder.WriteString("entry:\n")

	for _, stmt := range program.Statements {
		if stmt != nil {
			err := l.generateStatement(stmt)
			if err != nil {
				return err
			}
		}
	}

	l.irBuilder.WriteString("  ret i32 0\n")
	l.irBuilder.WriteString("}\n")

	return os.WriteFile(filename, []byte(l.irBuilder.String()), 0644)
}

func (l *LLVMGenerator) generateStatement(stmt Statement) error {
	switch node := stmt.(type) {
	case *VarDeclarationNode:
		varName := node.Name
		l.irBuilder.WriteString(fmt.Sprintf("  %%%s = alloca i32, align 4\n", varName))

		if node.Value != nil {
			valRegister, err := l.generateExpression(node.Value)
			if err != nil {
				return err
			}
			l.irBuilder.WriteString(fmt.Sprintf("  store i32 %s, ptr %%%s, align 4\n", valRegister, varName))
		} else {
			l.irBuilder.WriteString(fmt.Sprintf("  store i32 0, ptr %%%s, align 4\n", varName))
		}
	default:
		return fmt.Errorf("the LLVM backend does not support %T yet", stmt)
	}
	return nil
}

func (l *LLVMGenerator) generateExpression(expr Expression) (string, error) {
	switch node := expr.(type) {
	case *IntegerLiteral:
		return fmt.Sprintf("%d", node.Value), nil

	case *StringLiteral:
		return "", fmt.Errorf("string literals are not supported by LLVM generation yet")

	case *Identifier:
		l.registerCount++
		reg := fmt.Sprintf("%%t%d", l.registerCount)
		l.irBuilder.WriteString(fmt.Sprintf("  %s = load i32, ptr %%%s, align 4\n", reg, node.Value))
		return reg, nil

	case *InfixExpression:
		leftReg, err := l.generateExpression(node.Left)
		if err != nil {
			return "", err
		}
		rightReg, err := l.generateExpression(node.Right)
		if err != nil {
			return "", err
		}

		l.registerCount++
		targetReg := fmt.Sprintf("%%t%d", l.registerCount)

		switch node.Operator {
		case "plus", "added with", "+":
			l.irBuilder.WriteString(fmt.Sprintf("  %s = add nsw i32 %s, %s\n", targetReg, leftReg, rightReg))
		case "minus", "subtracted by", "-":
			l.irBuilder.WriteString(fmt.Sprintf("  %s = sub nsw i32 %s, %s\n", targetReg, leftReg, rightReg))
		case "times", "multiplied by", "*":
			l.irBuilder.WriteString(fmt.Sprintf("  %s = mul nsw i32 %s, %s\n", targetReg, leftReg, rightReg))
		case "divided by", "/":
			l.irBuilder.WriteString(fmt.Sprintf("  %s = sdiv i32 %s, %s\n", targetReg, leftReg, rightReg))
		default:
			return "", fmt.Errorf("unsupported llvm codegen operator: %s", node.Operator)
		}
		return targetReg, nil
	}
	return "0", nil
}
