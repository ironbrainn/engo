// Package parser turns tokens into an AST using a Pratt parser.
package parser

import (
	"fmt"
	"strconv"
	"strings"

	"engo/internal/ast"
	"engo/internal/lexer"
	"engo/internal/token"
)

// Limits that keep hostile or runaway input from crashing the parser.
const (
	maxNesting = 1000 // deepest allowed nesting of blocks and expressions
	maxErrors  = 50   // stop collecting errors after this many
)

// Binding powers, lowest to highest. `not` sits between `and` and the
// comparisons, so "not x equals 5" means "not (x equals 5)".
const (
	_ int = iota
	precLowest
	precOr
	precAnd
	precNot
	precEquals
	precCompare
	precSum
	precProduct
	precPrefix
)

var precedences = map[token.Type]int{
	token.OR:            precOr,
	token.AND:           precAnd,
	token.EQUAL:         precEquals,
	token.NOT_EQUAL:     precEquals,
	token.GREATER_THAN:  precCompare,
	token.LESS_THAN:     precCompare,
	token.GREATER_EQUAL: precCompare,
	token.LESS_EQUAL:    precCompare,
	token.PLUS:          precSum,
	token.MINUS:         precSum,
	token.MULTIPLY:      precProduct,
	token.DIVIDE:        precProduct,
	token.MODULO:        precProduct,
}

// operators maps an operator token to its canonical spelling in the AST.
var operators = map[token.Type]string{
	token.OR:            "or",
	token.AND:           "and",
	token.EQUAL:         "==",
	token.NOT_EQUAL:     "!=",
	token.GREATER_THAN:  ">",
	token.LESS_THAN:     "<",
	token.GREATER_EQUAL: ">=",
	token.LESS_EQUAL:    "<=",
	token.PLUS:          "+",
	token.MINUS:         "-",
	token.MULTIPLY:      "*",
	token.DIVIDE:        "/",
	token.MODULO:        "%",
}

type Parser struct {
	l         *lexer.Lexer
	curToken  token.Token
	peekToken token.Token
	Errors    []string

	// Incomplete is true when the input ended inside an unclosed block and
	// nothing else was wrong. The REPL uses it to ask for more lines instead
	// of reporting an error.
	Incomplete bool

	depth           int // current nesting of blocks + expressions
	nestingReported bool
	blockDepth      int // how many blocks we are inside (0 = top level)
	funcDepth       int // how many function bodies we are inside

	prefixParseFns map[token.Type]func() ast.Expression
	infixParseFns  map[token.Type]func(ast.Expression) ast.Expression
}

func New(l *lexer.Lexer) *Parser {
	p := &Parser{
		l:      l,
		Errors: []string{},
	}
	p.prefixParseFns = map[token.Type]func() ast.Expression{
		token.IDENT:   p.parseIdentifier,
		token.NUMBER:  p.parseIntegerLiteral,
		token.FLOAT:   p.parseFloatLiteral,
		token.STRING:  p.parseStringLiteral,
		token.TRUE:    p.parseBooleanLiteral,
		token.FALSE:   p.parseBooleanLiteral,
		token.NOTHING: p.parseNothingLiteral,
		token.MINUS:   p.parsePrefixExpression,
		token.NOT:     p.parsePrefixExpression,
		token.LPAREN:  p.parseGroupedExpression,
		token.CALL:    p.parseCallExpression,
	}

	p.infixParseFns = make(map[token.Type]func(ast.Expression) ast.Expression)
	for tt := range operators {
		p.infixParseFns[tt] = p.parseInfixExpression
	}

	p.nextToken()
	p.nextToken()
	return p
}

// errorAt records an error that points at a source position. After maxErrors
// it records one final note and ignores the rest.
func (p *Parser) errorAt(tok token.Token, format string, args ...interface{}) {
	if len(p.Errors) > maxErrors {
		return
	}
	if len(p.Errors) == maxErrors {
		p.Errors = append(p.Errors, "too many errors; fix the ones above first")
		return
	}
	p.Errors = append(p.Errors, fmt.Sprintf("line %d:%d: %s", tok.Line, tok.Col, fmt.Sprintf(format, args...)))
}

// describe renders a token for use inside an error message.
func describe(t token.Token) string {
	switch {
	case t.Type == token.EOF:
		return "the end of the file"
	case t.Type == token.DELIMITER && t.Literal == "\n":
		return "the end of the line"
	case t.Type == token.ILLEGAL && t.Literal == "unterminated string":
		return "an unterminated string"
	}
	return fmt.Sprintf("'%s'", t.Literal)
}

func closerText(t token.Type) string {
	switch t {
	case token.END_CHECK:
		return "end check"
	case token.END_REPEAT:
		return "end repeat"
	case token.END_DEFINE:
		return "end define"
	}
	return "stop here"
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.l.NextToken()
}

// enter/leave bound recursion depth so deeply nested input becomes an error
// instead of exhausting the Go stack.
func (p *Parser) enter() bool {
	p.depth++
	if p.depth > maxNesting {
		p.depth--
		if !p.nestingReported {
			p.nestingReported = true
			p.errorAt(p.curToken, "this is nested too deeply (limit %d levels)", maxNesting)
		}
		return false
	}
	return true
}

func (p *Parser) leave() { p.depth-- }

// Invariant: every parseXxx statement function returns with curToken on the
// LAST token of the statement (its terminating delimiter, or EOF).
func (p *Parser) ParseProgram() *ast.Program {
	program := &ast.Program{}
	program.Statements = []ast.Statement{}

	for p.curToken.Type != token.EOF && len(p.Errors) <= maxErrors {
		stmt := p.parseStatement()
		if stmt != nil {
			program.Statements = append(program.Statements, stmt)
		}
		p.nextToken()
	}
	return program
}

func (p *Parser) parseStatement() ast.Statement {
	switch p.curToken.Type {
	case token.CREATE_VAR:
		return p.parseVarDeclaration()
	case token.LOOP_START, token.LOOP_UNTIL:
		return p.parseLoopBlock()
	case token.IF_CONDITION:
		return p.parseIfCondition()
	case token.SHOW:
		return p.parseShow()
	case token.DEFINE:
		return p.parseFunctionDefinition()
	case token.GIVE_BACK:
		return p.parseGiveBack()
	case token.CALL:
		return p.parseCallStatement()
	case token.IDENT:
		if p.peekToken.Type == token.ASSIGN {
			return p.parseAssignment()
		}
		p.errorAt(p.curToken, "unexpected '%s'; to change a variable write: %s is now <value>.", p.curToken.Literal, p.curToken.Literal)
		p.panicModeRecovery()
		return nil
	case token.ELSE, token.ELSE_IF:
		p.errorAt(p.curToken, "'%s' has no matching 'check if' (a check can have only one 'otherwise', and it must come last)", p.curToken.Literal)
		p.panicModeRecovery()
		return nil
	case token.END_CHECK, token.END_REPEAT, token.END_DEFINE, token.END_BLOCK:
		p.errorAt(p.curToken, "'%s' has no matching block to close", p.curToken.Literal)
		p.panicModeRecovery()
		return nil
	case token.DELIMITER:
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
	if p.peekToken.Type == token.DELIMITER || p.peekToken.Type == token.EOF {
		p.nextToken()
		return true
	}
	p.errorAt(p.peekToken, "unexpected %s at the end of a statement (did you forget a '.'?)", describe(p.peekToken))
	p.panicModeRecovery()
	return false
}

// expectName consumes an identifier from the peek position, or records why it
// couldn't (a reserved word, or something that isn't a name at all).
func (p *Parser) expectName(what, after string) bool {
	if p.expectPeek(token.IDENT) {
		return true
	}
	if token.IsKeyword(p.peekToken.Literal) {
		p.errorAt(p.peekToken, "'%s' is a reserved word and can't be used as %s", p.peekToken.Literal, what)
	} else {
		p.errorAt(p.peekToken, "expected %s after '%s' but found %s", what, after, describe(p.peekToken))
	}
	return false
}

func (p *Parser) peekIsWith() bool {
	return p.peekToken.Type == token.IDENT && strings.EqualFold(p.peekToken.Literal, "with")
}

func (p *Parser) parseVarDeclaration() ast.Statement {
	stmt := &ast.VarDeclarationNode{Token: p.curToken}

	if !p.expectName("a variable name", stmt.Token.Literal) {
		p.panicModeRecovery()
		return nil
	}
	stmt.Name = p.curToken.Literal

	if p.peekToken.Type == token.ASSIGN {
		p.nextToken() // ASSIGN
		p.nextToken() // first token of the value
		stmt.Value = p.parseExpression(precLowest)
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

func (p *Parser) parseAssignment() ast.Statement {
	stmt := &ast.AssignStatement{Token: p.curToken, Name: p.curToken.Literal}
	p.nextToken() // ASSIGN
	p.nextToken() // first token of the value

	stmt.Value = p.parseExpression(precLowest)
	if stmt.Value == nil {
		p.panicModeRecovery()
		return nil
	}
	if !p.endStatement() {
		return nil
	}
	return stmt
}

func (p *Parser) parseShow() ast.Statement {
	stmt := &ast.ShowStatement{Token: p.curToken}
	p.nextToken()

	stmt.Value = p.parseExpression(precLowest)
	if stmt.Value == nil {
		p.panicModeRecovery()
		return nil
	}
	if !p.endStatement() {
		return nil
	}
	return stmt
}

// parseFunctionDefinition parses "define name [with a and b]. ... end define."
// A definition in the wrong place is still parsed in full (so the parser
// stays in sync with the source) and then dropped with an error.
func (p *Parser) parseFunctionDefinition() ast.Statement {
	stmt := &ast.FunctionDefinition{Token: p.curToken}
	misplaced := p.blockDepth > 0

	if !p.expectName("a function name", stmt.Token.Literal) {
		p.panicModeRecovery()
		return nil
	}
	stmt.Name = p.curToken.Literal

	if p.peekIsWith() {
		p.nextToken() // 'with'
		for {
			if !p.expectName("a parameter name", "with") {
				p.panicModeRecovery()
				return nil
			}
			name := p.curToken.Literal
			for _, existing := range stmt.Params {
				if existing == name {
					p.errorAt(p.curToken, "the parameter '%s' appears twice in '%s'", name, stmt.Name)
				}
			}
			stmt.Params = append(stmt.Params, name)
			if p.peekToken.Type != token.AND {
				break
			}
			p.nextToken() // 'and'
		}
	}

	if !p.endStatement() {
		return nil
	}
	p.nextToken()

	p.funcDepth++
	body, ok := p.parseBlock(stmt.Token, token.END_DEFINE)
	p.funcDepth--
	if !ok {
		return nil
	}
	stmt.Body = body

	if !p.endStatement() {
		return nil
	}
	if misplaced {
		p.errorAt(stmt.Token, "functions can only be defined at the top level of a program, not inside a block or another function")
		return nil
	}
	return stmt
}

func (p *Parser) parseGiveBack() ast.Statement {
	stmt := &ast.GiveBackStatement{Token: p.curToken}
	misplaced := p.funcDepth == 0

	if p.peekToken.Type != token.DELIMITER && p.peekToken.Type != token.EOF {
		p.nextToken()
		stmt.Value = p.parseExpression(precLowest)
		if stmt.Value == nil {
			p.panicModeRecovery()
			return nil
		}
	}
	if !p.endStatement() {
		return nil
	}
	if misplaced {
		p.errorAt(stmt.Token, "'give back' can only be used inside a function (define ... end define)")
		return nil
	}
	return stmt
}

// parseCallStatement handles a call used as a statement: "call greet with x."
func (p *Parser) parseCallStatement() ast.Statement {
	tok := p.curToken
	expr := p.parseExpression(precLowest)
	if expr == nil {
		p.panicModeRecovery()
		return nil
	}
	call, ok := expr.(*ast.CallExpression)
	if !ok {
		p.errorAt(tok, "only the call itself can be a statement; to use its result, put it in 'show' or a variable")
		p.panicModeRecovery()
		return nil
	}
	if !p.endStatement() {
		return nil
	}
	return &ast.ExpressionStatement{Token: tok, Expression: call}
}

func (p *Parser) parseLoopBlock() ast.Statement {
	stmt := &ast.LoopBlockNode{Token: p.curToken, Until: p.curToken.Type == token.LOOP_UNTIL}
	p.nextToken()

	stmt.Condition = p.parseExpression(precLowest)
	if stmt.Condition == nil {
		p.panicModeRecovery()
		return nil
	}
	if !p.endStatement() { // the header sentence
		return nil
	}
	p.nextToken()

	body, ok := p.parseBlock(stmt.Token, token.END_REPEAT)
	if !ok {
		return nil
	}
	stmt.Body = body

	if !p.endStatement() { // the closing sentence
		return nil
	}
	return stmt
}

func (p *Parser) parseIfCondition() ast.Statement {
	chain := p.parseIfChain()
	if chain == nil {
		return nil
	}
	if !p.endStatement() { // the single closing sentence for the whole chain
		return nil
	}
	return chain
}

// parseIfChain parses "check if ..." (or "otherwise check if ...") plus any
// following otherwise-branches, and returns with curToken on the closer. The
// whole chain shares one closing sentence, which the caller consumes.
func (p *Parser) parseIfChain() *ast.IfConditionNode {
	stmt := &ast.IfConditionNode{Token: p.curToken}
	p.nextToken()

	stmt.Condition = p.parseExpression(precLowest)
	if stmt.Condition == nil {
		p.panicModeRecovery()
		return nil
	}
	if !p.endStatement() {
		return nil
	}
	p.nextToken()

	body, ok := p.parseBlock(stmt.Token, token.END_CHECK, token.ELSE, token.ELSE_IF)
	if !ok {
		return nil
	}
	stmt.Consequent = body

	switch p.curToken.Type {
	case token.ELSE:
		opener := p.curToken
		if !p.endStatement() {
			return nil
		}
		p.nextToken()
		alt, ok := p.parseBlock(opener, token.END_CHECK)
		if !ok {
			return nil
		}
		stmt.Alternative = alt
	case token.ELSE_IF:
		nested := p.parseIfChain()
		if nested == nil {
			return nil
		}
		stmt.Alternative = []ast.Statement{nested}
	}
	return stmt
}

// parseBlock parses statements until the block's closer (or one of the extra
// stop tokens). "stop here" closes any block. On success curToken is the token
// that stopped the block. A closer of the wrong kind or a missing closer is
// reported against the token that opened the block.
func (p *Parser) parseBlock(opener token.Token, closer token.Type, extra ...token.Type) ([]ast.Statement, bool) {
	body := []ast.Statement{}
	if !p.enter() {
		return body, false
	}
	defer p.leave()
	p.blockDepth++
	defer func() { p.blockDepth-- }()

	for {
		t := p.curToken.Type
		switch {
		case t == token.EOF:
			// Unfinished input (the REPL should ask for more lines) only if
			// nothing else has already gone wrong; a real error comes first.
			if len(p.Errors) == 0 {
				p.Incomplete = true
			}
			p.errorAt(opener, "the '%s' block opened here is never closed; finish it with '%s.'", opener.Literal, closerText(closer))
			return body, false
		case t == closer || t == token.END_BLOCK || contains(extra, t):
			return body, true
		case t == token.END_CHECK || t == token.END_REPEAT || t == token.END_DEFINE:
			p.errorAt(p.curToken, "expected '%s' to close the '%s' block from line %d, but found '%s'",
				closerText(closer), opener.Literal, opener.Line, p.curToken.Literal)
			return body, false
		}
		if len(p.Errors) > maxErrors {
			return body, false
		}
		s := p.parseStatement()
		if s != nil {
			body = append(body, s)
		} else if isCloser(p.curToken.Type) {
			// A nested block stopped on a closer it couldn't use. It may well
			// belong to THIS block, so look at it again instead of skipping it;
			// that way one mistake produces one error, not a cascade.
			continue
		}
		p.nextToken()
	}
}

func isCloser(t token.Type) bool {
	return t == token.END_CHECK || t == token.END_REPEAT || t == token.END_DEFINE || t == token.END_BLOCK
}

func contains(list []token.Type, t token.Type) bool {
	for _, x := range list {
		if x == t {
			return true
		}
	}
	return false
}

func (p *Parser) parseExpression(precedence int) ast.Expression {
	if !p.enter() {
		return nil
	}
	defer p.leave()

	prefix := p.prefixParseFns[p.curToken.Type]
	if prefix == nil {
		p.errorAt(p.curToken, "expected a value or a variable but found %s", describe(p.curToken))
		return nil
	}
	leftExp := prefix()
	if leftExp == nil {
		return nil
	}

	for p.peekToken.Type != token.DELIMITER && precedence < p.peekPrecedence() {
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

func (p *Parser) parseIdentifier() ast.Expression {
	return &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
}

func (p *Parser) parseIntegerLiteral() ast.Expression {
	lit := &ast.IntegerLiteral{Token: p.curToken}
	value, err := strconv.ParseInt(p.curToken.Literal, 10, 64)
	if err != nil {
		p.errorAt(p.curToken, "the number %s is too large", p.curToken.Literal)
		return nil
	}
	lit.Value = value
	return lit
}

func (p *Parser) parseFloatLiteral() ast.Expression {
	lit := &ast.FloatLiteral{Token: p.curToken}
	value, err := strconv.ParseFloat(p.curToken.Literal, 64)
	if err != nil {
		p.errorAt(p.curToken, "the number %s is too large", p.curToken.Literal)
		return nil
	}
	lit.Value = value
	return lit
}

func (p *Parser) parseStringLiteral() ast.Expression {
	return &ast.StringLiteral{Token: p.curToken, Value: p.curToken.Literal}
}

func (p *Parser) parseBooleanLiteral() ast.Expression {
	return &ast.BooleanLiteral{Token: p.curToken, Value: p.curToken.Type == token.TRUE}
}

func (p *Parser) parseNothingLiteral() ast.Expression {
	return &ast.NothingLiteral{Token: p.curToken}
}

// parsePrefixExpression handles unary minus and `not`.
func (p *Parser) parsePrefixExpression() ast.Expression {
	expr := &ast.PrefixExpression{Token: p.curToken}
	prec := precPrefix
	if p.curToken.Type == token.NOT {
		expr.Operator = "not"
		prec = precNot
	} else {
		expr.Operator = "-"
	}
	p.nextToken()
	expr.Right = p.parseExpression(prec)
	if expr.Right == nil {
		return nil
	}
	return expr
}

func (p *Parser) parseGroupedExpression() ast.Expression {
	open := p.curToken
	p.nextToken()
	exp := p.parseExpression(precLowest)
	if exp == nil {
		return nil
	}
	if !p.expectPeek(token.RPAREN) {
		p.errorAt(open, "this '(' is never closed; expected ')' but found %s", describe(p.peekToken))
		return nil
	}
	return exp
}

// parseCallExpression parses "call name [with arg and arg ...]".
//
// `and` separates arguments, so each argument is parsed just above `and`'s
// binding power: an argument can't contain a bare `and`/`or` (use parentheses),
// and a nested call as an argument needs parentheses too, because an inner
// call would otherwise swallow the remaining `and`-separated arguments.
func (p *Parser) parseCallExpression() ast.Expression {
	call := &ast.CallExpression{Token: p.curToken}
	if !p.expectName("a function name", "call") {
		return nil
	}
	call.Name = p.curToken.Literal

	if p.peekIsWith() {
		p.nextToken() // 'with'
		for {
			p.nextToken()
			arg := p.parseExpression(precAnd)
			if arg == nil {
				return nil
			}
			call.Arguments = append(call.Arguments, arg)
			if p.peekToken.Type != token.AND {
				break
			}
			p.nextToken() // 'and'
		}
	}
	return call
}

func (p *Parser) parseInfixExpression(left ast.Expression) ast.Expression {
	expression := &ast.InfixExpression{
		Token:    p.curToken,
		Operator: operators[p.curToken.Type],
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
	if prec, ok := precedences[p.peekToken.Type]; ok {
		return prec
	}
	return precLowest
}

func (p *Parser) curPrecedence() int {
	if prec, ok := precedences[p.curToken.Type]; ok {
		return prec
	}
	return precLowest
}

func (p *Parser) expectPeek(t token.Type) bool {
	if p.peekToken.Type == t {
		p.nextToken()
		return true
	}
	return false
}

func (p *Parser) panicModeRecovery() {
	for p.curToken.Type != token.DELIMITER && p.curToken.Type != token.EOF {
		p.nextToken()
	}
}
