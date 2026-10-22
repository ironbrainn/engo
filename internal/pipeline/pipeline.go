package pipeline

import (
	"io"
	"strings"

	"engo/internal/code"
	"engo/internal/compiler"
	"engo/internal/lexer"
	"engo/internal/optimizer"
	"engo/internal/parser"
	"engo/internal/vm"
)

type SyntaxErrors struct {
	Messages []string
}

func (e *SyntaxErrors) Error() string {
	return "syntax error:\n  " + strings.Join(e.Messages, "\n  ")
}

func CompileSource(src string) (*code.Bytecode, error) {
	p := parser.New(lexer.New(src))
	program := p.ParseProgram()
	if len(p.Errors) > 0 {
		return nil, &SyntaxErrors{Messages: p.Errors}
	}

	program = optimizer.New().Optimize(program)

	c := compiler.New()
	if err := c.Compile(program); err != nil {
		return nil, err
	}
	return c.Bytecode(), nil
}

func RunSource(src string, out io.Writer) error {
	return RunSourceWithLimit(src, out, 0)
}

func RunSourceWithLimit(src string, out io.Writer, maxSteps int64) error {
	bytecode, err := CompileSource(src)
	if err != nil {
		return err
	}
	machine := vm.New(bytecode)
	machine.Out = out
	machine.MaxSteps = maxSteps
	return machine.Run()
}
