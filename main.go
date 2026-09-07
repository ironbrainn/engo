package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Token struct {
	Type  string
	Value string
}

func main() {
	fmt.Println("Engo Compiler Started...")

	file, err := os.Open("main.eng")
	if err != nil {
		fmt.Println("Error: Could not find main.eng file.")
		return
	}
	defer file.Close()

	var tokens []Token
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == " " {
			continue
		}

		if strings.HasPrefix(line, "Task:") {
			value := strings.TrimSpace(strings.TrimPrefix(line, "Task:"))
			tokens = append(tokens, Token{Type: "TASK_DECLARATION", Value: value})
		} else if strings.HasPrefix(line, "Reason:") {
			value := strings.TrimSpace(strings.TrimPrefix(line, "Reason:"))
			tokens = append(tokens, Token{Type: "CONTEXT_MEMORY", Value: value})
		} else if strings.HasPrefix(line, "Set") {
			tokens = append(tokens, Token{Type: "VARIABLE_ASSIGNMENT", Value: line})
		} else {
			tokens = append(tokens, Token{Type: "UNKNOWN", Value: line})
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	fmt.Println("Compiler read the file and generated these tokens:")
	for _, token := range tokens {
		fmt.Printf("[%s] -> %s\n", token.Type, token.Value)
	}
}
