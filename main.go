package main

import (
	"fmt"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) > 0 {
		switch args[0] {
		case "repl":
			StartREPL()
			return 0
		case "run":
			return runFile(argOr(args, 1, "main.eng"))
		case "build":
			return buildNative(argOr(args, 1, "main.eng"))
		}
	}

	fmt.Println("Usage:")
	fmt.Println("  go run . repl            - Start the interactive shell")
	fmt.Println("  go run . run [file.eng]  - Run a program (default: main.eng)")
	fmt.Println("  go run . build [file]    - Compile to LLVM IR (experimental)")
	return 2
}

func argOr(args []string, i int, def string) string {
	if len(args) > i {
		return args[i]
	}
	return def
}

func runFile(path string) int {
	src, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error reading", path+":", err)
		return 1
	}
	if err := RunSource(string(src), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func buildNative(path string) int {
	fileBytes, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error reading", path+":", err)
		return 1
	}

	parser := NewParser(NewLexer(string(fileBytes)))
	program := parser.ParseProgram()
	if len(parser.Errors) > 0 {
		fmt.Fprintln(os.Stderr, &SyntaxErrors{Messages: parser.Errors})
		return 1
	}

	optimizedProgram := NewOptimizer().Optimize(program)

	llvmGen := NewLLVMGenerator()
	if err := llvmGen.GenerateIR(optimizedProgram, "output.ll"); err != nil {
		fmt.Fprintln(os.Stderr, "Failed to generate LLVM IR:", err)
		return 1
	}

	fmt.Println("Wrote LLVM IR to output.ll (experimental: supports only variables and integer math)")
	return 0
}
