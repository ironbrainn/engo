package main

import (
	"bufio"
	"fmt"
	"os"
)

const PROMPT = "engo>"

func StartREPL() {
	scanner := bufio.NewScanner(os.Stdin)

	compiler := NewCompiler()
	globals := make([]Object, 65536)

	fmt.Println("--- Engo Interactive REPL Console ---")
	fmt.Println("Type your Engo commands. Type 'exit' to quit.")
}
