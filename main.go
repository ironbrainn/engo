package main

import (
	"fmt"
	"os"
)

func main() {
	// Agar command mein "repl" pass kiya gaya hai, toh REPL mode start karein
	if len(os.Args) > 1 && os.Args[1] == "repl" {
		StartREPL()
		return
	}

	// Default behavior: File execution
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

	val := vm.InspectGlobal(0)
	if val != nil {
		fmt.Printf("Result -> Register [0] = %s\n", val.Inspect())
	}
}
