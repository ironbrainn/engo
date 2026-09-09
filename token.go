package main

type TokenType string

const (
	ILLEGAL TokenType = "ILLEGAL"
	EOF     TokenType = "EOF"

	DELIMITER TokenType = "DELIMITER"

	CREATE_VAR   TokenType = "CREATE_VAR"
	IF_CONDITION TokenType = "IF_CONDITION"
	LOOP_START   TokenType = "LOOP_START"

	IDENT  TokenType = "IDENT"
	NUMBER TokenType = "NUMBER"
)

type Token struct {
	Type    TokenType
	Literal string
}
