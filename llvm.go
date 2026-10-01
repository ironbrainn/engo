package main

import (
	"fmt"
	"os"
	"strings"
)

type LLVMGenerator struct {
	irBuilder strings.Builder
}

func NewLLVMGenerator() *LLVMGenerator {
	return &LLVMGenerator{}
}

func (l *LLVMGenerator) GenerateIR(program *Program, filename string) error {
	l.irBuilder.WriteString("; ModuleID = 'EngoCompiler'\n")
	l.irBuilder.WriteString("source_filename = \"main.eng\"\n")
	l.irBuilder.WriteString("target triple = \"x86_64-pc-windows-msvc\"\n\n")

	l.irBuilder.WriteString("define dso_local i32 @main() {\n")
	l.irBuilder.WriteString("entry:\n")

	for _, stmt := range program.Statements {
		if stmt != nil {
			l.generateStatement(stmt)
		}
	}

	l.irBuilder.WriteString("  ret i32 0\n")
	l.irBuilder.WriteString("}\n")

	return os.WriteFile(filename, []byte(l.irBuilder.String()), 0644)
}

func (l *LLVMGenerator) generateStatement(stmt Statement) {
	switch node := stmt.(type) {
	case *VarDeclarationNode:
		varName := node.Name
		l.irBuilder.WriteString(fmt.Sprintf("  %%%s = alloca i32, align 4\n", varName))
		l.irBuilder.WriteString(fmt.Sprintf("  store i32 0, ptr %%%s, align 4\n", varName))
	}
}
