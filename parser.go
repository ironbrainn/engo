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

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.l.NextToken()
}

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
	LOOP_START := 0
	switch p.curToken.Type {
	case CREATE_VAR:
		return p.parseVarDeclaration()
	case LOOP_START:
		return p.parseLoopBlock()
	case IF_CONDITION:
		return p.parseIfCondition()
	case DELIMITER:
		return nil
	default:
		p.Errors = append(p.Errors, fmt.Sprintf("invalid english context at '%s'", p.curToken.Literal))
		p.panicModeRecovery()
		return nil
	}
}

func (p *Parser) parseVarDeclaration() *VarDeclarationNode {
	stmt := &VarDeclarationNode{Token: p.curToken}

	if !p.expectPeek(IDENT) {
		p.Errors = append(p.Errors, "expected variable name after creation command")
		return nil
	}
	stmt.Name = p.curToken.Literal

	if p.peekToken.Type == ASSIGN {
		p.nextToken()
		p.nextToken()

		stmt.Value = p.parseExpression(LOWEST)
	}

	for p.curToken.Type != DELIMITER && p.curToken.Type != EOF {
		p.nextToken()
	}
	return stmt
}

func (p *Parser) parseLoopBlock() Statement { // Changed return type to Statement interface
	stmt := &LoopBlockNode{Token: p.curToken}
	p.nextToken()

	stmt.Condition = p.parseExpression(LOWEST)

	if p.peekToken.Type == DELIMITER {
		p.nextToken()
	}
	p.nextToken()

	stmt.Body = []Statement{}
	for p.curToken.Type != END_BLOCK && p.curToken.Type != EOF {
		bodyStmt := p.parseStatement()
		if bodyStmt != nil {
			stmt.Body = append(stmt.Body, bodyStmt)
		}
		p.nextToken()
	}

	if p.curToken.Type == END_BLOCK {
		p.nextToken()
	}

	return stmt
}

func (p *Parser) parseIfCondition() Statement { // Changed return type to Statement interface
	stmt := &IfConditionNode{Token: p.curToken}
	p.nextToken()

	stmt.Condition = p.parseExpression(LOWEST)

	if p.peekToken.Type == DELIMITER {
		p.nextToken()
	}
	p.nextToken()

	stmt.Consequent = []Statement{}
	for p.curToken.Type != END_BLOCK && p.curToken.Type != EOF {
		conseqStmt := p.parseStatement()
		if conseqStmt != nil {
			stmt.Consequent = append(stmt.Consequent, conseqStmt)
		}
		p.nextToken()
	}

	if p.curToken.Type == END_BLOCK {
		p.nextToken()
	}

	return stmt
}

func (p *Parser) parseExpression(precedence int) Expression {
	prefix := p.prefixParseFns[p.curToken.Type]
	if prefix == nil {
		p.Errors = append(p.Errors, fmt.Sprintf("no prefix parse function for %s found", p.curToken.Type))
		return nil
	}
	leftExp := prefix()

	for p.peekToken.Type != DELIMITER && precedence < p.peekPrecedence() {
		infix := p.infixParseFns[p.peekToken.Type]
		if infix == nil {
			return leftExp
		}
		p.nextToken()
		leftExp = infix(leftExp)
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
		p.Errors = append(p.Errors, fmt.Sprintf("could not parse %q as integer", p.curToken.Literal))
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
