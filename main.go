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

	if len(parser.Errors) > 0 {
		fmt.Println("\n parser Errors Caught (Panic Mode Recovered):")
		for _, msg := range parser.Errors {
			fmt.Printf(" - %s\n", msg)
		}
	}

	fmt.Println("\n Generated AST Nodes:")
	for _, stmt := range program.Statements {
		switch node := stmt.(type) {
		case *VarDeclarationNode:
			fmt.Printf(" -> VarDeclaration: Token='%s', Name='%s'\n", node.TokenLiteral(), node.Name)
		case *LoopBlockNode:
			fmt.Printf(" -> LoopBlock: Token='%s'\n", node.TokenLiteral())
		default:
			fmt.Printf(" -> Unknown Node: %T\n", stmt)
		}
	}
}
