package compiler

type SymbolScope string

const (
	GlobalScope SymbolScope = "GLOBAL"
	LocalScope  SymbolScope = "LOCAL"
)

type Symbol struct {
	Name  string
	Scope SymbolScope
	Index int
}

type SymbolTable struct {
	Outer          *SymbolTable
	store          map[string]Symbol
	names          []string // names[i] is the source name of slot i
	numDefinitions int

	// blocks tracks lexical block scopes (if/repeat bodies). Each entry maps
	// a name declared in that block to the symbol it shadowed (nil = none),
	// so ExitBlock can restore the previous meaning. Slots are never reused.
	blocks []map[string]*Symbol
}

func NewSymbolTable() *SymbolTable {
	return &SymbolTable{store: make(map[string]Symbol)}
}

func NewEnclosedSymbolTable(outer *SymbolTable) *SymbolTable {
	t := NewSymbolTable()
	t.Outer = outer
	return t
}

func (s *SymbolTable) EnterBlock() {
	s.blocks = append(s.blocks, map[string]*Symbol{})
}

func (s *SymbolTable) ExitBlock() {
	if len(s.blocks) == 0 {
		return
	}
	top := s.blocks[len(s.blocks)-1]
	s.blocks = s.blocks[:len(s.blocks)-1]
	for name, prev := range top {
		if prev == nil {
			delete(s.store, name)
		} else {
			s.store[name] = *prev
		}
	}
}

// IsDeclaredInCurrentScope reports whether name was already declared in the
// innermost scope (a redeclaration there is an error; shadowing is not).
func (s *SymbolTable) IsDeclaredInCurrentScope(name string) bool {
	if n := len(s.blocks); n > 0 {
		_, ok := s.blocks[n-1][name]
		return ok
	}
	_, ok := s.store[name]
	return ok
}

func (s *SymbolTable) Define(name string) Symbol {
	scope := GlobalScope
	if s.Outer != nil {
		scope = LocalScope
	}

	if n := len(s.blocks); n > 0 {
		top := s.blocks[n-1]
		if _, seen := top[name]; !seen {
			if old, exists := s.store[name]; exists {
				saved := old
				top[name] = &saved
			} else {
				top[name] = nil
			}
		}
	}

	symbol := Symbol{Name: name, Scope: scope, Index: s.numDefinitions}
	s.store[name] = symbol
	s.names = append(s.names, name)
	s.numDefinitions++
	return symbol
}

func (s *SymbolTable) Resolve(name string) (Symbol, bool) {
	obj, ok := s.store[name]
	if !ok && s.Outer != nil {
		return s.Outer.Resolve(name)
	}
	return obj, ok
}

func (s *SymbolTable) TotalDefinitions() int { return s.numDefinitions }

// Names returns a copy of the slot-index -> source-name table.
func (s *SymbolTable) Names() []string {
	out := make([]string, len(s.names))
	copy(out, s.names)
	return out
}
