package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const PROMPT = "engo> "

func StartREPL() {
	scanner := bufio.NewScanner(os.Stdin)
	constants := []Object{}
	symbolTable := NewSymbolTable()
	globals := make([]Object, 65536)

	dummyBytecode := &Bytecode{Instructions: Instruction{}, Constants: []Object{}}
	vm := NewVM(dummyBytecode)
	vm.globals = globals

	fmt.Println("--- Engo Interactive REPL Console ---")
	fmt.Println("Type your Engo commands or type 'exit' to quit.")

	for {
		fmt.Print(PROMPT)
		scanned := scanner.Scan()
		if !scanned {
			if err := scanner.Err(); err != nil {
				fmt.Printf("Scanner Execution Error: %s\n", err)
			}
			return
		}

		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		if trimmed == "exit" {
			fmt.Println("Goodbye!")
			break
		}
		if trimmed == "" {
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

		compiler := &Compiler{
			instructions: Instruction{},
			constants:    constants,
			symbolTable:  symbolTable,
		}

		err := compiler.Compile(optimizedProgram)
		if err != nil {
			fmt.Printf("Compiler Processing Error: %s\n", err)
			continue
		}

		bytecode := compiler.Bytecode()
		constants = bytecode.Constants

		vm.constants = bytecode.Constants

		newFrame := NewFrame(bytecode.Instructions, 0)
		vm.frames[0] = newFrame
		vm.framesIndex = 1

		err = vm.Run()
		if err != nil {
			fmt.Printf("VM Execution Error: %s\n", err)
			continue
		}

		lastIndex := symbolTable.numDefinitions - 1
		if lastIndex >= 0 {
			val := vm.InspectGlobal(lastIndex)
			if val != nil {
				fmt.Printf(" OK -> Register [%d] = %s\n", lastIndex, val.Inspect())
			} else {
				fmt.Println(" OK")
			}
		} else {
			fmt.Println(" OK")
		}
	}
}
