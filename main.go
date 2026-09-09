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
	fmt.Println("--- Phase 2: AST & Panic Mode Recovery Test ---")
	fmt.Printf("Raw Code:\n%s\n", input)

	lexer := NewLexer(input)
	parser := NewParser(lexer)
	program := parser.ParseProgram()

	for {
		tok := lexer.NextToken()
		fmt.Printf("{Type: %-15s Literal: '%s'}\n", tok.Type, tok.Literal)
		if tok.Type == EOF {
			break
		}
	}
}
