package object

import (
	"math"
	"testing"
)

func I(v int64) Object   { return &Integer{Value: v} }
func F(v float64) Object { return &Float{Value: v} }
func S(v string) Object  { return &String{Value: v} }

func TestArith(t *testing.T) {
	tests := []struct {
		name string
		op   string
		l, r Object
		want string // Inspect() of the result
	}{
		{"int add", "+", I(2), I(3), "5"},
		{"int sub", "-", I(2), I(3), "-1"},
		{"int mul", "*", I(4), I(5), "20"},
		{"exact division stays whole", "/", I(6), I(3), "2"},
		{"inexact division is decimal", "/", I(7), I(2), "3.5"},
		{"mixed gives decimal", "+", I(1), F(2.5), "3.5"},
		{"decimal shows a point", "*", F(2.5), I(4), "10.0"},
		{"floored mod, negative left", "%", I(-7), I(3), "2"},
		{"floored mod, negative right", "%", I(7), I(-3), "-2"},
		{"mod by -1", "%", I(math.MinInt64), I(-1), "0"},
		{"float mod", "%", F(7.5), I(2), "1.5"},
		{"text plus text", "+", S("a"), S("b"), `"ab"`},
		{"text plus number", "+", S("n="), I(5), `"n=5"`},
		{"number plus text", "+", I(5), S("x"), `"5x"`},
		{"text plus decimal", "+", S("pi="), F(3.5), `"pi=3.5"`},
		{"text plus boolean", "+", S("ok: "), True, `"ok: true"`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Arith(tc.op, tc.l, tc.r)
			if err != nil {
				t.Fatal(err)
			}
			if got.Inspect() != tc.want {
				t.Errorf("got %s, want %s", got.Inspect(), tc.want)
			}
		})
	}
}

func TestArithErrors(t *testing.T) {
	tests := []struct {
		name string
		op   string
		l, r Object
		want error
	}{
		{"divide by zero", "/", I(1), I(0), ErrDivideByZero},
		{"decimal divide by zero", "/", F(1.5), I(0), ErrDivideByZero},
		{"mod by zero", "%", I(1), I(0), ErrDivideByZero},
		{"add overflow", "+", I(math.MaxInt64), I(1), ErrOverflow},
		{"add underflow", "+", I(math.MinInt64), I(-1), ErrOverflow},
		{"sub overflow", "-", I(math.MinInt64), I(1), ErrOverflow},
		{"mul overflow", "*", I(math.MaxInt64), I(2), ErrOverflow},
		{"mul MinInt64 by -1", "*", I(math.MinInt64), I(-1), ErrOverflow},
		{"div MinInt64 by -1", "/", I(math.MinInt64), I(-1), ErrOverflow},
		{"decimal overflow", "*", F(1e200), F(1e200), ErrOverflow},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Arith(tc.op, tc.l, tc.r); err != tc.want {
				t.Errorf("got %v, want %v", err, tc.want)
			}
		})
	}

	// type errors
	for _, tc := range []struct {
		op   string
		l, r Object
	}{
		{"-", S("a"), I(1)}, {"*", True, I(1)}, {"+", Nothing, I(1)}, {"+", S("a"), Nothing}, {"/", I(1), S("a")},
	} {
		if _, err := Arith(tc.op, tc.l, tc.r); err == nil {
			t.Errorf("%s %s %s: expected an error", TypeName(tc.l), tc.op, TypeName(tc.r))
		}
	}
}

func TestBoundaryIntegersAreExact(t *testing.T) {
	got, err := Arith("+", I(math.MaxInt64-1), I(1))
	if err != nil || got.Inspect() != "9223372036854775807" {
		t.Errorf("got %v, %v", got, err)
	}
	got, err = Arith("*", I(-1), I(math.MaxInt64))
	if err != nil || got.Inspect() != "-9223372036854775807" {
		t.Errorf("got %v, %v", got, err)
	}
}

func TestCompare(t *testing.T) {
	tests := []struct {
		name string
		op   string
		l, r Object
		want bool
	}{
		{"int equal", "==", I(1), I(1), true},
		{"int equals decimal", "==", I(1), F(1.0), true},
		{"text equal", "==", S("a"), S("a"), true},
		{"different types are not equal", "==", I(1), S("1"), false},
		{"different types are not-equal", "!=", I(1), S("1"), true},
		{"nothing equals nothing", "==", Nothing, Nothing, true},
		{"nothing not equal 0", "==", Nothing, I(0), false},
		{"boolean equality", "==", True, True, true},
		{"true is not 1", "==", True, I(1), false},
		{"less", "<", I(1), I(2), true},
		{"greater-equal on equal", ">=", I(2), I(2), true},
		{"less-equal on greater", "<=", I(3), I(2), false},
		{"mixed ordering", "<", I(1), F(1.5), true},
		{"text ordering", "<", S("apple"), S("banana"), true},
		{"text ordering is case-sensitive", "<", S("Zebra"), S("apple"), true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Compare(tc.op, tc.l, tc.r)
			if err != nil {
				t.Fatal(err)
			}
			if got.(*Boolean).Value != tc.want {
				t.Errorf("got %v, want %v", got.Inspect(), tc.want)
			}
		})
	}
	if _, err := Compare("<", I(1), S("a")); err == nil {
		t.Error("ordering a number against text must be an error")
	}
	if _, err := Compare("<", True, False); err == nil {
		t.Error("ordering booleans must be an error")
	}
}

func TestNegateAndNot(t *testing.T) {
	if got, _ := Negate(I(5)); got.Inspect() != "-5" {
		t.Errorf("negate int: %v", got.Inspect())
	}
	if got, _ := Negate(F(2.5)); got.Inspect() != "-2.5" {
		t.Errorf("negate float: %v", got.Inspect())
	}
	if _, err := Negate(I(math.MinInt64)); err != ErrOverflow {
		t.Errorf("negate MinInt64: %v", err)
	}
	if _, err := Negate(S("x")); err == nil {
		t.Error("negating text must fail")
	}
	for _, tc := range []struct {
		in   Object
		want bool
	}{{Nothing, true}, {False, true}, {I(0), true}, {F(0), true}, {S(""), true}, {True, false}, {I(2), false}, {S("a"), false}} {
		if got := Not(tc.in).(*Boolean).Value; got != tc.want {
			t.Errorf("not %s = %v", tc.in.Inspect(), got)
		}
	}
}

func TestDisplayAndInspect(t *testing.T) {
	if Display(S("hi")) != "hi" || S("hi").Inspect() != `"hi"` {
		t.Error("text display/inspect")
	}
	if Display(Nothing) != "nothing" || Display(True) != "true" || Display(F(10)) != "10.0" {
		t.Error("display of nothing/true/10.0")
	}
	if F(1e21).Inspect() == "" || F(0.1).Inspect() != "0.1" {
		t.Errorf("float inspect: %s", F(0.1).Inspect())
	}
}
