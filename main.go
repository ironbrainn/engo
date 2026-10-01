package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "repl" {
		StartInteractiveREPL()
		return
	}

	fileBytes, err := os.ReadFile("main.eng")
	if err != nil {
		fmt.Println("Error reading main.eng file:", err)
		return
	}

	input := string(fileBytes)
	fmt.Println("Executing File: main.eng")

	lexer := NewLexer(input)
	parser := NewParser(lexer)
	program := parser.ParseProgram()
	optimizer := NewOptimizer()
	optimizedProgram := optimizer.Optimize(program)

	compiler := NewCompiler()
	compiler.Compile(optimizedProgram)

	vm := NewVM(compiler.Bytecode())
	vm.Run()

	lastIndex := compiler.symbolTable.numDefinitions - 1
	if lastIndex >= 0 {
		val := vm.InspectGlobal(lastIndex)
		fmt.Printf("Result -> Register [%d] = %s\n", lastIndex, val.Inspect())
	}
}

func StartInteractiveREPL() {
	fmt.Println("REPL mode is not implemented yet.")
}
