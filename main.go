package main

import (
	"fmt"
	"os"
	"unicode"
)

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
	case ':':
		l.readChar()
		return l.NextToken()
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

func isLetter(ch rune) bool {
	return unicode.IsLetter(ch) || ch == '_'
}

func isDigit(ch rune) bool {
	return unicode.IsDigit(ch)
}

func lookupKeyword(ident string) TokenType {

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

type Node interface {
	PrintNode() string
}

type Program struct {
	Statements []Node
}

type TaskNode struct {
	Name string
}

func (t TaskNode) PrintNode() string { return fmt.Sprintf("AST Node: Task -> [%s]", t.Name) }

type ReasonNode struct {
	Context string
}

func (r ReasonNode) PrintNode() string {
	return fmt.Sprintf("AST Node: Context Stored -> [\"%s\"]", r.Context)
}

type SetNode struct {
	Variable string
	Value    string
}

func (s SetNode) PrintNode() string {
	return fmt.Sprintf("AST Node: Memory Assignment -> [%s = %s]", s.Variable, s.Value)
}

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
	program.Statements = []Node{}

	for p.curToken.Type != TokenEOF {
		stmt := p.parseStatement()
		if stmt != nil {
			program.Statements = append(program.Statements, stmt)
		}
		p.nextToken()
	}
	return program
}

func (p *Parser) parseStatement() Node {
	switch p.curToken.Type {
	case TokenTask:
		return p.parseTaskStatement()
	case TokenReason:
		return p.parseReasonStatement()
	case TokenSet:
		return p.parseSetStatement()
	default:
		return nil
	}
}

func (p *Parser) parseTaskStatement() Node {
	p.nextToken()
	return TaskNode{Name: p.curToken.Literal}
}

func (p *Parser) parseReasonStatement() Node {
	p.nextToken()
	return ReasonNode{Context: p.curToken.Literal}
}

func (p *Parser) parseSetStatement() Node {
	stmt := SetNode{}

	p.nextToken()
	stmt.Variable = p.curToken.Literal

	p.nextToken()

	p.nextToken()
	stmt.Value = p.curToken.Literal

	return stmt
}

func main() {
	fileBytes, err := os.ReadFile("main.eng")
	if err != nil {
		fmt.Println("Error reading main.eng file")
		return
	}

	fmt.Println("Engo Advanced Lexer Started...")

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
