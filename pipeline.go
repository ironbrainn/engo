package main

import (
	"io"
	"strings"
)

// SyntaxErrors collects every parse error so the user sees them all at once.
type SyntaxErrors struct {
	Messages []string
}

func (e *SyntaxErrors) Error() string {
	return "syntax error:\n  " + strings.Join(e.Messages, "\n  ")
}

// CompileSource runs source text through lexer, parser, optimizer and compiler.
func CompileSource(src string) (*Bytecode, error) {
	parser := NewParser(NewLexer(src))
	program := parser.ParseProgram()
	if len(parser.Errors) > 0 {
		return nil, &SyntaxErrors{Messages: parser.Errors}
	}

	program = NewOptimizer().Optimize(program)

	compiler := NewCompiler()
	if err := compiler.Compile(program); err != nil {
		return nil, err
	}
	return compiler.Bytecode(), nil
}

// RunSource compiles and executes a whole program on the VM, writing `show`
// output to out. This is the one canonical execution path.
func RunSource(src string, out io.Writer) error {
	bytecode, err := CompileSource(src)
	if err != nil {
		return err
	}
	vm := NewVM(bytecode)
	vm.Out = out
	return vm.Run()
}
