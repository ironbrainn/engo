package main

type Optimizer struct{}

func NewOptimizer() *Optimizer {
	return &Optimizer{}
}

func (o *Optimizer) Optimize(program *Program) *Program {
	if program == nil {
		return nil
	}

	optimizedStmts := make([]Statement, 0, len(program.Statements))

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
		if node.Condition != nil {
			node.Condition = o.foldExpression(node.Condition)
		}

		if intLit, ok := node.Condition.(*IntegerLiteral); ok && intLit.Value == 0 {
			return nil
		}

		return o.optimizeLoop(node)

	case *IfConditionNode:
		if node.Condition != nil {
			node.Condition = o.foldExpression(node.Condition)
		}

		if intLit, ok := node.Condition.(*IntegerLiteral); ok && intLit.Value == 0 {
			return nil
		}

		validConsequent := make([]Statement, 0, len(node.Consequent))
		for _, conseqStmt := range node.Consequent {
			if conseqStmt != nil {
				optC := o.optimizeStatement(conseqStmt)
				if optC != nil {
					validConsequent = append(validConsequent, optC)
				}
			}
		}
		node.Consequent = validConsequent
		return node

	default:
		return stmt
	}
}

func (o *Optimizer) foldExpression(expr Expression) Expression {
	if expr == nil {
		return nil
	}

	switch node := expr.(type) {
	case *InfixExpression:

		node.Left = o.foldExpression(node.Left)
		node.Right = o.foldExpression(node.Right)

		leftLit, leftOk := node.Left.(*IntegerLiteral)
		rightLit, rightOk := node.Right.(*IntegerLiteral)

		if leftOk && rightOk {
			return o.evaluateStaticMath(node.Operator, leftLit.Value, rightLit.Value, node.Token)
		}
		return node

	default:
		return expr
	}
}

func (o *Optimizer) evaluateStaticMath(operator string, left, right int64, baseTok Token) Expression {
	switch operator {
	case "plus", "added with", "+":
		return &IntegerLiteral{Token: Token{Type: NUMBER, Literal: "INT_OPT"}, Value: left + right}
	case "minus", "subtracted by", "-":
		return &IntegerLiteral{Token: Token{Type: NUMBER, Literal: "INT_OPT"}, Value: left - right}
	case "times", "multiplied by", "*":
		return &IntegerLiteral{Token: Token{Type: NUMBER, Literal: "INT_OPT"}, Value: left * right}
	case "divided by", "/":
		if right == 0 {

			return &InfixExpression{Token: baseTok, Operator: operator, Left: &IntegerLiteral{Value: left}, Right: &IntegerLiteral{Value: right}}
		}
		return &IntegerLiteral{Token: Token{Type: NUMBER, Literal: "INT_OPT"}, Value: left / right}
	default:
		return &InfixExpression{Token: baseTok, Operator: operator, Left: &IntegerLiteral{Value: left}, Right: &IntegerLiteral{Value: right}}
	}
}

func (o *Optimizer) optimizeLoop(node *LoopBlockNode) Statement {
	validBody := make([]Statement, 0, len(node.Body))
	for _, bodyStmt := range node.Body {
		if bodyStmt != nil {
			optBody := o.optimizeStatement(bodyStmt)
			if optBody != nil {
				validBody = append(validBody, optBody)
			}
		}
	}
	node.Body = validBody
	return node
}
