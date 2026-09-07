package main

import (
	"fmt"
	"os"
	"strings"
	"unicode"
)

// ==========================================
// 1. LEXER
// ==========================================
type TokenType string

const (
	TokenTask    TokenType = "TASK"
	TokenReason  TokenType = "REASON"
	TokenSet     TokenType = "SET"
	TokenTo      TokenType = "TO"
	TokenShow    TokenType = "SHOW" // NEW: Show Command
	TokenIdent   TokenType = "IDENTIFIER"
	TokenNum     TokenType = "NUMBER"
	TokenString  TokenType = "STRING"
	TokenEOF     TokenType = "EOF"
	TokenIllegal TokenType = "ILLEGAL"
)

type Token struct {
	Type    TokenType
	Literal string
}

type Lexer struct {
	input        []rune
	position     int
	readPosition int
	ch           rune
}

func NewLexer(input string) *Lexer {
	l := &Lexer{input: []rune(input)}
	l.readChar()
	return l
}

func (l *Lexer) readChar() {
	if l.readPosition >= len(l.input) {
		l.ch = 0
	} else {
		l.ch = l.input[l.readPosition]
	}
	l.position = l.readPosition
	l.readPosition++
}

func (l *Lexer) skipWhitespace() {
	for unicode.IsSpace(l.ch) {
		l.readChar()
	}
}

func (l *Lexer) NextToken() Token {
	l.skipWhitespace()
	var tok Token

	switch l.ch {
	case 0:
		tok = Token{Type: TokenEOF, Literal: ""}
	case '"':
		tok.Literal = l.readString()
		tok.Type = TokenString
	default:
		if isLetter(l.ch) {
			tok.Literal = l.readIdentifier()
			tok.Type = lookupKeyword(tok.Literal)
			return tok
		} else if isDigit(l.ch) {
			tok.Literal = l.readNumber()
			tok.Type = TokenNum
			return tok
		} else {
			tok = Token{Type: TokenIllegal, Literal: string(l.ch)}
		}
	}
	l.readChar()
	return tok
}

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

func isLetter(ch rune) bool { return unicode.IsLetter(ch) || ch == '_' }
func isDigit(ch rune) bool  { return unicode.IsDigit(ch) }

func lookupKeyword(ident string) TokenType {
	lowerIdent := strings.ToLower(ident)
	switch lowerIdent {
	case "task":
		return TokenTask
	case "reason":
		return TokenReason
	case "set":
		return TokenSet
	case "to":
		return TokenTo
	case "show":
		return TokenShow // NEW: Keyword setup
	}
	return TokenIdent
}

// ==========================================
// 2. ABSTRACT SYNTAX TREE (AST)
// ==========================================
type Node interface{}
type Program struct{ Statements []Node }
type TaskNode struct{ Name string }
type ReasonNode struct{ Context string }
type SetNode struct {
	Variable  string
	Value     string
	ValueType TokenType
}
type ShowNode struct{ Variable string } // NEW: AST Node for Show

// ==========================================
// 3. THE PARSER
// ==========================================
type Parser struct {
	l         *Lexer
	curToken  Token
	peekToken Token
}

func NewParser(l *Lexer) *Parser {
	p := &Parser{l: l}
	p.nextToken()
	p.nextToken()
	return p
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.l.NextToken()
}

func (p *Parser) ParseProgram() *Program {
	program := &Program{}
	for p.curToken.Type != TokenEOF {
		if stmt := p.parseStatement(); stmt != nil {
			program.Statements = append(program.Statements, stmt)
		}
		p.nextToken()
	}
	return program
}

func (p *Parser) parseStatement() Node {
	switch p.curToken.Type {
	case TokenTask:
		p.nextToken()
		return TaskNode{Name: p.curToken.Literal}
	case TokenReason:
		p.nextToken()
		return ReasonNode{Context: p.curToken.Literal}
	case TokenSet:
		stmt := SetNode{}
		p.nextToken()
		stmt.Variable = p.curToken.Literal
		p.nextToken()
		p.nextToken()
		stmt.Value = p.curToken.Literal
		stmt.ValueType = p.curToken.Type
		return stmt
	case TokenShow: // NEW: Parse the Show command
		p.nextToken()
		return ShowNode{Variable: p.curToken.Literal}
	default:
		return nil
	}
}

// ==========================================
// 4. EXECUTION ENGINE (THE INTERPRETER) - NEW!
// ==========================================
type Interpreter struct {
	Memory map[string]string // Store variables here
}

func NewInterpreter() *Interpreter {
	return &Interpreter{Memory: make(map[string]string)}
}

func (i *Interpreter) Execute(program *Program) {
	fmt.Println("\n--- ⚡ Running Program ---")

	for _, node := range program.Statements {
		switch stmt := node.(type) {

		case TaskNode:
			// Just a declaration, do nothing in memory

		case ReasonNode:
			// Save the context to the execution environment logs (optional)

		case SetNode:
			// Actually SAVE the variable into Computer Memory!
			i.Memory[stmt.Variable] = stmt.Value

		case ShowNode:
			// Check if variable exists, then PRINT it
			val, exists := i.Memory[stmt.Variable]
			if exists {
				fmt.Printf("🖥️  Output > %s = %s\n", stmt.Variable, val)
			} else {
				fmt.Printf("❌ Runtime Error: Cannot show '%s', it is not defined.\n", stmt.Variable)
			}
		}
	}
	fmt.Println("-------------------------\n✅ Execution Complete.")
}

// ==========================================
// 5. RUN THE COMPILER & INTERPRETER
// ==========================================
func main() {
	fileBytes, err := os.ReadFile("main.eng")
	if err != nil {
		fmt.Println("Error reading main.eng file")
		return
	}

	fmt.Println("🚀 Engo Compiler Started...")

	lexer := NewLexer(string(fileBytes))
	parser := NewParser(lexer)
	program := parser.ParseProgram()

	// Execute the code using our new Interpreter!
	interpreter := NewInterpreter()
	interpreter.Execute(program)
}
