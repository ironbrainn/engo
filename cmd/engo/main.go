package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"engo/internal/bundle"
	"engo/internal/format"
	"engo/internal/pipeline"
	"engo/internal/repl"
	"engo/internal/runner"
	"engo/internal/vm"
)

const version = "0.6.0-dev"

func main() {
	if bc, ok, err := bundle.ReadSelf(); ok {
		if err != nil {
			fmt.Fprintln(os.Stderr, "Failed to load bundled program:", err)
			os.Exit(1)
		}
		machine := vm.New(bc)
		machine.In = os.Stdin
		machine.Out = os.Stdout
		if err := machine.Run(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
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
		case "fmt":
			return runFmt(args[1:], stdout, stderr)
		case "check":
			return runCheck(argOr(args, 1, "main.eng"), stdout, stderr)
		case "test":
			return runTest(argOr(args, 1, "."), stdout, stderr)
		case "build":
			return buildBundle(args[1:], stdout, stderr)
		case "version":
			fmt.Fprintln(stdout, "engo", version)
			return 0
		}
	}

	fmt.Fprintln(stdout, "Usage:")
	fmt.Fprintln(stdout, "  engo repl                   - Start the interactive shell")
	fmt.Fprintln(stdout, "  engo run [flags] [file.eng] - Run a program (default: main.eng)")
	fmt.Fprintln(stdout, "    --max-steps N               Stop after N VM steps")
	fmt.Fprintln(stdout, "    --timeout DURATION          Stop after duration (e.g. 500ms, 2s)")
	fmt.Fprintln(stdout, "    --max-collection N          Cap list and map size to N items")
	fmt.Fprintln(stdout, "  engo fmt [-w|-c] [file.eng] - Format a program (write or check)")
	fmt.Fprintln(stdout, "  engo check [file.eng]       - Check syntax, imports, and compile errors")
	fmt.Fprintln(stdout, "  engo test [dir|file.eng]    - Run *_test.eng tests (default: .)")
	fmt.Fprintln(stdout, "  engo build [file] [-o out]  - Build a standalone executable")
	fmt.Fprintln(stdout, "  engo version                - Print the version")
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

func runFmt(args []string, stdout, stderr io.Writer) int {
	write := false
	check := false
	path := "main.eng"
	pathSet := false

	for _, arg := range args {
		switch arg {
		case "-w", "--write":
			write = true
		case "-c", "--check":
			check = true
		default:
			if strings.HasPrefix(arg, "-") {
				fmt.Fprintln(stderr, "unknown flag:", arg)
				return 2
			}
			if !pathSet {
				path = arg
				pathSet = true
			}
		}
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(stderr, "Error reading", path+":", err)
		return 1
	}
	formatted := format.Source(string(raw))
	if check {
		if string(raw) != formatted {
			fmt.Fprintln(stdout, path)
			return 1
		}
		return 0
	}
	if write {
		if err := os.WriteFile(path, []byte(formatted), 0o644); err != nil {
			fmt.Fprintln(stderr, "Error writing", path+":", err)
			return 1
		}
		return 0
	}
	fmt.Fprint(stdout, formatted)
	return 0
}

func runCheck(path string, stdout, stderr io.Writer) int {
	src, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(stderr, "Error reading", path+":", err)
		return 1
	}
	if _, err := pipeline.CompileSourceWithBaseDir(string(src), filepath.Dir(path)); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintln(stdout, "OK:", path)
	return 0
}

func runTest(target string, stdout, stderr io.Writer) int {
	_, failed, err := runner.Run(target, stdout)
	if err != nil {
		fmt.Fprintln(stderr, "Error running tests:", err)
		return 1
	}
	if failed > 0 {
		return 1
	}
	return 0
}

func buildBundle(args []string, stdout, stderr io.Writer) int {
	path := "main.eng"
	pathSet := false
	outPath := ""

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-o" || arg == "--output":
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, arg, "requires an output path")
				return 2
			}
			i++
			outPath = args[i]
		case strings.HasPrefix(arg, "-o="):
			outPath = strings.TrimPrefix(arg, "-o=")
		case strings.HasPrefix(arg, "--output="):
			outPath = strings.TrimPrefix(arg, "--output=")
		case strings.HasPrefix(arg, "-"):
			fmt.Fprintln(stderr, "unknown flag:", arg)
			return 2
		default:
			if !pathSet {
				path = arg
				pathSet = true
			}
		}
	}

	src, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(stderr, "Error reading", path+":", err)
		return 1
	}

	bc, err := pipeline.CompileSourceWithBaseDir(string(src), filepath.Dir(path))
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	if outPath == "" {
		base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		if runtime.GOOS == "windows" {
			base += ".exe"
		}
		outPath = base
	}

	hostExe, err := os.Executable()
	if err != nil {
		fmt.Fprintln(stderr, "Failed to locate host binary:", err)
		return 1
	}

	if err := bundle.BuildExecutable(hostExe, outPath, bc); err != nil {
		fmt.Fprintln(stderr, "Failed to build executable:", err)
		return 1
	}

	fmt.Fprintln(stdout, "Built standalone executable:", outPath)
	return 0
}
