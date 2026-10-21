// Package ast defines Engo's syntax tree.
//
// Operators are stored in canonical form ("+", "-", "*", "/", "%", "==", "!=",
// "<", ">", "<=", ">=", "and", "or", "not") no matter which English phrase the
// programmer wrote, so no later stage needs to know the phrases.
package ast

import (
	"bytes"

	"engo/internal/token"
)

type Node interface {
	TokenLiteral() string
	String() string
}

type Statement interface {
	Node
	statementNode()
}

type Expression interface {
	Node
	expressionNode()
}

type Program struct {
	Statements []Statement
}

func (p *Program) TokenLiteral() string {
	if len(p.Statements) > 0 {
		return p.Statements[0].TokenLiteral()
	}
	return ""
}

func (p *Program) String() string {
	var out bytes.Buffer
	for _, s := range p.Statements {
		if s != nil {
			out.WriteString(s.String())
		}
	}
	return out.String()
}

// ---------- statements ----------

// VarDeclarationNode is "create variable x." or "create variable x set to 5."
// A declaration without a value leaves the variable unassigned until it is
// first given one; reading it before then is an error.
type VarDeclarationNode struct {
	Token token.Token
	Name  string
	Value Expression
}

func (v *VarDeclarationNode) statementNode()       {}
func (v *VarDeclarationNode) TokenLiteral() string { return v.Token.Literal }
func (v *VarDeclarationNode) String() string {
	var out bytes.Buffer
	out.WriteString(v.TokenLiteral())
	out.WriteByte(' ')
	out.WriteString(v.Name)
	if v.Value != nil {
		out.WriteString(" set to ")
		out.WriteString(v.Value.String())
	}
	out.WriteString(".")
	return out.String()
}

// AssignStatement changes an existing variable: "score is now score plus 1."
// Token is the identifier token, so it carries the statement's position.
type AssignStatement struct {
	Token token.Token
	Name  string
	Value Expression
}

func (a *AssignStatement) statementNode()       {}
func (a *AssignStatement) TokenLiteral() string { return a.Token.Literal }
func (a *AssignStatement) String() string {
	return a.Name + " is now " + a.Value.String() + "."
}

// ShowStatement prints a value: "show score."
type ShowStatement struct {
	Token token.Token
	Value Expression
}

func (s *ShowStatement) statementNode()       {}
func (s *ShowStatement) TokenLiteral() string { return s.Token.Literal }
func (s *ShowStatement) String() string {
	return "show " + s.Value.String() + "."
}

// LoopBlockNode is both "repeat while" (Until=false) and "repeat until" (Until=true).
type LoopBlockNode struct {
	Token     token.Token
	Until     bool
	Condition Expression
	Body      []Statement
}

func (l *LoopBlockNode) statementNode()       {}
func (l *LoopBlockNode) TokenLiteral() string { return l.Token.Literal }
func (l *LoopBlockNode) String() string {
	var out bytes.Buffer
	out.WriteString(l.TokenLiteral())
	out.WriteString(" (")
	out.WriteString(l.Condition.String())
	out.WriteString(") { ")
	writeStatements(&out, l.Body)
	out.WriteString(" }")
	return out.String()
}

// IfConditionNode is "check if ... [otherwise check if ...] [otherwise] ... end check."
// An "otherwise check if" chain is stored as a single nested IfConditionNode
// in Alternative.
type IfConditionNode struct {
	Token       token.Token
	Condition   Expression
	Consequent  []Statement
	Alternative []Statement
}

func (i *IfConditionNode) statementNode()       {}
func (i *IfConditionNode) TokenLiteral() string { return i.Token.Literal }
func (i *IfConditionNode) String() string {
	var out bytes.Buffer
	out.WriteString(i.TokenLiteral())
	out.WriteString(" (")
	out.WriteString(i.Condition.String())
	out.WriteString(") then { ")
	writeStatements(&out, i.Consequent)
	out.WriteString(" }")
	if len(i.Alternative) > 0 {
		out.WriteString(" otherwise { ")
		writeStatements(&out, i.Alternative)
		out.WriteString(" }")
	}
	return out.String()
}

func writeStatements(out *bytes.Buffer, stmts []Statement) {
	for _, s := range stmts {
		if s != nil {
			out.WriteString(s.String())
		}
	}
}

// FunctionDefinition is "define name [with a and b]. ... end define."
// Functions can only be defined at the top level of a program.
type FunctionDefinition struct {
	Token  token.Token
	Name   string
	Params []string
	Body   []Statement
}

func (f *FunctionDefinition) statementNode()       {}
func (f *FunctionDefinition) TokenLiteral() string { return f.Token.Literal }
func (f *FunctionDefinition) String() string {
	var out bytes.Buffer
	out.WriteString("define ")
	out.WriteString(f.Name)
	for i, p := range f.Params {
		if i == 0 {
			out.WriteString(" with ")
		} else {
			out.WriteString(" and ")
		}
		out.WriteString(p)
	}
	out.WriteString(" { ")
	writeStatements(&out, f.Body)
	out.WriteString(" }")
	return out.String()
}

// GiveBackStatement returns from a function: "give back x." or "give back."
type GiveBackStatement struct {
	Token token.Token
	Value Expression // nil means "give back nothing"
}

func (g *GiveBackStatement) statementNode()       {}
func (g *GiveBackStatement) TokenLiteral() string { return g.Token.Literal }
func (g *GiveBackStatement) String() string {
	if g.Value == nil {
		return "give back."
	}
	return "give back " + g.Value.String() + "."
}

// ExpressionStatement is a call used as a statement; its result is discarded.
type ExpressionStatement struct {
	Token      token.Token
	Expression Expression
}

func (e *ExpressionStatement) statementNode()       {}
func (e *ExpressionStatement) TokenLiteral() string { return e.Token.Literal }
func (e *ExpressionStatement) String() string       { return e.Expression.String() + "." }

// ---------- expressions ----------

// CallExpression is "call name [with arg and arg]".
type CallExpression struct {
	Token     token.Token
	Name      string
	Arguments []Expression
}

func (c *CallExpression) expressionNode()      {}
func (c *CallExpression) TokenLiteral() string { return c.Token.Literal }
func (c *CallExpression) String() string {
	var out bytes.Buffer
	out.WriteString("(call ")
	out.WriteString(c.Name)
	for i, a := range c.Arguments {
		if i == 0 {
			out.WriteString(" with ")
		} else {
			out.WriteString(", ")
		}
		out.WriteString(a.String())
	}
	out.WriteString(")")
	return out.String()
}

type Identifier struct {
	Token token.Token
	Value string
}

func (i *Identifier) expressionNode()      {}
func (i *Identifier) TokenLiteral() string { return i.Token.Literal }
func (i *Identifier) String() string       { return i.Value }

type IntegerLiteral struct {
	Token token.Token
	Value int64
}

func (il *IntegerLiteral) expressionNode()      {}
func (il *IntegerLiteral) TokenLiteral() string { return il.Token.Literal }
func (il *IntegerLiteral) String() string       { return il.Token.Literal }

type FloatLiteral struct {
	Token token.Token
	Value float64
}

func (fl *FloatLiteral) expressionNode()      {}
func (fl *FloatLiteral) TokenLiteral() string { return fl.Token.Literal }
func (fl *FloatLiteral) String() string       { return fl.Token.Literal }

type StringLiteral struct {
	Token token.Token
	Value string
}

func (sl *StringLiteral) expressionNode()      {}
func (sl *StringLiteral) TokenLiteral() string { return sl.Token.Literal }
func (sl *StringLiteral) String() string       { return "\"" + sl.Value + "\"" }

type BooleanLiteral struct {
	Token token.Token
	Value bool
}

func (b *BooleanLiteral) expressionNode()      {}
func (b *BooleanLiteral) TokenLiteral() string { return b.Token.Literal }
func (b *BooleanLiteral) String() string       { return b.Token.Literal }

// NothingLiteral is the explicit empty value: "nothing".
type NothingLiteral struct {
	Token token.Token
}

func (n *NothingLiteral) expressionNode()      {}
func (n *NothingLiteral) TokenLiteral() string { return n.Token.Literal }
func (n *NothingLiteral) String() string       { return "nothing" }

// PrefixExpression is unary minus ("-") or "not".
type PrefixExpression struct {
	Token    token.Token
	Operator string
	Right    Expression
}

func (pe *PrefixExpression) expressionNode()      {}
func (pe *PrefixExpression) TokenLiteral() string { return pe.Token.Literal }
func (pe *PrefixExpression) String() string {
	if pe.Operator == "-" {
		return "(-" + pe.Right.String() + ")"
	}
	return "(" + pe.Operator + " " + pe.Right.String() + ")"
}

type InfixExpression struct {
	Token    token.Token
	Left     Expression
	Operator string
	Right    Expression
}

func (oe *InfixExpression) expressionNode()      {}
func (oe *InfixExpression) TokenLiteral() string { return oe.Token.Literal }
func (oe *InfixExpression) String() string {
	return "(" + oe.Left.String() + " " + oe.Operator + " " + oe.Right.String() + ")"
}
