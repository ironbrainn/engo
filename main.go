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
	fmt.Println("--- Phase 6: Advanced VM Internals & Call Stack Memory ---")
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

	vm := NewVM(compiler.Bytecode())
	err = vm.Run()
	if err != nil {
		fmt.Printf("VM Execution Error: %s\n", err)
		return
	}

	fmt.Println("\n Virtual Machine Register Satate:")
	val := vm.InspectGlobal(0)
	if val != nil {
		fmt.Printf("-> Register [0] (score) = %s (Type: %s)\n", val.Inspect(), val.Type())
	}

	sweptObjects := vm.RunGC()
	fmt.Printf("\n Garbage Collector Execution:\n")
	fmt.Printf(" -> Swept %d unreachable objects(s) from memory heap.\n", sweptObjects)
}
