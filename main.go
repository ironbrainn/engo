package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const REPL_PROMPT = "engo> "

func StartInteractiveREPL() {
	scanner := bufio.NewScanner(os.Stdin)

	compiler := NewCompiler()
	globals := make([]Object, 65536)

	fmt.Println("--- Engo Interactive REPL Console ---")
	fmt.Println("Type your English commands. Type 'exit' to quit.")

	for {
		fmt.Print(REPL_PROMPT)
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

		lastIndex := compiler.symbolTable.numDefinitions - 1
		if lastIndex >= 0 {
			val := vm.InspectGlobal(lastIndex)
			fmt.Printf("OK -> Register [%d] = %s\n", lastIndex, val.Inspect())
		} else {
			fmt.Println("OK")
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Scanner Error: %s\n", err)
	}
}
