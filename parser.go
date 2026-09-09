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
	// Read two tokens so both curToken and peekToken are populated
	p.nextToken()
	p.nextToken()
	return p
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.l.NextToken()
}

// ParseProgram initializes the Top-Down structure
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

// Syntax-Directed Translation (SDT) Context Check
func (p *Parser) parseStatement() Statement {
	switch p.curToken.Type {
	case CREATE_VAR:
		return p.parseVarDeclaration()
	case LOOP_START:
		return p.parseLoopBlock()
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

	// Fast-forward to the end of the expression for Phase 2 basic tree building
	for p.curToken.Type != DELIMITER && p.curToken.Type != EOF {
		p.nextToken()
	}
	return stmt
}

func (p *Parser) parseLoopBlock() *LoopBlockNode {
	stmt := &LoopBlockNode{Token: p.curToken}

	// Skip to delimiter to represent panic mode recovery for unimplemented logic
	p.panicModeRecovery()
	return stmt
}

// Panic Mode Error Recovery: Prevents crashes by jumping to next '.' or '\n'
func (p *Parser) panicModeRecovery() {
	for p.curToken.Type != DELIMITER && p.curToken.Type != EOF {
		p.nextToken()
	}
}
