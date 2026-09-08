package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"
)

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
		for unicode.IsSpace(l.ch) {
			l.readChar()
		}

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

		p.nextToken()
		return nil
	}
}

func (p *Parser) parseTaskStatement() Node {
	p.nextToken()
	stmt := TaskNode{Name: p.curToken.Literal}
	p.nextToken()
	return stmt
}

func (p *Parser) parseSetStatement() Node {
	stmt := SetNode{}
	p.nextToken()
	stmt.Variable = p.curToken.Literal
	p.nextToken()
	p.nextToken()

	stmt.LeftVal = p.curToken.Literal
	p.nextToken()

	if p.curToken.Type == TokenPlus || p.curToken.Type == TokenMinus || p.curToken.Type == TokenMult || p.curToken.Type == TokenDiv {
		stmt.Operator = p.curToken.Literal
		p.nextToken()
		stmt.RightVal = p.curToken.Literal
		p.nextToken()
	}
	return stmt
}

func (p *Parser) parseShowStatement() Node {
	p.nextToken()
	stmt := ShowNode{Variable: p.curToken.Literal}
	p.nextToken()
	return stmt
}

func (p *Parser) parseIfStatement() Node {
	stmt := IfNode{}
	p.nextToken()
	stmt.LeftVar = p.curToken.Literal
	p.nextToken()
	stmt.Operator = p.curToken.Literal
	p.nextToken()
	stmt.RightVal = p.curToken.Literal
	p.nextToken()

	for p.curToken.Type != TokenEnd && p.curToken.Type != TokenEOF {
		if bodyStmt := p.parseStatement(); bodyStmt != nil {
			stmt.Body = append(stmt.Body, bodyStmt)
		}
	}
	p.nextToken()
	return stmt
}

type Environment struct {
	store  map[string]string
	parent *Environment
}

func NewEnvironment(parent *Environment) *Environment {
	return &Environment{store: make(map[string]string), parent: parent}
}

func (e *Environment) Get(name string) (string, bool) {
	val, exists := e.store[name]
	if exists {
		return val, true
	}
	if e.parent != nil {
		return e.parent.Get(name)
	}
	return "", false
}

func (e *Environment) Set(name, value string) {
	e.store[name] = value
}

type Interpreter struct {
	Env *Environment
}

func NewInterpreter(env *Environment) *Interpreter {
	return &Interpreter{Env: env}
}

func (i *Interpreter) resolveValue(val string) string {
	if memVal, exists := i.Env.Get(val); exists {
		return memVal
	}
	return val
}

func (i *Interpreter) Execute(program *Program) {
	for _, node := range program.Statements {
		i.executeNode(node)
	}
}

func (i *Interpreter) executeNode(node Node) {
	switch stmt := node.(type) {
	case SetNode:
		leftStr := i.resolveValue(stmt.LeftVal)
		if stmt.Operator == "" {
			i.Env.Set(stmt.Variable, leftStr)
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
			i.Env.Set(stmt.Variable, strconv.Itoa(result))
		}

	case ShowNode:
		val, exists := i.Env.Get(stmt.Variable)
		if exists {
			fmt.Printf("Output > %s = %s\n", stmt.Variable, val)
		} else {
			fmt.Printf("Memory Error: '%s' is not defined in this scope.\n", stmt.Variable)
		}

	case IfNode:
		leftValStr := i.resolveValue(stmt.LeftVar)
		leftVal, _ := strconv.Atoi(leftValStr)
		rightValStr := i.resolveValue(stmt.RightVal)
		rightVal, _ := strconv.Atoi(rightValStr)

		if stmt.Operator == ">" && leftVal > rightVal {
			innerEnv := NewEnvironment(i.Env)
			previousEnv := i.Env
			i.Env = innerEnv
			for _, bodyNode := range stmt.Body {
				i.executeNode(bodyNode)
			}
			i.Env = previousEnv
		}
	}
}

func StartREPL() {
	scanner := bufio.NewScanner(os.Stdin)
	env := NewEnvironment(nil)
	interpreter := NewInterpreter(env)

	fmt.Println("Welcome to Engo Interactive REPL!")
	fmt.Println("Type your Engo commands below (e.g., 'Set x to 50' or 'Show x'). Type 'exit' to quit.\n")

	for {
		fmt.Print("engo> ")
		scanned := scanner.Scan()
		if !scanned {
			break
		}

		line := scanner.Text()
		if strings.TrimSpace(line) == "exit" {
			fmt.Println("Goodbye!")
			break
		}
		if strings.TrimSpace(line) == "" {
			continue
		}

		lexer := NewLexer(line)
		parser := NewParser(lexer)
		program := parser.ParseProgram()
		interpreter.Execute(program)
	}
	if err := scanner.Err(); err != nil {
		fmt.Printf("Scanner error: %v\n", err)
	}
}

func main() {
	if len(os.Args) > 1 {
		filename := os.Args[1]
		fileBytes, err := os.ReadFile(filename)
		if err != nil {
			fmt.Printf("Error reading file: %s\n", filename)
			return
		}

		lexer := NewLexer(string(fileBytes))
		parser := NewParser(lexer)
		program := parser.ParseProgram()

		globalEnv := NewEnvironment(nil)
		interpreter := NewInterpreter(globalEnv)

		fmt.Printf("\n Running Engo File: %s...", filename)
		interpreter.Execute(program)
	} else {
		StartREPL()
	}
}
