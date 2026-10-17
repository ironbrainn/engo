package main

type TokenType string

const (
	ILLEGAL      TokenType = "ILLEGAL"
	EOF          TokenType = "EOF"
	DELIMITER    TokenType = "DELIMITER"
	CREATE_VAR   TokenType = "CREATE_VAR"
	IF_CONDITION TokenType = "IF_CONDITION"
	LOOP_START   TokenType = "LOOP_START" // "repeat while": runs while the condition is true
	LOOP_UNTIL   TokenType = "LOOP_UNTIL" // "repeat until": runs until the condition becomes true
	END_BLOCK    TokenType = "END_BLOCK"  // "stop here": closes any block
	END_CHECK    TokenType = "END_CHECK"  // "end check": closes a check-if block
	END_REPEAT   TokenType = "END_REPEAT" // "end repeat": closes a repeat block
	SHOW         TokenType = "SHOW"
	IDENT        TokenType = "IDENT"
	NUMBER       TokenType = "NUMBER"
	STRING       TokenType = "STRING"
	ASSIGN       TokenType = "ASSIGN"
	PLUS         TokenType = "PLUS"
	MINUS        TokenType = "MINUS"
	MULTIPLY     TokenType = "MULTIPLY"
	DIVIDE       TokenType = "DIVIDE"
	EQUAL        TokenType = "EQUAL"
	GREATER_THAN TokenType = "GREATER_THAN"
	LESS_THAN    TokenType = "LESS_THAN"
)

// Token carries its source position (1-based line and column) so every
// later stage can report errors that point at the exact spot.
type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Col     int
}
