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

	if len(parser.Errors) > 0 {
		fmt.Println("\nParser Errors (Panic Mode Recovered):")
		for _, msg := range parser.Errors {
			fmt.Printf(" - %s\n", msg)
		}
	}

	optimizer := NewOptimizer()
	optimizedProgram := optimizer.Optimize(program)

	env := NewEnvironment()
	Eval(optimizedProgram, env)

	fmt.Println("\nOptimized Memory State:")
	if val, ok := env.Get("score"); ok {
		fmt.Printf(" -> score = %s (Type: %s)\n", val.Inspect(), val.Type())
	}
}
