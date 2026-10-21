package parser

import (
	"strings"
	"testing"
)

func TestFunctionShapes(t *testing.T) {
	tests := []struct{ src, want string }{
		{"define add with a and b.\ngive back a plus b.\nend define.", "define add with a and b { give back (a + b). }"},
		{"define greet.\nshow 1.\nend define.", "define greet { show 1. }"},
		{"define one with x.\ngive back.\nend define.", "define one with x { give back. }"},
		{"define f.\ncheck if true.\ngive back 1.\nend check.\nend define.", "define f { check if (true) then { give back 1. } }"},
		{"define f.\nstop here.", "define f {  }"},
		{"define f.\nend define.", "define f {  }"},

		{"show call add with 1 and 2 plus 3.", "show (call add with 1, (2 + 3))."},
		{"call greet.", "(call greet)."},
		{`call greet with "x" and 2.`, `(call greet with "x", 2).`},
		{"show call f with (a and b) and c.", "show (call f with (a and b), c)."},
		{"show call f with 1 or 2.", "show ((call f with 1) or 2)."},
		{"show call f plus 1.", "show ((call f) + 1)."},
		{"show call f with (call g with 1) and 2.", "show (call f with (call g with 1), 2)."},
		{"show not call f with 1.", "show (not (call f with 1))."},
		{"show -call f.", "show (-(call f))."},
		{"show 2 times call f with 3.", "show (2 * (call f with 3))."},
		{"create variable named r set to call f with 1.", "create variable r set to (call f with 1)."},
		{"x is now call f.", "x is now (call f)."},
		{"check if call f with 1.\nshow 1.\nend check.", "check if ((call f with 1)) then { show 1. }"},

		// 'with' is only special right after a function name
		{"create variable named with set to 1.\nshow with.", "create variable with set to 1.show with."},
	}
	for _, tc := range tests {
		t.Run(tc.src, func(t *testing.T) {
			p, prog := parse(tc.src)
			if len(p.Errors) > 0 {
				t.Fatalf("errors: %v", p.Errors)
			}
			if got := prog.String(); got != tc.want {
				t.Errorf("got  %s\nwant %s", got, tc.want)
			}
		})
	}
}

func TestFunctionErrors(t *testing.T) {
	tests := []struct {
		name, src, contains string
		incomplete          bool
	}{
		{"define inside a loop", "repeat while true.\ndefine f.\nend define.\nend repeat.", "top level", false},
		{"define inside an if", "check if true.\ndefine f.\nend define.\nend check.", "top level", false},
		{"define inside a function", "define f.\ndefine g.\nend define.\nend define.", "top level", false},
		{"give back at top level", "give back 1.", "inside a function", false},
		{"bare give back at top level", "give back.", "inside a function", false},
		{"give back in a loop outside any function", "repeat while true.\ngive back 1.\nend repeat.", "inside a function", false},
		{"duplicate parameter", "define f with a and a.\nend define.", "appears twice", false},
		{"define without a name", "define.", "expected a function name", false},
		{"reserved function name", "define show.", "reserved word", false},
		{"with but no parameter", "define f with.", "expected a parameter name", false},
		{"reserved parameter name", "define f with true.", "reserved word", false},
		{"and but no parameter", "define f with a and.", "expected a parameter name", false},
		{"wrong closer for define", "define f.\nshow 1.\nend check.", "expected 'end define'", false},
		{"wrong closer inside define", "define f.\ncheck if true.\nend define.", "expected 'end check'", false},
		{"unterminated define", "define f.\nshow 1.", "never closed", true},
		{"stray end define", "end define.", "no matching block", false},
		{"call without a name", "show call.", "expected a function name", false},
		{"call with dangling with", "show call f with.", "expected a value", false},
		{"call with dangling and", "show call f with 1 and.", "expected a value", false},
		{"reserved name in call", "show call plus.", "reserved word", false},
		{"statement must be just the call", "call f plus 1.", "only the call itself", false},
		{"missing period after define header", "define f with a show 1.\nend define.", "unexpected 'show'", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p, _ := parse(tc.src)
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

// A misplaced definition is parsed in full and then dropped, so it reports
// exactly one error instead of cascading into confusing follow-ups.
func TestMisplacedDefinitionDoesNotCascade(t *testing.T) {
	p, prog := parse("repeat while true.\ndefine f with a.\nshow a.\nend define.\nshow 1.\nend repeat.\nshow 2.")
	if len(p.Errors) != 1 {
		t.Errorf("want exactly 1 error, got %d: %v", len(p.Errors), p.Errors)
	}
	for _, s := range prog.Statements {
		_ = s.String()
	}
}

func TestNestingLimits(t *testing.T) {
	deepParens := "show " + strings.Repeat("(", 5000) + "1" + strings.Repeat(")", 5000) + "."
	p, _ := parse(deepParens)
	if len(p.Errors) == 0 || !strings.Contains(strings.Join(p.Errors, "\n"), "nested too deeply") {
		t.Errorf("deep parentheses: want a nesting error, got %v", p.Errors)
	}
	if len(p.Errors) > 5 {
		t.Errorf("nesting error should not cascade, got %d errors", len(p.Errors))
	}

	deepBlocks := strings.Repeat("check if true.\n", 3000) + strings.Repeat("end check.\n", 3000)
	p, _ = parse(deepBlocks)
	if len(p.Errors) == 0 || !strings.Contains(strings.Join(p.Errors, "\n"), "nested too deeply") {
		t.Errorf("deep blocks: want a nesting error, got %d errors", len(p.Errors))
	}

	deepCalls := "show " + strings.Repeat("call f with (", 3000) + "1" + strings.Repeat(")", 3000) + "."
	p, _ = parse(deepCalls)
	if len(p.Errors) == 0 {
		t.Errorf("deep call nesting: want an error")
	}

	// reasonable depth is fine
	ok := "show " + strings.Repeat("(", 300) + "1" + strings.Repeat(")", 300) + "."
	if p, _ := parse(ok); len(p.Errors) > 0 {
		t.Errorf("300 levels should parse: %v", p.Errors)
	}
	okBlocks := strings.Repeat("check if true.\n", 400) + "show 1.\n" + strings.Repeat("end check.\n", 400)
	if p, _ := parse(okBlocks); len(p.Errors) > 0 {
		t.Errorf("400 nested blocks should parse: %v", p.Errors)
	}
}

func TestErrorCountIsCapped(t *testing.T) {
	p, _ := parse(strings.Repeat("end check.\n", 500))
	if len(p.Errors) > maxErrors+1 {
		t.Errorf("got %d errors, want at most %d", len(p.Errors), maxErrors+1)
	}
	if last := p.Errors[len(p.Errors)-1]; !strings.Contains(last, "too many errors") {
		t.Errorf("last error should say so, got %q", last)
	}
}

// An earlier real error must not be masked as "just unfinished": the REPL
// would otherwise wait for more input instead of reporting it.
func TestIncompleteOnlyWhenNothingElseIsWrong(t *testing.T) {
	tests := []struct {
		src        string
		incomplete bool
	}{
		{"define f.\nshow 1.", true},
		{"repeat while true.\ncheck if true.\nshow 1.", true}, // two unclosed blocks, nothing else wrong
		{"define f.\ncheck if true.\nend define.", false},     // mismatched closer, then EOF
		{"show .\ncheck if true.\nshow 1.", false},            // earlier error, then unfinished block
		{"check if true.\nshow 1.\nend repeat.", false},       // plain mismatch
	}
	for _, tc := range tests {
		p, _ := parse(tc.src)
		if len(p.Errors) == 0 {
			t.Errorf("%q: expected errors", tc.src)
		}
		if p.Incomplete != tc.incomplete {
			t.Errorf("%q: Incomplete = %v, want %v (errors: %v)", tc.src, p.Incomplete, tc.incomplete, p.Errors)
		}
	}
}

// One mistake, one error: a closer that doesn't fit the innermost block is
// handed back to the enclosing block, which may be the one it belongs to.
func TestMismatchedCloserReportsOnceAndResyncs(t *testing.T) {
	tests := []struct {
		name, src string
		errors    int
		stmts     int // statements that survive at the top level
	}{
		{"define closed while a check is open", "define f.\ncheck if true.\nend define.\nshow 1.", 1, 2},                 // the define itself survives
		{"loop closed while a check is open", "repeat while true.\ncheck if true.\nshow 1.\nend repeat.\nshow 2.", 1, 2}, // the loop itself survives
		{"closer that fits no block at all", "define f.\ncheck if true.\nend repeat.\nshow 1.", 2, 1},
		{"stop here always fits", "define f.\ncheck if true.\nstop here.\nend define.\nshow 1.", 0, 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p, prog := parse(tc.src)
			if len(p.Errors) != tc.errors {
				t.Errorf("want %d errors, got %d: %v", tc.errors, len(p.Errors), p.Errors)
			}
			if len(prog.Statements) != tc.stmts {
				t.Errorf("want %d top-level statements, got %d", tc.stmts, len(prog.Statements))
			}
			if p.Incomplete {
				t.Errorf("a mismatched closer is an error, not unfinished input")
			}
		})
	}
}

// The cap must also hold when ONE statement produces many errors.
func TestErrorCapHoldsWithinASingleStatement(t *testing.T) {
	src := "define f with a" + strings.Repeat(" and a", 500) + ".\nend define."
	p, _ := parse(src)
	if len(p.Errors) != maxErrors+1 {
		t.Errorf("got %d errors, want exactly %d", len(p.Errors), maxErrors+1)
	}
	if last := p.Errors[len(p.Errors)-1]; !strings.Contains(last, "too many errors") {
		t.Errorf("last error: %q", last)
	}
}
