package main

type Parser struct {
	l         *Lexer
	curToken  Token
	peekToken Token
	Errors    []string
}
