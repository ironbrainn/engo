package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"engo/internal/lexer"
	"engo/internal/llvm"
	"engo/internal/optimizer"
	"engo/internal/parser"
	"engo/internal/pipeline"
	"engo/internal/repl"
)

const version = "0.4.0-dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		switch args[0] {
		case "repl":
			repl.Start(stdin, stdout)
			return 0
		case "run":
			return runFile(argOr(args, 1, "main.eng"), stdin, stdout, stderr)
		case "build":
			return buildNative(argOr(args, 1, "main.eng"), stdout, stderr)
		case "version":
			fmt.Fprintln(stdout, "engo", version)
			return 0
		}
	}

	fmt.Fprintln(stdout, "Usage:")
	fmt.Fprintln(stdout, "  engo repl            - Start the interactive shell")
	fmt.Fprintln(stdout, "  engo run [file.eng]  - Run a program (default: main.eng)")
	fmt.Fprintln(stdout, "  engo build [file]    - Compile to LLVM IR (experimental)")
	fmt.Fprintln(stdout, "  engo version         - Print the version")
	return 2
}

func argOr(args []string, i int, def string) string {
	if len(args) > i {
		return args[i]
	}
	return def
}

func runFile(path string, stdin io.Reader, stdout, stderr io.Writer) int {
	src, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(stderr, "Error reading", path+":", err)
		return 1
	}
	if err := pipeline.RunSourceWithOptions(string(src), filepath.Dir(path), stdin, stdout, 0); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func buildNative(path string, stdout, stderr io.Writer) int {
	src, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(stderr, "Error reading", path+":", err)
		return 1
	}

	p := parser.New(lexer.New(string(src)))
	program := p.ParseProgram()
	if len(p.Errors) > 0 {
		fmt.Fprintln(stderr, &pipeline.SyntaxErrors{Messages: p.Errors})
		return 1
	}

	program = optimizer.New().Optimize(program)

	if err := llvm.NewGenerator().GenerateIR(program, "output.ll"); err != nil {
		fmt.Fprintln(stderr, "Failed to generate LLVM IR:", err)
		return 1
	}

	fmt.Fprintln(stdout, "Wrote LLVM IR to output.ll (experimental: supports only variables and whole-number math)")
	return 0
}
