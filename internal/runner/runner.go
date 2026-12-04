package runner

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"engo/internal/ast"
	"engo/internal/lexer"
	"engo/internal/parser"
	"engo/internal/pipeline"
	"engo/internal/vm"
)

func Discover(target string) ([]string, error) {
	info, err := os.Stat(target)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return []string{target}, nil
	}
	var files []string
	err = filepath.WalkDir(target, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "vendor" || name == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(d.Name(), "_test.eng") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	return files, nil
}

func Run(target string, out io.Writer) (int, int, error) {
	files, err := Discover(target)
	if err != nil {
		return 0, 0, err
	}
	if len(files) == 0 {
		fmt.Fprintln(out, "no *_test.eng files found")
		return 0, 0, nil
	}

	passed, failed := 0, 0
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			fmt.Fprintf(out, "FAIL %s: %v\n", file, err)
			failed++
			continue
		}
		src := string(raw)
		p := parser.New(lexer.New(src))
		prog := p.ParseProgram()
		if len(p.Errors) > 0 {
			fmt.Fprintf(out, "FAIL %s: %v\n", file, &pipeline.SyntaxErrors{Messages: p.Errors})
			failed++
			continue
		}

		var testFns []string
		for _, s := range prog.Statements {
			if def, ok := s.(*ast.FunctionDefinition); ok {
				if strings.HasPrefix(def.Name, "test_") && len(def.Params) == 0 {
					testFns = append(testFns, def.Name)
				}
			}
		}

		baseDir := filepath.Dir(file)
		if len(testFns) == 0 {
			var buf bytes.Buffer
			if err := pipeline.RunSourceWithLimits(src, baseDir, strings.NewReader(""), &buf, vm.Limits{}); err != nil {
				fmt.Fprintf(out, "FAIL %s: %v\n", file, err)
				failed++
			} else {
				fmt.Fprintf(out, "PASS %s\n", file)
				passed++
			}
			continue
		}

		for _, fn := range testFns {
			var buf bytes.Buffer
			runSrc := src + "\ncall " + fn + ".\n"
			if err := pipeline.RunSourceWithLimits(runSrc, baseDir, strings.NewReader(""), &buf, vm.Limits{}); err != nil {
				fmt.Fprintf(out, "FAIL %s::%s: %v\n", file, fn, err)
				failed++
			} else {
				fmt.Fprintf(out, "PASS %s::%s\n", file, fn)
				passed++
			}
		}
	}

	fmt.Fprintf(out, "\n%d passed, %d failed\n", passed, failed)
	return passed, failed, nil
}
