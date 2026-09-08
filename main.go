package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"
)

// ==========================================
// PHASE 2: THE FRONTEND (Lexer)
// ==========================================
type TokenType string

const (
	TokenTask    TokenType = "TASK"
	TokenSet     TokenType = "SET"
	TokenTo      TokenType = "TO"
	TokenShow    TokenType = "SHOW"
	TokenIf      TokenType = "IF"
	TokenEnd     TokenType = "END"
	TokenGT      TokenType = ">"
	TokenPlus    TokenType = "+"
	TokenMinus   TokenType = "-"
	TokenMult    TokenType = "*"
	TokenDiv     TokenType = "/"
	TokenIdent   TokenType = "IDENTIFIER"
	TokenNum     TokenType = "NUMBER"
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
	for {
		// Skip spaces and newlines
		for unicode.IsSpace(l.ch) {
			l.readChar()
		}
		// Skip // Comments!
		if l.ch == '/' && l.readPosition < len(l.input) && l.input[l.readPosition] == '/' {
			for l.ch != '\n' && l.ch != 0 {
				l.readChar()
			}
			continue
		}
		break
	}
}

func (l *Lexer) NextToken() Token {
	l.skipWhitespace()
	var tok Token

	switch l.ch {
	case 0:
		tok = Token{Type: TokenEOF, Literal: ""}
	case '>':
		tok = Token{Type: TokenGT, Literal: ">"}
	case '+':
		tok = Token{Type: TokenPlus, Literal: "+"}
	case '-':
		tok = Token{Type: TokenMinus, Literal: "-"}
	case '*':
		tok = Token{Type: TokenMult, Literal: "*"}
	case '/':
		tok = Token{Type: TokenDiv, Literal: "/"}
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

func isLetter(ch rune) bool { return unicode.IsLetter(ch) || ch == '_' }
func isDigit(ch rune) bool  { return unicode.IsDigit(ch) }

func lookupKeyword(ident string) TokenType {
	switch strings.ToLower(ident) {
	case "task":
		return TokenTask
	case "set":
		return TokenSet
	case "to":
		return TokenTo
	case "show":
		return TokenShow
	case "if":
		return TokenIf
	case "end":
		return TokenEnd
	}
	return TokenIdent
}

// ==========================================
// PHASE 2: ABSTRACT SYNTAX TREE (AST)
// ==========================================
type Node interface{}
type Program struct{ Statements []Node }
type TaskNode struct{ Name string }
type SetNode struct {
	Variable string
	LeftVal  string
	Operator string
	RightVal string
}
type ShowNode struct{ Variable string }
type IfNode struct {
	LeftVar  string
	Operator string
	RightVal string
	Body     []Node
}

// ==========================================
// PHASE 2: THE FRONTEND (Strict Parser)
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
	// Strict Loop: Let parseStatement advance the tokens itself.
	for p.curToken.Type != TokenEOF {
		stmt := p.parseStatement()
		if stmt != nil {
			program.Statements = append(program.Statements, stmt)
		}
	}
	return program
}

func (p *Parser) parseStatement() Node {
	switch p.curToken.Type {
	case TokenTask:
		return p.parseTaskStatement()
	case TokenSet:
		return p.parseSetStatement()
	case TokenShow:
		return p.parseShowStatement()
	case TokenIf:
		return p.parseIfStatement()
	default:
		// If unrecognized, skip safely to prevent infinite loops
		p.nextToken()
		return nil
	}
}

func (p *Parser) parseTaskStatement() Node {
	p.nextToken() // skip Task
	stmt := TaskNode{Name: p.curToken.Literal}
	p.nextToken() // skip name
	return stmt
}

func (p *Parser) parseSetStatement() Node {
	stmt := SetNode{}
	p.nextToken() // skip Set
	stmt.Variable = p.curToken.Literal
	p.nextToken() // skip variable
	p.nextToken() // skip 'to'

	stmt.LeftVal = p.curToken.Literal
	p.nextToken() // skip LeftVal

	if p.curToken.Type == TokenPlus || p.curToken.Type == TokenMinus || p.curToken.Type == TokenMult || p.curToken.Type == TokenDiv {
		stmt.Operator = p.curToken.Literal
		p.nextToken() // skip operator
		stmt.RightVal = p.curToken.Literal
		p.nextToken() // skip RightVal
	}
	return stmt
}

func (p *Parser) parseShowStatement() Node {
	p.nextToken() // skip Show
	stmt := ShowNode{Variable: p.curToken.Literal}
	p.nextToken() // skip variable
	return stmt
}

func (p *Parser) parseIfStatement() Node {
	stmt := IfNode{}
	p.nextToken() // skip If
	stmt.LeftVar = p.curToken.Literal
	p.nextToken()
	stmt.Operator = p.curToken.Literal
	p.nextToken()
	stmt.RightVal = p.curToken.Literal
	p.nextToken()

	// Parse body strictly until End or EOF
	for p.curToken.Type != TokenEnd && p.curToken.Type != TokenEOF {
		if bodyStmt := p.parseStatement(); bodyStmt != nil {
			stmt.Body = append(stmt.Body, bodyStmt)
		}
	}
	p.nextToken() // skip End
	return stmt
}

// ==========================================
// PHASE 3: THE BACKEND (Tree-Walking Interpreter)
// ==========================================
type Interpreter struct {
	Memory map[string]string
}

func NewInterpreter() *Interpreter {
	return &Interpreter{Memory: make(map[string]string)}
}

func (i *Interpreter) resolveValue(val string) string {
	if memVal, exists := i.Memory[val]; exists {
		return memVal
	}
	return val
}

func (i *Interpreter) Execute(program *Program) {
	fmt.Println("\n--- ⚡ Running Engo Program ---")
	for _, node := range program.Statements {
		i.executeNode(node)
	}
	fmt.Println("------------------------------\n✅ Execution Complete.")
}

func (i *Interpreter) executeNode(node Node) {
	switch stmt := node.(type) {
	case SetNode:
		leftStr := i.resolveValue(stmt.LeftVal)
		if stmt.Operator == "" {
			i.Memory[stmt.Variable] = leftStr
		} else {
			rightStr := i.resolveValue(stmt.RightVal)
			leftNum, _ := strconv.Atoi(leftStr)
			rightNum, _ := strconv.Atoi(rightStr)

			var result int
			switch stmt.Operator {
			case "+":
				result = leftNum + rightNum
			case "-":
				result = leftNum - rightNum
			case "*":
				result = leftNum * rightNum
			case "/":
				result = leftNum / rightNum
			}
			i.Memory[stmt.Variable] = strconv.Itoa(result)
		}

	case ShowNode:
		val, exists := i.Memory[stmt.Variable]
		if exists {
			fmt.Printf("🖥️  Output > %s = %s\n", stmt.Variable, val)
		} else {
			fmt.Printf("❌ Runtime Error: '%s' is not defined.\n", stmt.Variable)
		}

	case IfNode:
		leftValStr := i.resolveValue(stmt.LeftVar)
		leftVal, _ := strconv.Atoi(leftValStr)
		rightValStr := i.resolveValue(stmt.RightVal)
		rightVal, _ := strconv.Atoi(rightValStr)

		if stmt.Operator == ">" && leftVal > rightVal {
			for _, bodyNode := range stmt.Body {
				i.executeNode(bodyNode)
			}
		}
	}
}

// ==========================================
// RUNNER
// ==========================================
func main() {
	fileBytes, err := os.ReadFile("main.eng")
	if err != nil {
		fmt.Println("Error reading main.eng file")
		return
	}

	lexer := NewLexer(string(fileBytes))
	parser := NewParser(lexer)
	program := parser.ParseProgram()

	interpreter := NewInterpreter()
	interpreter.Execute(program)
}
