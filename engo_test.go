package main

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// ---------- helpers ----------

func runVM(src string) (string, error) {
	var buf bytes.Buffer
	err := RunSource(src, &buf)
	return buf.String(), err
}

// runEval executes the UNOPTIMIZED AST with the tree-walker, so comparing it
// with the VM also proves the optimizer preserves behavior.
func runEval(src string) (string, error) {
	parser := NewParser(NewLexer(src))
	program := parser.ParseProgram()
	if len(parser.Errors) > 0 {
		return "", &SyntaxErrors{Messages: parser.Errors}
	}
	var buf bytes.Buffer
	env := NewEnvironment()
	env.Out = &buf
	res := Eval(program, env)
	if isError(res) {
		return buf.String(), fmt.Errorf("%s", res.Inspect())
	}
	return buf.String(), nil
}

// ---------- end-to-end: both engines must agree ----------

func TestProgramsAgreeAcrossEngines(t *testing.T) {
	tests := []struct {
		name, src, want string
	}{
		{"countdown with repeat until", `
create variable named countdown set to 3.
repeat until countdown equals 0.
    show countdown.
    countdown is now countdown minus 1.
end repeat.
show "liftoff".`, "3\n2\n1\nliftoff\n"},

		{"repeat while sums 1..5", `
create variable named total set to 0.
create variable named i set to 1.
repeat while i is less than 6.
    total is now total plus i.
    i is now i plus 1.
end repeat.
show total.`, "15\n"},

		{"check if true and false branches", `
create variable named x set to 10.
check if x is greater than 5.
    show "big".
end check.
check if x is less than 5.
    show "small".
end check.
show "done".`, "big\ndone\n"},

		{"string concatenation", `create variable named greeting set to "hello" plus " world".
show greeting.`, "hello world\n"},

		{"precedence: times binds tighter than plus", `show 2 plus 3 times 4.`, "14\n"},
		{"integer division", `show 7 divided by 2.`, "3\n"},
		{"keywords are case-insensitive", "CREATE VARIABLE named Score set to 7.\nSHOW Score.", "7\n"},

		{"block variable declared fresh each iteration", `
create variable named n set to 0.
repeat until n equals 2.
    create variable named sq set to n times n.
    show sq.
    n is now n plus 1.
end repeat.`, "0\n1\n"},

		{"if nested inside a loop", `
create variable named i set to 0.
repeat until i equals 4.
    check if i is greater than 1.
        show i.
    end check.
    i is now i plus 1.
end repeat.`, "2\n3\n"},

		{"inner block may shadow an outer variable", `
create variable named x set to 1.
check if x equals 1.
    create variable named x set to 99.
    show x.
end check.
show x.`, "99\n1\n"},

		{"stop here closes any block", `
create variable named x set to 1.
check if x equals 1.
    show "in".
stop here.
show "out".`, "in\nout\n"},

		{"until with a constant-true condition runs zero times", `
repeat until 1 equals 1.
    show "never".
end repeat.
show "after".`, "after\n"},

		{"empty string is false", `
check if "".
    show "no".
end check.
show "yes".`, "yes\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotVM, err := runVM(tc.src)
			if err != nil {
				t.Fatalf("VM error: %v", err)
			}
			if gotVM != tc.want {
				t.Errorf("VM output = %q, want %q", gotVM, tc.want)
			}
			gotEval, err := runEval(tc.src)
			if err != nil {
				t.Fatalf("Eval error: %v", err)
			}
			if gotEval != tc.want {
				t.Errorf("Eval output = %q, want %q", gotEval, tc.want)
			}
		})
	}
}

func TestProgramsThatMustFailInBothEngines(t *testing.T) {
	tests := []struct {
		name, src, vmErrContains string
	}{
		{"assign to undeclared", `x is now 5.`, "undefined variable"},
		{"redeclare in same scope", "create variable named x.\ncreate variable named x.", "already exists"},
		{"block variable not visible outside", "check if 1 equals 1.\ncreate variable named inner set to 1.\nend check.\nshow inner.", "undefined variable"},
		{"variable cannot read itself", `create variable named x set to x plus 1.`, "undefined variable"},
		{"division by zero is a runtime error", `show 1 divided by 0.`, "division by zero"},
		{"division by zero survives constant folding", `show 5 plus 1 divided by 0.`, "division by zero"},
		{"mixed types", `show 1 plus "a".`, "unsupported types"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, err := runVM(tc.src)
			if err == nil {
				t.Fatalf("VM: expected an error, got none (output %q)", out)
			}
			if !strings.Contains(err.Error(), tc.vmErrContains) {
				t.Errorf("VM error %q does not contain %q", err, tc.vmErrContains)
			}
			if _, err := runEval(tc.src); err == nil {
				t.Errorf("Eval: expected an error, got none")
			}
		})
	}
}

// ---------- lexer ----------

func TestLexerTokensAndPositions(t *testing.T) {
	l := NewLexer("create variable named score.\nmake dynamic field ammo.")
	want := []TokenType{CREATE_VAR, IDENT, DELIMITER, DELIMITER, CREATE_VAR, IDENT, DELIMITER, EOF}
	var toks []Token
	for {
		tok := l.NextToken()
		toks = append(toks, tok)
		if tok.Type == EOF {
			break
		}
	}
	if len(toks) != len(want) {
		t.Fatalf("got %d tokens, want %d: %+v", len(toks), len(want), toks)
	}
	for i, w := range want {
		if toks[i].Type != w {
			t.Errorf("token %d: got %s, want %s", i, toks[i].Type, w)
		}
	}
	if ammo := toks[5]; ammo.Line != 2 || ammo.Col != 20 {
		t.Errorf("'ammo' position = %d:%d, want 2:20", ammo.Line, ammo.Col)
	}
}

func TestLexerWholeWordPhrases(t *testing.T) {
	tok := NewLexer("plusone").NextToken()
	if tok.Type != IDENT || tok.Literal != "plusone" {
		t.Errorf("'plusone' lexed as %+v, want IDENT", tok)
	}
	tok = NewLexer("SHOWCASE").NextToken()
	if tok.Type != IDENT {
		t.Errorf("'SHOWCASE' lexed as %+v, want IDENT", tok)
	}
}

func TestLexerUnterminatedString(t *testing.T) {
	tok := NewLexer(`"oops`).NextToken()
	if tok.Type != ILLEGAL {
		t.Errorf("got %+v, want ILLEGAL", tok)
	}
}

// ---------- parser errors ----------

func parseErrors(src string) (*Parser, *Program) {
	p := NewParser(NewLexer(src))
	prog := p.ParseProgram()
	return p, prog
}

func TestParserErrors(t *testing.T) {
	tests := []struct {
		name, src, contains string
		incomplete          bool
	}{
		{"unterminated loop", "repeat until 1 equals 2.\nshow 1.", "never closed", true},
		{"unterminated if at EOF without period", "check if 1 equals 1", "never closed", true},
		{"wrong closer", "check if 1 equals 1.\nshow 1.\nend repeat.", "expected 'end check'", false},
		{"stray closer", "end check.", "no matching block", false},
		{"missing period", "show 1 show 2.", "unexpected 'show'", false},
		{"bad value reports position", "create variable named x.\nshow .", "line 2:", false},
		{"missing variable name", "create variable .", "expected a variable name", false},
		{"bare identifier", "x.", "is now", false},
		{"unterminated string", `show "abc`, "unterminated string", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p, _ := parseErrors(tc.src)
			if len(p.Errors) == 0 {
				t.Fatalf("expected a syntax error")
			}
			joined := strings.Join(p.Errors, "\n")
			if !strings.Contains(joined, tc.contains) {
				t.Errorf("errors %q do not contain %q", joined, tc.contains)
			}
			if p.Incomplete != tc.incomplete {
				t.Errorf("Incomplete = %v, want %v", p.Incomplete, tc.incomplete)
			}
		})
	}
}

// Regression: failed statements used to leak typed-nil pointers into the AST,
// which crashed String() with a nil dereference.
func TestFailedParsesNeverLeakNilNodes(t *testing.T) {
	for _, src := range []string{"create variable .", "show 1 plus.", "x is now .", "show .", "check if ."} {
		p, prog := parseErrors(src)
		if len(p.Errors) == 0 {
			t.Errorf("%q: expected errors", src)
		}
		for _, s := range prog.Statements {
			if s == nil {
				t.Errorf("%q: nil statement in program", src)
				continue
			}
			_ = s.String() // must not panic
		}
	}
}

// ---------- bytecode / VM ----------

func TestDisassemblerTerminatesOnBadBytecode(t *testing.T) {
	if s := (Instruction{255}).String(); !strings.Contains(s, "ERROR") {
		t.Errorf("unknown opcode: got %q", s)
	}
	if s := (Instruction{byte(OpConstant), 0}).String(); !strings.Contains(s, "truncated") {
		t.Errorf("truncated operand: got %q", s)
	}
}

func TestProgramTooLargeIsAnErrorNotCorruption(t *testing.T) {
	src := strings.Repeat("show 1.\n", 70000) // 70k constants > 16-bit operand
	_, err := CompileSource(src)
	if err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("expected a 'program too large' error, got %v", err)
	}
}

func TestVMRecoversAfterRuntimeError(t *testing.T) {
	bad, err := CompileSource(`show 5 plus 1 divided by 0.`)
	if err != nil {
		t.Fatal(err)
	}
	vm := NewVM(bad)
	var out bytes.Buffer
	vm.Out = &out
	if err := vm.Run(); err == nil {
		t.Fatal("expected runtime error")
	}

	good, err := CompileSource(`show 1.`)
	if err != nil {
		t.Fatal(err)
	}
	vm.LoadProgram(good)
	if err := vm.Run(); err != nil {
		t.Fatalf("second run failed: %v", err)
	}
	if out.String() != "1\n" || vm.sp != 0 {
		t.Errorf("output %q, sp %d; want \"1\\n\" and sp 0", out.String(), vm.sp)
	}
}

// ---------- optimizer ----------

func TestOptimizerFoldsConstants(t *testing.T) {
	p, prog := parseErrors("show 2 plus 3 times 4.")
	if len(p.Errors) > 0 {
		t.Fatal(p.Errors)
	}
	prog = NewOptimizer().Optimize(prog)
	show := prog.Statements[0].(*ShowStatement)
	lit, ok := show.Value.(*IntegerLiteral)
	if !ok || lit.Value != 14 || lit.String() != "14" {
		t.Errorf("expected folded literal 14, got %T %s", show.Value, show.Value.String())
	}
}

func TestOptimizerKeepsDeclarationsInDeadBranches(t *testing.T) {
	// Must still compile: the optimizer may not delete the declaration of
	// `inner`, even though the branch can never run.
	out, err := runVM("check if 0.\ncreate variable named inner set to 1.\nend check.\nshow \"ok\".")
	if err != nil || out != "ok\n" {
		t.Errorf("out %q err %v", out, err)
	}
}
