package main

import "strconv"

// Optimizer performs constant folding only. Dead-branch elimination was
// removed on purpose: deleting `check if 0` bodies also deletes the variable
// declarations inside them, which changes which programs compile. It can come
// back once a semantic-analysis pass owns declarations.
type Optimizer struct{}

func NewOptimizer() *Optimizer {
	return &Optimizer{}
}

func (o *Optimizer) Optimize(program *Program) *Program {
	if program == nil {
		return nil
	}
	program.Statements = o.optimizeStatements(program.Statements)
	return program
}

func (o *Optimizer) optimizeStatements(stmts []Statement) []Statement {
	out := make([]Statement, 0, len(stmts))
	for _, stmt := range stmts {
		if stmt != nil {
			out = append(out, o.optimizeStatement(stmt))
		}
	}
	return out
}

func (o *Optimizer) optimizeStatement(stmt Statement) Statement {
	switch node := stmt.(type) {
	case *VarDeclarationNode:
		node.Value = o.foldExpression(node.Value)
	case *AssignStatement:
		node.Value = o.foldExpression(node.Value)
	case *ShowStatement:
		node.Value = o.foldExpression(node.Value)
	case *LoopBlockNode:
		node.Condition = o.foldExpression(node.Condition)
		node.Body = o.optimizeStatements(node.Body)
	case *IfConditionNode:
		node.Condition = o.foldExpression(node.Condition)
		node.Consequent = o.optimizeStatements(node.Consequent)
	}
	return stmt
}

func (o *Optimizer) foldExpression(expr Expression) Expression {
	if expr == nil {
		return nil
	}

	node, ok := expr.(*InfixExpression)
	if !ok {
		return expr
	}

	node.Left = o.foldExpression(node.Left)
	node.Right = o.foldExpression(node.Right)

	leftLit, leftOk := node.Left.(*IntegerLiteral)
	rightLit, rightOk := node.Right.(*IntegerLiteral)
	if leftOk && rightOk {
		if folded, ok := foldIntegers(node.Operator, leftLit.Value, rightLit.Value); ok {
			return intLiteral(folded)
		}
	}
	return node
}

func intLiteral(v int64) *IntegerLiteral {
	return &IntegerLiteral{Token: Token{Type: NUMBER, Literal: strconv.FormatInt(v, 10)}, Value: v}
}

func boolToInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// foldIntegers mirrors the VM's integer semantics exactly. It declines to
// fold division by zero so that error still happens at runtime.
func foldIntegers(operator string, left, right int64) (int64, bool) {
	switch operator {
	case "plus", "added with", "+":
		return left + right, true
	case "minus", "subtracted by", "-":
		return left - right, true
	case "times", "multiplied by", "*":
		return left * right, true
	case "divided by", "/":
		if right == 0 {
			return 0, false
		}
		return left / right, true
	case "is equal to", "equals", "=":
		return boolToInt(left == right), true
	case "is greater than", ">":
		return boolToInt(left > right), true
	case "is less than", "<":
		return boolToInt(left < right), true
	}
	return 0, false
}
