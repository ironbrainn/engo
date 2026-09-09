package main

import (
	"fmt"
	"os"
)

func main() {
	// main.eng file ko read karein
	fileBytes, err := os.ReadFile("main.eng")
	if err != nil {
		fmt.Println("Error reading main.eng file:", err)
		return
	}

	input := string(fileBytes)
	fmt.Println("--- 🔍 Phase 1: Lexical Analysis Test ---")
	fmt.Printf("Raw Code:\n%s\n", input)
	fmt.Println("\nGenerated Tokens:")

	// Naya Lexer initialize karein
	lexer := NewLexer(input)

	// Jab tak file khatam (EOF) na ho, tokens nikalte rahein
	for {
		tok := lexer.NextToken()
		fmt.Printf("{Type: %-15s Literal: '%s'}\n", tok.Type, tok.Literal)
		if tok.Type == EOF {
			break
		}
	}
	fmt.Println("-----------------------------------------")
}
