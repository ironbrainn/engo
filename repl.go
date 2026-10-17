package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const PROMPT = "engo> "
const CONTINUE_PROMPT = "  ... "

func StartREPL() {
	scanner := bufio.NewScanner(os.Stdin)
	constants := []Object{}
	symbolTable := NewSymbolTable()
	vm := NewVM(&Bytecode{Instructions: Instruction{}, Constants: constants})

	fmt.Println("--- Engo Interactive REPL Console ---")
	fmt.Println("Type Engo statements, or 'exit' to quit.")
	fmt.Println("Blocks may span several lines; type 'cancel' to discard an unfinished block.")

	var buf strings.Builder
	for {
		if buf.Len() == 0 {
			fmt.Print(PROMPT)
		} else {
			fmt.Print(CONTINUE_PROMPT)
		}

		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Printf("Scanner Execution Error: %s\n", err)
			}
			return
		}

		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		if buf.Len() == 0 {
			if trimmed == "exit" {
				fmt.Println("Goodbye!")
				return
			}
			if trimmed == "" {
				continue
			}
		} else if trimmed == "cancel" {
			buf.Reset()
			continue
		}

		buf.WriteString(line)
		buf.WriteByte('\n')

		parser := NewParser(NewLexer(buf.String()))
		program := parser.ParseProgram()

		if parser.Incomplete {
			continue // unfinished block: read another line
		}
		buf.Reset()

		if len(parser.Errors) > 0 {
			for _, msg := range parser.Errors {
				fmt.Printf("Syntax Error: %s\n", msg)
			}
			continue
		}

		program = NewOptimizer().Optimize(program)

		compiler := NewCompilerWithState(symbolTable, constants)
		if err := compiler.Compile(program); err != nil {
			fmt.Printf("Compile Error: %s\n", err)
			continue
		}

		bytecode := compiler.Bytecode()
		constants = bytecode.Constants

		vm.LoadProgram(bytecode)
		if err := vm.Run(); err != nil {
			fmt.Printf("%s\n", err)
		}
	}
}
