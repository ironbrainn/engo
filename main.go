package main

import (
	"fmt"
	"os"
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

// ==========================================
// 2. ABSTRACT SYNTAX TREE (AST)
// ==========================================
type Node interface {
	PrintNode() string
}

type Program struct {
	Statements []Node
}

type TaskNode struct{ Name string }

func (t TaskNode) PrintNode() string { return fmt.Sprintf("📝 Task -> [%s]", t.Name) }

type ReasonNode struct{ Context string }

func (r ReasonNode) PrintNode() string { return fmt.Sprintf("🧠 Context -> [\"%s\"]", r.Context) }

type SetNode struct {
	Variable  string
	Value     string
	ValueType TokenType // We now track if it's a Number, String, or Variable!
}

func (s SetNode) PrintNode() string {
	return fmt.Sprintf("💾 Assign -> [%s = %s]", s.Variable, s.Value)
}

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
		p.nextToken() // move to "to"
		p.nextToken() // move to value
		stmt.Value = p.curToken.Literal
		stmt.ValueType = p.curToken.Type // Save the type for the Semantic Analyzer!
		return stmt
	default:
		return nil
	}
}

// ==========================================
// 4. SEMANTIC ANALYZER (AI-SAFE VALIDATION) - NEW!
// ==========================================
type Analyzer struct {
	SymbolTable map[string]bool
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{SymbolTable: make(map[string]bool)}
}

func (a *Analyzer) Analyze(program *Program) bool {
	fmt.Println("\n🔎 Running AI-Safe Semantic Analysis...")

	for _, node := range program.Statements {
		if setNode, ok := node.(SetNode); ok {

			// If they are assigning a variable to another variable (Identifier)
			if setNode.ValueType == TokenIdent {
				// Check if the variable exists in memory!
				if !a.SymbolTable[setNode.Value] {
					fmt.Printf("\n❌ AI-Safe Error: You are trying to set '%s' to '%s', but '%s' is not defined.\n", setNode.Variable, setNode.Value, setNode.Value)
					fmt.Printf("💡 Fix: If '%s' is text, put quotes around it like \"%s\". If it is a number, write just the digits.\n\n", setNode.Value, setNode.Value)
					return false // Analysis Failed!
				}
			}

			// Register the new variable in the Symbol Table
			a.SymbolTable[setNode.Variable] = true
		}
	}

	fmt.Println("✅ Semantic Analysis Passed: Code is safe and logical!")
	return true
}

// ==========================================
// 5. RUN THE COMPILER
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

	analyzer := NewAnalyzer()
	isSafe := analyzer.Analyze(program)

	if !isSafe {
		os.Exit(1) // Stop execution if code is unsafe
	}

	fmt.Println("\n--- Execution Ready ---")
	for _, statement := range program.Statements {
		fmt.Println(statement.PrintNode())
	}
}
