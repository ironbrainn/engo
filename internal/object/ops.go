package object

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// Every engine (VM, tree-walker, optimizer) calls these functions, so the
// language's arithmetic and comparison semantics exist in exactly one place.
// Errors carry no "runtime error:" prefix; callers add their own context.

var (
	ErrDivideByZero = errors.New("division by zero is prohibited")
	ErrOverflow     = errors.New("number too large")
)

var arithVerb = map[string]string{
	"+": "add", "-": "subtract", "*": "multiply", "/": "divide", "%": "take the remainder of",
}

// Arith evaluates "+", "-", "*", "/" and "%" (floored remainder).
//
//   - "+" with text on either side joins the two as text (numbers and
//     booleans are shown as they would be by `show`). nothing cannot be joined.
//   - Whole numbers stay whole while exact; "/" gives a whole number when the
//     division is exact (6/3 = 2) and a decimal otherwise (7/2 = 3.5).
//   - Mixing whole and decimal numbers gives a decimal.
//   - Whole-number overflow is an error, never a silent wrap-around.
func Arith(op string, l, r Object) (Object, error) {
	if op == "+" {
		_, ls := l.(*String)
		_, rs := r.(*String)
		if (ls || rs) && l.Type() != NULL && r.Type() != NULL {
			return &String{Value: Display(l) + Display(r)}, nil
		}
	}

	li, lInt := l.(*Integer)
	ri, rInt := r.(*Integer)
	if lInt && rInt {
		return intArith(op, li.Value, ri.Value)
	}

	lf, lok := toFloat(l)
	rf, rok := toFloat(r)
	if !lok || !rok {
		return nil, fmt.Errorf("cannot %s %s and %s", arithVerb[op], TypeName(l), TypeName(r))
	}
	return floatArith(op, lf, rf)
}

func toFloat(o Object) (float64, bool) {
	switch v := o.(type) {
	case *Integer:
		return float64(v.Value), true
	case *Float:
		return v.Value, true
	}
	return 0, false
}

func intArith(op string, a, b int64) (Object, error) {
	switch op {
	case "+":
		c := a + b
		if (c > a) != (b > 0) {
			return nil, ErrOverflow
		}
		return &Integer{Value: c}, nil
	case "-":
		c := a - b
		if (c < a) != (b > 0) {
			return nil, ErrOverflow
		}
		return &Integer{Value: c}, nil
	case "*":
		if a == 0 || b == 0 {
			return &Integer{Value: 0}, nil
		}
		c := a * b
		if (a == -1 && b == math.MinInt64) || (b == -1 && a == math.MinInt64) || c/b != a {
			return nil, ErrOverflow
		}
		return &Integer{Value: c}, nil
	case "/":
		if b == 0 {
			return nil, ErrDivideByZero
		}
		if a == math.MinInt64 && b == -1 {
			return nil, ErrOverflow
		}
		if a%b == 0 {
			return &Integer{Value: a / b}, nil
		}
		return &Float{Value: float64(a) / float64(b)}, nil
	case "%":
		if b == 0 {
			return nil, ErrDivideByZero
		}
		if b == -1 {
			return &Integer{Value: 0}, nil
		}
		r := a % b
		if r != 0 && (r < 0) != (b < 0) {
			r += b
		}
		return &Integer{Value: r}, nil
	}
	return nil, fmt.Errorf("unknown operator %q", op)
}

func floatArith(op string, a, b float64) (Object, error) {
	var r float64
	switch op {
	case "+":
		r = a + b
	case "-":
		r = a - b
	case "*":
		r = a * b
	case "/":
		if b == 0 {
			return nil, ErrDivideByZero
		}
		r = a / b
	case "%":
		if b == 0 {
			return nil, ErrDivideByZero
		}
		r = math.Mod(a, b)
		if r != 0 && (r < 0) != (b < 0) {
			r += b
		}
	default:
		return nil, fmt.Errorf("unknown operator %q", op)
	}
	if math.IsInf(r, 0) || math.IsNaN(r) {
		return nil, ErrOverflow
	}
	return &Float{Value: r}, nil
}

// Compare evaluates "==", "!=", "<", ">", "<=" and ">=".
//
// Equality never fails: values of different types are simply not equal
// (except whole and decimal numbers, which compare by value, so 1 equals 1.0).
// Ordering works on two numbers or two texts and is an error otherwise.
func Compare(op string, l, r Object) (Object, error) {
	switch op {
	case "==":
		return FromBool(equal(l, r)), nil
	case "!=":
		return FromBool(!equal(l, r)), nil
	}

	var c int
	switch {
	case isNumber(l) && isNumber(r):
		li, lInt := l.(*Integer)
		ri, rInt := r.(*Integer)
		if lInt && rInt {
			c = cmpInt(li.Value, ri.Value)
		} else {
			lf, _ := toFloat(l)
			rf, _ := toFloat(r)
			c = cmpFloat(lf, rf)
		}
	case l.Type() == STRING && r.Type() == STRING:
		c = strings.Compare(l.(*String).Value, r.(*String).Value)
	default:
		return nil, fmt.Errorf("cannot compare %s with %s", TypeName(l), TypeName(r))
	}

	switch op {
	case "<":
		return FromBool(c < 0), nil
	case ">":
		return FromBool(c > 0), nil
	case "<=":
		return FromBool(c <= 0), nil
	case ">=":
		return FromBool(c >= 0), nil
	}
	return nil, fmt.Errorf("unknown operator %q", op)
}

func isNumber(o Object) bool {
	switch o.(type) {
	case *Integer, *Float:
		return true
	}
	return false
}

func cmpInt(a, b int64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func cmpFloat(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func equal(l, r Object) bool {
	if isNumber(l) && isNumber(r) {
		li, lInt := l.(*Integer)
		ri, rInt := r.(*Integer)
		if lInt && rInt {
			return li.Value == ri.Value
		}
		lf, _ := toFloat(l)
		rf, _ := toFloat(r)
		return lf == rf
	}
	switch lv := l.(type) {
	case *String:
		rv, ok := r.(*String)
		return ok && lv.Value == rv.Value
	case *Boolean:
		rv, ok := r.(*Boolean)
		return ok && lv.Value == rv.Value
	case *Null:
		_, ok := r.(*Null)
		return ok
	}
	return false
}

// Negate implements unary minus.
func Negate(o Object) (Object, error) {
	switch v := o.(type) {
	case *Integer:
		if v.Value == math.MinInt64 {
			return nil, ErrOverflow
		}
		return &Integer{Value: -v.Value}, nil
	case *Float:
		return &Float{Value: -v.Value}, nil
	}
	return nil, fmt.Errorf("cannot negate %s", TypeName(o))
}

// Not implements the `not` operator on any value (via truthiness).
func Not(o Object) Object { return FromBool(!IsTruthy(o)) }
