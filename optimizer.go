package main

type Optimizer struct{}

func NewOptimizer() *Optimizer {
	return &Optimizer{}
}

func (o *Optimizer) Optimize(program *Program) *Program {
	optimizedStmts := []Statement{}

	for _, stmt := range program.Statements {
		if stmt == nil {
			continue
		}

		optStmt := o.optimizeStatement(stmt)
		if optStmt != nil {
			optimizedStmts = append(optimizedStmts, optStmt)
		}
	}

	program.Statements = optimizedStmts
	return program
}

func (o *Optimizer) optimizeStatement(stmt Statement) Statement {
	switch node := stmt.(type) {
	case *VarDeclarationNode:
		if node.Value != nil {
			node.Value = o.foldExpression(node.Value)
		}
		return node
	case *LoopBlockNode:
		return o.optimizeLoop(node)

	default:
		return stmt
	}
}

func (o *Optimizer) foldExpression(expr Expression) Expression {
	return expr
}

func (o *Optimizer) optimizeLoop(node *LoopBlackNode) Statement {
	var validBody []Statement
	for _, bodyStmt := range node.Body {
		if bodyStmt != nil {
			validBody = append(validBody, bodyStmt)
		}
	}
	node.Body = validBody
	return node
}
