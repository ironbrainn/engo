package main

import (
	"fmt"
	"os"
	"unicode"
)

// 1. Define Token Types
type TokenType string

const (
	TokenTask    TokenType = "TASK"
	TokenReason  TokenType = "REASON"
	TokenSet     TokenType = "SET"
	TokenTo      TokenType = "TO"
	TokenIdent   TokenType = "IDENTIFIER"
	TokenNum     TokenType = "NUMBER"
	TokenString  TokenType = "STRING"
	TokenEOF     TokenType = "EOF"
	TokenIllegal TokenType = "ILLEGAL"
)

// Token holds the type, value, and exact position for error reporting
type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Column  int
}

// 2. Lexer Structure
type Lexer struct {
	input        []rune
	position     int  // current character position
	readPosition int  // next character position
	ch           rune // current character under examination
	line         int
	column       int
}

// Initialize a new Lexer
func NewLexer(input string) *Lexer {
	l := &Lexer{input: []rune(input), line: 1, column: 0}
	l.readChar()
	return l
}

// Read the next character in the file
func (l *Lexer) readChar() {
	if l.readPosition >= len(l.input) {
		l.ch = 0 // ASCII code for "NUL" (End of File)
	} else {
		l.ch = l.input[l.readPosition]
	}
	l.position = l.readPosition
	l.readPosition++
	l.column++
}

// Skip spaces, tabs, and newlines
func (l *Lexer) skipWhitespace() {
	for unicode.IsSpace(l.ch) {
		if l.ch == '\n' {
			l.line++
			l.column = 0
		}
		l.readChar()
	}
}

// 3. The Core Engine: Get the next token
func (l *Lexer) NextToken() Token {
	l.skipWhitespace()

	var tok Token
	startCol := l.column

	switch l.ch {
	case 0:
		tok = Token{Type: TokenEOF, Literal: "", Line: l.line, Column: startCol}
	case '"': // Handle Strings (for Reason blocks)
		tok.Literal = l.readString()
		tok.Type = TokenString
		tok.Line = l.line
		tok.Column = startCol
	case ':': // Skip colons for now, or handle them as syntax
		l.readChar()
		return l.NextToken()
	default:
		if isLetter(l.ch) {
			tok.Literal = l.readIdentifier()
			tok.Type = lookupKeyword(tok.Literal)
			tok.Line = l.line
			tok.Column = startCol
			return tok
		} else if isDigit(l.ch) {
			tok.Literal = l.readNumber()
			tok.Type = TokenNum
			tok.Line = l.line
			tok.Column = startCol
			return tok
		} else {
			tok = Token{Type: TokenIllegal, Literal: string(l.ch), Line: l.line, Column: startCol}
		}
	}

	l.readChar()
	return tok
}

// Helper functions for reading specific types
func (l *Lexer) readIdentifier() string {
	position := l.position
	for isLetter(l.ch) || isDigit(l.ch) {
		l.readChar()
	}
	return string(l.input[position:l.position])
}

func (l *Lexer) readNumber() string {
	position := l.position
	for isDigit(l.ch) {
		l.readChar()
	}
	return string(l.input[position:l.position])
}

func (l *Lexer) readString() string {
	position := l.position + 1
	for {
		l.readChar()
		if l.ch == '"' || l.ch == 0 {
			break
		}
	}
	return string(l.input[position:l.position])
}

func isLetter(ch rune) bool {
	return unicode.IsLetter(ch) || ch == '_'
}

func isDigit(ch rune) bool {
	return unicode.IsDigit(ch)
}

// Check if a word is a built-in keyword or a custom variable name
func lookupKeyword(ident string) TokenType {
	// Case-insensitive keywords
	switch string(unicode.ToLower([]rune(ident)[0])) + ident[1:] {
	case "Task", "task":
		return TokenTask
	case "Reason", "reason":
		return TokenReason
	case "Set", "set":
		return TokenSet
	case "To", "to":
		return TokenTo
	}
	return TokenIdent
}

// 4. Main Function to run it
func main() {
	fileBytes, err := os.ReadFile("main.eng")
	if err != nil {
		fmt.Println("Error reading main.eng file")
		return
	}

	fmt.Println("🚀 Engo Advanced Lexer Started...\n")

	lexer := NewLexer(string(fileBytes))

	fmt.Printf("%-15s %-20s %-10s\n", "TYPE", "LITERAL", "POSITION")
	fmt.Println("--------------------------------------------------")

	for {
		tok := lexer.NextToken()
		fmt.Printf("%-15s %-20s Line:%d Col:%d\n", tok.Type, tok.Literal, tok.Line, tok.Column)
		if tok.Type == TokenEOF {
			break
		}
	}
}
