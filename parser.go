package main

import (
	"fmt"
	"strconv"
)

const (
	_ int = iota
	LOWEST
	EQUALS
	LESSGREATER
	SUM
	PRODUCT
)

var precedences = map[TokenType]int{
	EQUAL:        EQUALS,
	GREATER_THAN: LESSGREATER,
	LESS_THAN:    LESSGREATER,
	PLUS:         SUM,
	MINUS:        SUM,
	MULTIPLY:     PRODUCT,
	DIVIDE:       PRODUCT,
}

type Parser struct {
	l         *Lexer
	curToken  Token
	peekToken Token
	Errors    []string

	// Incomplete is true when the input ended inside an unclosed block.
	// The REPL uses it to ask for more lines instead of reporting an error.
	Incomplete bool

	prefixParseFns map[TokenType]func() Expression
	infixParseFns  map[TokenType]func(Expression) Expression
}

func NewParser(l *Lexer) *Parser {
	p := &Parser{
		l:      l,
		Errors: []string{},
	}
	p.prefixParseFns = make(map[TokenType]func() Expression)
	p.prefixParseFns[IDENT] = p.parseIdentifier
	p.prefixParseFns[NUMBER] = p.parseIntegerLiteral
	p.prefixParseFns[STRING] = p.parseStringLiteral

	p.infixParseFns = make(map[TokenType]func(Expression) Expression)
	p.infixParseFns[PLUS] = p.parseInfixExpression
	p.infixParseFns[MINUS] = p.parseInfixExpression
	p.infixParseFns[MULTIPLY] = p.parseInfixExpression
	p.infixParseFns[DIVIDE] = p.parseInfixExpression
	p.infixParseFns[EQUAL] = p.parseInfixExpression
	p.infixParseFns[GREATER_THAN] = p.parseInfixExpression
	p.infixParseFns[LESS_THAN] = p.parseInfixExpression

	p.nextToken()
	p.nextToken()
	return p
}

// errorAt records an error that points at a source position.
func (p *Parser) errorAt(tok Token, format string, args ...interface{}) {
	p.Errors = append(p.Errors, fmt.Sprintf("line %d:%d: %s", tok.Line, tok.Col, fmt.Sprintf(format, args...)))
}

// describe renders a token for use inside an error message.
func describe(t Token) string {
	switch {
	case t.Type == EOF:
		return "the end of the file"
	case t.Type == DELIMITER && t.Literal == "\n":
		return "the end of the line"
	case t.Type == ILLEGAL && t.Literal == "unterminated string":
		return "an unterminated string"
	}
	return fmt.Sprintf("'%s'", t.Literal)
}

func closerText(t TokenType) string {
	switch t {
	case END_CHECK:
		return "end check"
	case END_REPEAT:
		return "end repeat"
	}
	return "stop here"
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.l.NextToken()
}

// Invariant: every parseXxx statement function returns with curToken on the
// LAST token of the statement (its terminating delimiter, or EOF).
func (p *Parser) ParseProgram() *Program {
	program := &Program{}
	program.Statements = []Statement{}

	for p.curToken.Type != EOF {
		stmt := p.parseStatement()
		if stmt != nil {
			program.Statements = append(program.Statements, stmt)
		}
		p.nextToken()
	}
	return program
}

func (p *Parser) parseStatement() Statement {
	switch p.curToken.Type {
	case CREATE_VAR:
		return p.parseVarDeclaration()
	case LOOP_START, LOOP_UNTIL:
		return p.parseLoopBlock()
	case IF_CONDITION:
		return p.parseIfCondition()
	case SHOW:
		return p.parseShow()
	case IDENT:
		if p.peekToken.Type == ASSIGN {
			return p.parseAssignment()
		}
		p.errorAt(p.curToken, "unexpected '%s'; to change a variable write: %s is now <value>.", p.curToken.Literal, p.curToken.Literal)
		p.panicModeRecovery()
		return nil
	case END_CHECK, END_REPEAT, END_BLOCK:
		p.errorAt(p.curToken, "'%s' has no matching block to close", p.curToken.Literal)
		p.panicModeRecovery()
		return nil
	case DELIMITER:
		return nil
	default:
		p.errorAt(p.curToken, "I don't understand %s at the start of a statement", describe(p.curToken))
		p.panicModeRecovery()
		return nil
	}
}

// endStatement requires the statement to end here (delimiter or EOF) and
// leaves curToken on that delimiter. Trailing junk is an error, not ignored.
func (p *Parser) endStatement() bool {
	if p.peekToken.Type == DELIMITER || p.peekToken.Type == EOF {
		p.nextToken()
		return true
	}
	p.errorAt(p.peekToken, "unexpected %s at the end of a statement (did you forget a '.'?)", describe(p.peekToken))
	p.panicModeRecovery()
	return false
}

func (p *Parser) parseVarDeclaration() Statement {
	stmt := &VarDeclarationNode{Token: p.curToken}

	if !p.expectPeek(IDENT) {
		p.errorAt(p.peekToken, "expected a variable name after '%s' but found %s", stmt.Token.Literal, describe(p.peekToken))
		p.panicModeRecovery()
		return nil
	}
	stmt.Name = p.curToken.Literal

	if p.peekToken.Type == ASSIGN {
		p.nextToken() // ASSIGN
		p.nextToken() // first token of the value
		stmt.Value = p.parseExpression(LOWEST)
		if stmt.Value == nil {
			p.panicModeRecovery()
			return nil
		}
	}

	if !p.endStatement() {
		return nil
	}
	return stmt
}

func (p *Parser) parseAssignment() Statement {
	stmt := &AssignStatement{Token: p.curToken, Name: p.curToken.Literal}
	p.nextToken() // ASSIGN
	p.nextToken() // first token of the value

	stmt.Value = p.parseExpression(LOWEST)
	if stmt.Value == nil {
		p.panicModeRecovery()
		return nil
	}
	if !p.endStatement() {
		return nil
	}
	return stmt
}

func (p *Parser) parseShow() Statement {
	stmt := &ShowStatement{Token: p.curToken}
	p.nextToken()

	stmt.Value = p.parseExpression(LOWEST)
	if stmt.Value == nil {
		p.panicModeRecovery()
		return nil
	}
	if !p.endStatement() {
		return nil
	}
	return stmt
}

func (p *Parser) parseLoopBlock() Statement {
	stmt := &LoopBlockNode{Token: p.curToken, Until: p.curToken.Type == LOOP_UNTIL}
	p.nextToken()

	stmt.Condition = p.parseExpression(LOWEST)
	if stmt.Condition == nil {
		p.panicModeRecovery()
		return nil
	}
	if !p.endStatement() { // the header sentence
		return nil
	}
	p.nextToken()

	body, ok := p.parseBlock(stmt.Token, END_REPEAT)
	if !ok {
		return nil
	}
	stmt.Body = body

	if !p.endStatement() { // the closing sentence
		return nil
	}
	return stmt
}

func (p *Parser) parseIfCondition() Statement {
	stmt := &IfConditionNode{Token: p.curToken}
	p.nextToken()

	stmt.Condition = p.parseExpression(LOWEST)
	if stmt.Condition == nil {
		p.panicModeRecovery()
		return nil
	}
	if !p.endStatement() {
		return nil
	}
	p.nextToken()

	body, ok := p.parseBlock(stmt.Token, END_CHECK)
	if !ok {
		return nil
	}
	stmt.Consequent = body

	if !p.endStatement() {
		return nil
	}
	return stmt
}

// parseBlock parses statements until the block's closer. "stop here" closes
// any block. On success curToken is the closer. A closer of the wrong kind or
// a missing closer is reported against the token that opened the block.
func (p *Parser) parseBlock(opener Token, closer TokenType) ([]Statement, bool) {
	body := []Statement{}
	for {
		switch p.curToken.Type {
		case EOF:
			p.Incomplete = true
			p.errorAt(opener, "the '%s' block opened here is never closed; finish it with '%s.'", opener.Literal, closerText(closer))
			return body, false
		case END_CHECK, END_REPEAT, END_BLOCK:
			if p.curToken.Type == closer || p.curToken.Type == END_BLOCK {
				return body, true
			}
			p.errorAt(p.curToken, "expected '%s' to close the '%s' block from line %d, but found '%s'",
				closerText(closer), opener.Literal, opener.Line, p.curToken.Literal)
			return body, false
		}
		if s := p.parseStatement(); s != nil {
			body = append(body, s)
		}
		p.nextToken()
	}
}

func (p *Parser) parseExpression(precedence int) Expression {
	prefix := p.prefixParseFns[p.curToken.Type]
	if prefix == nil {
		p.errorAt(p.curToken, "expected a value or a variable but found %s", describe(p.curToken))
		return nil
	}
	leftExp := prefix()
	if leftExp == nil {
		return nil
	}

	for p.peekToken.Type != DELIMITER && precedence < p.peekPrecedence() {
		infix := p.infixParseFns[p.peekToken.Type]
		if infix == nil {
			return leftExp
		}
		p.nextToken()
		leftExp = infix(leftExp)
		if leftExp == nil {
			return nil
		}
	}

	return leftExp
}

func (p *Parser) parseIdentifier() Expression {
	return &Identifier{Token: p.curToken, Value: p.curToken.Literal}
}

func (p *Parser) parseIntegerLiteral() Expression {
	lit := &IntegerLiteral{Token: p.curToken}
	value, err := strconv.ParseInt(p.curToken.Literal, 10, 64)
	if err != nil {
		p.errorAt(p.curToken, "could not parse %q as an integer (too large?)", p.curToken.Literal)
		return nil
	}
	lit.Value = value
	return lit
}

func (p *Parser) parseStringLiteral() Expression {
	return &StringLiteral{Token: p.curToken, Value: p.curToken.Literal}
}

func (p *Parser) parseInfixExpression(left Expression) Expression {
	expression := &InfixExpression{
		Token:    p.curToken,
		Operator: p.curToken.Literal,
		Left:     left,
	}

	precedence := p.curPrecedence()
	p.nextToken()
	expression.Right = p.parseExpression(precedence)
	if expression.Right == nil {
		return nil
	}

	return expression
}

func (p *Parser) peekPrecedence() int {
	if p, ok := precedences[p.peekToken.Type]; ok {
		return p
	}
	return LOWEST
}

func (p *Parser) curPrecedence() int {
	if p, ok := precedences[p.curToken.Type]; ok {
		return p
	}
	return LOWEST
}

func (p *Parser) expectPeek(t TokenType) bool {
	if p.peekToken.Type == t {
		p.nextToken()
		return true
	}
	return false
}

func (p *Parser) panicModeRecovery() {
	for p.curToken.Type != DELIMITER && p.curToken.Type != EOF {
		p.nextToken()
	}
}
