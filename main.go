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
	fmt.Println("--- Phase 4: AST Optimization Pipeline Test ---")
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

	// Initialize Environment Memory & Execute Evaluator
	env := NewEnvironment()
	Eval(program, env)

	// Inspect Evaluated Variables in Memory
	fmt.Println("\nMemory State (Environment):")
	if val, ok := env.Get("score"); ok {
		fmt.Printf(" -> score = %s (Type: %s)\n", val.Inspect(), val.Type())
	} else {
		fmt.Println(" -> Variable 'score' not found in memory.")
	}
}
