// Command engo runs, tests-by-REPL and builds Engo programs.
package main

import (
	"fmt"
	"os"

	"engo/internal/lexer"
	"engo/internal/llvm"
	"engo/internal/optimizer"
	"engo/internal/parser"
	"engo/internal/pipeline"
	"engo/internal/repl"
)

const version = "0.2.0-dev"

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) > 0 {
		switch args[0] {
		case "repl":
			repl.Start(os.Stdin, os.Stdout)
			return 0
		case "run":
			return runFile(argOr(args, 1, "main.eng"))
		case "build":
			return buildNative(argOr(args, 1, "main.eng"))
		case "version":
			fmt.Println("engo", version)
			return 0
		}
	}

	fmt.Println("Usage:")
	fmt.Println("  engo repl            - Start the interactive shell")
	fmt.Println("  engo run [file.eng]  - Run a program (default: main.eng)")
	fmt.Println("  engo build [file]    - Compile to LLVM IR (experimental)")
	fmt.Println("  engo version         - Print the version")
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
	if err := pipeline.RunSource(string(src), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func buildNative(path string) int {
	src, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error reading", path+":", err)
		return 1
	}

	p := parser.New(lexer.New(string(src)))
	program := p.ParseProgram()
	if len(p.Errors) > 0 {
		fmt.Fprintln(os.Stderr, &pipeline.SyntaxErrors{Messages: p.Errors})
		return 1
	}

	program = optimizer.New().Optimize(program)

	if err := llvm.NewGenerator().GenerateIR(program, "output.ll"); err != nil {
		fmt.Fprintln(os.Stderr, "Failed to generate LLVM IR:", err)
		return 1
	}

	fmt.Println("Wrote LLVM IR to output.ll (experimental: supports only variables and whole-number math)")
	return 0
}
