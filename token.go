package main

type TokenType string

const (
	ILLEGAL      TokenType = "ILLEGAL"
	EOF          TokenType = "EOF"
	DELIMITER    TokenType = "DELIMITER"
	CREATE_VAR   TokenType = "CREATE_VAR"
	IF_CONDITION TokenType = "IF_CONDITION"
	LOOP_START   TokenType = "LOOP_START"
	END_BLOCK    TokenType = "END_BLOCK"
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

type Token struct {
	Type    TokenType
	Literal string
}
