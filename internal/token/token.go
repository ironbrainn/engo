// Package token defines Engo's lexical tokens and its keyword phrases.
package token

import "strings"

type Type string

const (
	ILLEGAL   Type = "ILLEGAL"
	EOF       Type = "EOF"
	DELIMITER Type = "DELIMITER"

	// statements
	CREATE_VAR   Type = "CREATE_VAR"
	IF_CONDITION Type = "IF_CONDITION" // "check if"
	ELSE_IF      Type = "ELSE_IF"      // "otherwise check if"
	ELSE         Type = "ELSE"         // "otherwise"
	LOOP_START   Type = "LOOP_START"   // "repeat while": runs while the condition is true
	LOOP_UNTIL   Type = "LOOP_UNTIL"   // "repeat until": runs until the condition becomes true
	END_BLOCK    Type = "END_BLOCK"    // "stop here": closes any block
	END_CHECK    Type = "END_CHECK"
	END_REPEAT   Type = "END_REPEAT"
	SHOW         Type = "SHOW"
	ASSIGN       Type = "ASSIGN"
	DEFINE       Type = "DEFINE"     // "define": starts a function
	END_DEFINE   Type = "END_DEFINE" // "end define"
	GIVE_BACK    Type = "GIVE_BACK"  // "give back": returns from a function
	CALL         Type = "CALL"       // "call": calls a function

	// literals and names
	IDENT   Type = "IDENT"
	NUMBER  Type = "NUMBER" // whole number
	FLOAT   Type = "FLOAT"  // decimal number
	STRING  Type = "STRING"
	TRUE    Type = "TRUE"
	FALSE   Type = "FALSE"
	NOTHING Type = "NOTHING"

	// operators
	PLUS          Type = "PLUS"
	MINUS         Type = "MINUS"
	MULTIPLY      Type = "MULTIPLY"
	DIVIDE        Type = "DIVIDE"
	MODULO        Type = "MODULO"
	EQUAL         Type = "EQUAL"
	NOT_EQUAL     Type = "NOT_EQUAL"
	GREATER_THAN  Type = "GREATER_THAN"
	LESS_THAN     Type = "LESS_THAN"
	GREATER_EQUAL Type = "GREATER_EQUAL"
	LESS_EQUAL    Type = "LESS_EQUAL"
	AND           Type = "AND"
	OR            Type = "OR"
	NOT           Type = "NOT"

	LPAREN Type = "LPAREN"
	RPAREN Type = "RPAREN"
)

// Token carries its source position (1-based line and column) so every later
// stage can report errors that point at the exact spot.
type Token struct {
	Type    Type
	Literal string
	Line    int
	Col     int
}

// Phrases maps every keyword phrase (lowercase, single-spaced) to its token
// type. Multi-word phrases tolerate any run of spaces/tabs between words.
var Phrases = map[string]Type{
	"create variable":    CREATE_VAR,
	"make dynamic field": CREATE_VAR,

	"check if":           IF_CONDITION,
	"in case that":       IF_CONDITION,
	"otherwise check if": ELSE_IF,
	"otherwise":          ELSE,

	"repeat while": LOOP_START,
	"repeat until": LOOP_UNTIL,

	"end check":  END_CHECK,
	"end repeat": END_REPEAT,
	"stop here":  END_BLOCK,

	"show": SHOW,

	"define":     DEFINE,
	"end define": END_DEFINE,
	"give back":  GIVE_BACK,
	"call":       CALL,

	"set to": ASSIGN,
	"is now": ASSIGN,

	"plus":          PLUS,
	"added with":    PLUS,
	"minus":         MINUS,
	"subtracted by": MINUS,
	"times":         MULTIPLY,
	"multiplied by": MULTIPLY,
	"divided by":    DIVIDE,
	"modulo":        MODULO,
	"mod":           MODULO,

	"is equal to":                 EQUAL,
	"equals":                      EQUAL,
	"is not equal to":             NOT_EQUAL,
	"is greater than":             GREATER_THAN,
	"is less than":                LESS_THAN,
	"is greater than or equal to": GREATER_EQUAL,
	"is at least":                 GREATER_EQUAL,
	"is less than or equal to":    LESS_EQUAL,
	"is at most":                  LESS_EQUAL,

	"and": AND,
	"or":  OR,
	"not": NOT,

	"true":    TRUE,
	"false":   FALSE,
	"nothing": NOTHING,
}

// IsKeyword reports whether text (one word, any case) is a reserved word.
func IsKeyword(text string) bool {
	_, ok := Phrases[strings.ToLower(text)]
	return ok
}
