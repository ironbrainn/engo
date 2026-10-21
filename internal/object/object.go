// Package object defines Engo's runtime values and the single, shared
// implementation of its operators (see ops.go).
package object

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type Type string

const (
	INTEGER Type = "INTEGER"
	FLOAT   Type = "FLOAT"
	STRING  Type = "STRING"
	BOOLEAN Type = "BOOLEAN"
	NULL    Type = "NULL"
)

type Object interface {
	Type() Type
	Inspect() string
}

type Integer struct{ Value int64 }

func (i *Integer) Type() Type      { return INTEGER }
func (i *Integer) Inspect() string { return strconv.FormatInt(i.Value, 10) }

type Float struct{ Value float64 }

func (f *Float) Type() Type { return FLOAT }

// Inspect always shows a decimal point so 10.0 is not mistaken for 10.
func (f *Float) Inspect() string {
	s := strconv.FormatFloat(f.Value, 'f', -1, 64)
	if !strings.Contains(s, ".") && !math.IsInf(f.Value, 0) && !math.IsNaN(f.Value) {
		s += ".0"
	}
	return s
}

type String struct{ Value string }

func (s *String) Type() Type      { return STRING }
func (s *String) Inspect() string { return fmt.Sprintf("%q", s.Value) }

type Boolean struct{ Value bool }

func (b *Boolean) Type() Type { return BOOLEAN }
func (b *Boolean) Inspect() string {
	if b.Value {
		return "true"
	}
	return "false"
}

type Null struct{}

func (n *Null) Type() Type      { return NULL }
func (n *Null) Inspect() string { return "nothing" }

// Shared singletons for the values that carry no data.
var (
	True    = &Boolean{Value: true}
	False   = &Boolean{Value: false}
	Nothing = &Null{}
)

func FromBool(b bool) *Boolean {
	if b {
		return True
	}
	return False
}

// Display is what `show` prints and what text-concatenation uses: text
// appears raw (no quotes); everything else uses Inspect.
func Display(o Object) string {
	if s, ok := o.(*String); ok {
		return s.Value
	}
	return o.Inspect()
}

// IsTruthy is the one definition of truthiness shared by every engine:
// nothing, false, 0, 0.0 and "" are false; everything else is true.
func IsTruthy(o Object) bool {
	switch v := o.(type) {
	case nil:
		return false
	case *Null:
		return false
	case *Boolean:
		return v.Value
	case *Integer:
		return v.Value != 0
	case *Float:
		return v.Value != 0
	case *String:
		return v.Value != ""
	}
	return true
}

// TypeName is the user-facing name of a value's type, used in error messages.
func TypeName(o Object) string {
	switch o.(type) {
	case *Integer, *Float:
		return "number"
	case *String:
		return "text"
	case *Boolean:
		return "boolean"
	case *Null:
		return "nothing"
	}
	return "value"
}
