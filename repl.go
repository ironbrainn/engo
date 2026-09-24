package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const PROMPT = "engo>"

func StartREPL() {
	scanner := bufio.NewScanner(os.Stdin)

	compiler := NewCompiler()
	globals := make([]Object, 65536)

	fmt.Println("--- Engo Interactive REPL Console ---")
	fmt.Println("Type your Engo commands. Type 'exit' to quit.")

	for {
		fmt.Print(PROMPT)
		scanned := scanner.Scan()
		if !scanned {
			return
		}

		line := scanner.Text()
		if strings.TrimSpace(line) == "exit" {
			fmt.Println("Goodbye!")
			break
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
	}
}
