package main

import (
	"fmt"
	"os"
)

func main() {
	fileBytes, err := os.ReadFile("main.eng")
	if err != nil {
		fmt.Println("Error reading main.eng file:", err)
		return
	}

	input := string(fileBytes)
	fmt.Println("--- Phase 5: Virtual Machine & Bytecode Engine Test ---")
	fmt.Printf("Raw Code:\n%s\n", input)

	lexer := NewLexer(input)
	parser := NewParser(lexer)
	program := parser.ParseProgram()

	optimizer := NewOptimizer()
	optimizedProgram := optimizer.Optimize(program)

	compiler := NewCompiler()
	err = compiler.Compile(optimizedProgram)
	if err != nil {
		fmt.Printf("Compiler Error: %s\n", err)
		return
	}

	bytecode := compiler.Bytecode()

	vm := NewVM(bytecode)
	err = vm.Run()
	if err != nil {
		fmt.Printf("VM Execution Error: %s\n", err)
		return
	}

	fmt.Println("\n⚡ Virtual Machine Memory Registers:")
	val := vm.InspectGlobal(0)
	if val != nil {
		fmt.Printf(" -> Register [0] (score) = %s (Type: %s)\n", val.Inspect(), val.Type())
	}
}
