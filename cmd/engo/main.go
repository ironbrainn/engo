package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"engo/internal/lexer"
	"engo/internal/llvm"
	"engo/internal/optimizer"
	"engo/internal/parser"
	"engo/internal/pipeline"
	"engo/internal/repl"
	"engo/internal/vm"
)

const version = "0.5.0-dev"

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
			path, limits, err := parseRunArgs(args[1:])
			if err != nil {
				fmt.Fprintln(stderr, err)
				return 2
			}
			return runFile(path, limits, stdin, stdout, stderr)
		case "build":
			return buildNative(argOr(args, 1, "main.eng"), stdout, stderr)
		case "version":
			fmt.Fprintln(stdout, "engo", version)
			return 0
		}
	}

	fmt.Fprintln(stdout, "Usage:")
	fmt.Fprintln(stdout, "  engo repl            - Start the interactive shell")
	fmt.Fprintln(stdout, "  engo run [flags] [file.eng] - Run a program (default: main.eng)")
	fmt.Fprintln(stdout, "    --max-steps N        Stop after N VM steps")
	fmt.Fprintln(stdout, "    --timeout DURATION   Stop after duration (e.g. 500ms, 2s)")
	fmt.Fprintln(stdout, "    --max-collection N   Cap list and map size to N items")
	fmt.Fprintln(stdout, "  engo build [file]    - Compile to LLVM IR (experimental)")
	fmt.Fprintln(stdout, "  engo version         - Print the version")
	return 2
}

func parseRunArgs(args []string) (string, vm.Limits, error) {
	var limits vm.Limits
	path := "main.eng"
	pathSet := false

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--max-steps":
			if i+1 >= len(args) {
				return "", limits, fmt.Errorf("--max-steps requires a number")
			}
			i++
			n, err := strconv.ParseInt(args[i], 10, 64)
			if err != nil || n < 0 {
				return "", limits, fmt.Errorf("invalid --max-steps value: %q", args[i])
			}
			limits.MaxSteps = n
		case strings.HasPrefix(arg, "--max-steps="):
			val := strings.TrimPrefix(arg, "--max-steps=")
			n, err := strconv.ParseInt(val, 10, 64)
			if err != nil || n < 0 {
				return "", limits, fmt.Errorf("invalid --max-steps value: %q", val)
			}
			limits.MaxSteps = n
		case arg == "--timeout":
			if i+1 >= len(args) {
				return "", limits, fmt.Errorf("--timeout requires a duration")
			}
			i++
			d, err := time.ParseDuration(args[i])
			if err != nil || d < 0 {
				return "", limits, fmt.Errorf("invalid --timeout value: %q", args[i])
			}
			limits.Timeout = d
		case strings.HasPrefix(arg, "--timeout="):
			val := strings.TrimPrefix(arg, "--timeout=")
			d, err := time.ParseDuration(val)
			if err != nil || d < 0 {
				return "", limits, fmt.Errorf("invalid --timeout value: %q", val)
			}
			limits.Timeout = d
		case arg == "--max-collection":
			if i+1 >= len(args) {
				return "", limits, fmt.Errorf("--max-collection requires a number")
			}
			i++
			n, err := strconv.Atoi(args[i])
			if err != nil || n < 0 {
				return "", limits, fmt.Errorf("invalid --max-collection value: %q", args[i])
			}
			limits.MaxCollectionSize = n
		case strings.HasPrefix(arg, "--max-collection="):
			val := strings.TrimPrefix(arg, "--max-collection=")
			n, err := strconv.Atoi(val)
			if err != nil || n < 0 {
				return "", limits, fmt.Errorf("invalid --max-collection value: %q", val)
			}
			limits.MaxCollectionSize = n
		case strings.HasPrefix(arg, "-"):
			return "", limits, fmt.Errorf("unknown flag: %s", arg)
		default:
			if !pathSet {
				path = arg
				pathSet = true
			}
		}
	}
	return path, limits, nil
}

func argOr(args []string, i int, def string) string {
	if len(args) > i {
		return args[i]
	}
	return def
}

func runFile(path string, limits vm.Limits, stdin io.Reader, stdout, stderr io.Writer) int {
	src, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(stderr, "Error reading", path+":", err)
		return 1
	}
	if err := pipeline.RunSourceWithLimits(string(src), filepath.Dir(path), stdin, stdout, limits); err != nil {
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
