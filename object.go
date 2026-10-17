package main

import "fmt"

type ObjectType string

const (
	NUMBER_OBJ ObjectType = "NUMBER"
	STRING_OBJ ObjectType = "STRING"
	NULL_OBJ   ObjectType = "NULL"
)

type Object interface {
	Type() ObjectType
	Inspect() string
}

type Integer struct {
	Value int64
}

func (i *Integer) Type() ObjectType { return NUMBER_OBJ }
func (i *Integer) Inspect() string  { return fmt.Sprintf("%d", i.Value) }

type String struct {
	Value string
}

func (s *String) Type() ObjectType { return STRING_OBJ }
func (s *String) Inspect() string  { return fmt.Sprintf("%q", s.Value) }

type Null struct{}

func (n *Null) Type() ObjectType { return NULL_OBJ }
func (n *Null) Inspect() string  { return "null" }

// displayString is what `show` prints: strings appear raw (no quotes),
// everything else uses Inspect.
func displayString(o Object) string {
	if s, ok := o.(*String); ok {
		return s.Value
	}
	return o.Inspect()
}

// isTruthy is the single definition of truthiness shared by every backend:
// null, 0 and "" are false; everything else is true.
func isTruthy(obj Object) bool {
	if obj == nil {
		return false
	}
	switch obj.Type() {
	case NULL_OBJ:
		return false
	case NUMBER_OBJ:
		return obj.(*Integer).Value != 0
	case STRING_OBJ:
		return obj.(*String).Value != ""
	default:
		return true
	}
}
