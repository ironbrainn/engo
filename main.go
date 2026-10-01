package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) > 1 {
		command := os.Args[1]

		if command == "repl" {
			StartREPL()
			return
		}

		if command == "build" {
			buildNative()
			return
		}
	}

	fmt.Println("Usage:")
	fmt.Println("  go run . repl   - Start the interactive shell")
	fmt.Println("  go run . build  - Compile main.eng to LLVM IR")
}

func buildNative() {
	fileBytes, err := os.ReadFile("main.eng")
	if err != nil {
		fmt.Println("Error reading main.eng:", err)
		return
	}

	fmt.Println("--- Phase 8: Native LLVM IR Compilation ---")

	lexer := NewLexer(string(fileBytes))
	parser := NewParser(lexer)
	program := parser.ParseProgram()

	if len(parser.Errors) > 0 {
		fmt.Println("Syntax Errors found. Aborting build.")
		return
	}

	optimizer := NewOptimizer()
	optimizedProgram := optimizer.Optimize(program)

	llvmGen := NewLLVMGenerator()
	err = llvmGen.GenerateIR(optimizedProgram, "output.ll")
	if err != nil {
		fmt.Println("Failed to generate LLVM IR:", err)
		return
	}

	fmt.Println("Successfully compiled to Native LLVM IR!")
	fmt.Println("Output file: output.ll")
}
