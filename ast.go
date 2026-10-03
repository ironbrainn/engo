package main

import "bytes"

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

type VarDeclarationNode struct {
	Token Token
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

type LoopBlockNode struct {
	Token     Token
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
	for _, s := range l.Body {
		if s != nil {
			out.WriteString(s.String())
		}
	}
	out.WriteString(" }")
	return out.String()
}

type IfConditionNode struct {
	Token      Token
	Condition  Expression
	Consequent []Statement
}

func (i *IfConditionNode) statementNode()       {}
func (i *IfConditionNode) TokenLiteral() string { return i.Token.Literal }
func (i *IfConditionNode) String() string {
	var out bytes.Buffer
	out.WriteString(i.TokenLiteral())
	out.WriteString(" (")
	out.WriteString(i.Condition.String())
	out.WriteString(") then { ")
	for _, s := range i.Consequent {
		if s != nil {
			out.WriteString(s.String())
		}
	}
	out.WriteString(" }")
	return out.String()
}

type Identifier struct {
	Token Token
	Value string
}

func (i *Identifier) expressionNode()      {}
func (i *Identifier) TokenLiteral() string { return i.Token.Literal }
func (i *Identifier) String() string       { return i.Value }

type IntegerLiteral struct {
	Token Token
	Value int64
}

func (il *IntegerLiteral) expressionNode()      {}
func (il *IntegerLiteral) TokenLiteral() string { return il.Token.Literal }
func (il *IntegerLiteral) String() string       { return il.Token.Literal }

type StringLiteral struct {
	Token Token
	Value string
}

func (sl *StringLiteral) expressionNode()      {}
func (sl *StringLiteral) TokenLiteral() string { return sl.Token.Literal }
func (sl *StringLiteral) String() string       { return "\"" + sl.Value + "\"" }

type InfixExpression struct {
	Token    Token
	Left     Expression
	Operator string
	Right    Expression
}

func (oe *InfixExpression) expressionNode()      {}
func (oe *InfixExpression) TokenLiteral() string { return oe.Token.Literal }
func (oe *InfixExpression) String() string {
	return "(" + oe.Left.String() + " " + oe.Operator + " " + oe.Right.String() + ")"
}
