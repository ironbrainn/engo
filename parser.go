package main

import "fmt"

type Parser struct {
	l         *Lexer
	curToken  Token
	peekToken Token
	Errors    []string
}

func NewParser(l *Lexer) *Parser {
	p := &Parser{
		l:      l,
		Errors: []string{},
	}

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
	switch p.curToken.Type {
	case CREATE_VAR:
		stmt := p.parseVarDeclaration()
		if stmt == nil {
			return nil // Explicitly return nil interface to prevent crash
		}
		return stmt
	case LOOP_START:
		stmt := p.parseLoopBlock()
		if stmt == nil {
			return nil
		}
		return stmt
	case DELIMITER:
		return nil // Ignore empty lines/periods
	default:
		// Panic Mode Error Recovery Trigger
		p.Errors = append(p.Errors, fmt.Sprintf("invalid English context at '%s'", p.curToken.Literal))
		p.panicModeRecovery()
		return nil
	}
}

func (p *Parser) parseVarDeclaration() *VarDeclarationNode {
	stmt := &VarDeclarationNode{Token: p.curToken}
	p.nextToken()

	if p.curToken.Type == IDENT {
		stmt.Name = p.curToken.Literal
	} else {
		p.Errors = append(p.Errors, "expected variable name after creation command")
		p.panicModeRecovery()
		return nil
	}

	for p.curToken.Type != DELIMITER && p.curToken.Type != EOF {
		p.nextToken()
	}
	return stmt
}

func (p *Parser) parseLoopBlock() *LoopBlockNode {
	stmt := &LoopBlockNode{Token: p.curToken}

	p.panicModeRecovery()
	return stmt
}

func (p *Parser) panicModeRecovery() {
	for p.curToken.Type != DELIMITER && p.curToken.Type != EOF {
		p.nextToken()
	}
}
