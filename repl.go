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
	fmt.Println("Type your Engo commands or type 'exit' to quit.")

	for {
		fmt.Print(PROMPT)
		scanned := scanner.Scan()
		if !scanned {
			if err := scanner.Err(); err != nil {
				fmt.Printf("Scanner Error: %s\n", err)
			}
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

		lexer := NewLexer(line)
		parser := NewParser(lexer)
		program := parser.ParseProgram()

		if len(parser.Errors) > 0 {
			for _, msg := range parser.Errors {
				fmt.Printf("Syntax Error: %s\n", msg)
			}
			continue
		}

		optimizer := NewOptimizer()
		optimizedProgram := optimizer.Optimize(program)

		err := compiler.Compile(optimizedProgram)
		if err != nil {
			fmt.Printf("Compiler Error: %s\n", err)
			continue
		}

		vm := NewVM(compiler.Bytecode())
		vm.globals = globals

		err = vm.Run()
		if err != nil {
			fmt.Printf("VM Execution Error: %s\n", err)
			continue
		}

		val := vm.InspectGlobal(0)
		if val != nil {
			fmt.Printf(" OK -> Register [0] = %s\n", val.Inspect())
		} else {
			fmt.Println("OK")
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Scanner Error: %s\n", err)
	}
}
