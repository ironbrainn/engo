package object

import (
	"fmt"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

type Type string

const (
	INTEGER  Type = "INTEGER"
	FLOAT    Type = "FLOAT"
	STRING   Type = "STRING"
	BOOLEAN  Type = "BOOLEAN"
	NULL     Type = "NULL"
	LIST     Type = "LIST"
	MAP      Type = "MAP"
	ITERATOR Type = "ITERATOR"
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

type List struct {
	Elements []Object
}

func (l *List) Type() Type      { return LIST }
func (l *List) Inspect() string { return inspectObject(l, map[uintptr]bool{}) }

type MapKey struct {
	Type Type
	Str  string
	Int  int64
	Bool bool
}

type MapPair struct {
	Key   Object
	Value Object
}

type Map struct {
	Pairs map[MapKey]MapPair
}

func (m *Map) Type() Type      { return MAP }
func (m *Map) Inspect() string { return inspectObject(m, map[uintptr]bool{}) }

func MakeMapKey(o Object) (MapKey, error) {
	switch v := o.(type) {
	case *String:
		return MapKey{Type: STRING, Str: v.Value}, nil
	case *Integer:
		return MapKey{Type: INTEGER, Int: v.Value}, nil
	case *Boolean:
		return MapKey{Type: BOOLEAN, Bool: v.Value}, nil
	}
	return MapKey{}, fmt.Errorf("cannot use %s as a map key", TypeName(o))
}

func (m *Map) SortedKeys() []MapKey {
	keys := make([]MapKey, 0, len(m.Pairs))
	for k := range m.Pairs {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if a.Type != b.Type {
			return a.Type < b.Type
		}
		switch a.Type {
		case STRING:
			return a.Str < b.Str
		case INTEGER:
			return a.Int < b.Int
		case BOOLEAN:
			return !a.Bool && b.Bool
		}
		return false
	})
	return keys
}

type Iterator struct {
	Items []Object
	Index int
}

func (it *Iterator) Type() Type      { return ITERATOR }
func (it *Iterator) Inspect() string { return "<iterator>" }

func inspectObject(o Object, seen map[uintptr]bool) string {
	switch v := o.(type) {
	case *List:
		ptr := reflect.ValueOf(v).Pointer()
		if seen[ptr] {
			return "[...]"
		}
		seen[ptr] = true
		defer delete(seen, ptr)
		var b strings.Builder
		b.WriteByte('[')
		for i, el := range v.Elements {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(inspectObject(el, seen))
		}
		b.WriteByte(']')
		return b.String()
	case *Map:
		ptr := reflect.ValueOf(v).Pointer()
		if seen[ptr] {
			return "{...}"
		}
		seen[ptr] = true
		defer delete(seen, ptr)
		var b strings.Builder
		b.WriteByte('{')
		for i, k := range v.SortedKeys() {
			if i > 0 {
				b.WriteString(", ")
			}
			pair := v.Pairs[k]
			b.WriteString(inspectObject(pair.Key, seen))
			b.WriteString(": ")
			b.WriteString(inspectObject(pair.Value, seen))
		}
		b.WriteByte('}')
		return b.String()
	default:
		if o == nil {
			return "nothing"
		}
		return o.Inspect()
	}
}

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

func Display(o Object) string {
	if s, ok := o.(*String); ok {
		return s.Value
	}
	return o.Inspect()
}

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
	case *List:
		return len(v.Elements) > 0
	case *Map:
		return len(v.Pairs) > 0
	}
	return true
}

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
	case *List:
		return "list"
	case *Map:
		return "map"
	}
	return "value"
}
