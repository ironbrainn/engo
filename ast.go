package main

type Node interface {
	TokenLiteral() string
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

type VarDeclarationNode struct {
	Token Token
	Name  string
	Value Expression
}

func (v *VarDeclarationNode) statementNode()       {}
func (v *VarDeclarationNode) TokenLiteral() string { return v.Token.Literal }

type LoopBlockNode struct {
	Token           Token
	CounterKey      string
	RangeConstraint Expression
	Body            []Statement
}

func (l *LoopBlockNode) statementNode()       {}
func (l *LoopBlockNode) TokenLiteral() string { return l.Token.Literal }
