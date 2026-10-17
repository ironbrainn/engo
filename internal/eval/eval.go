// Package eval is a tree-walking evaluator. It is not used by `engo run` or
// the REPL; it exists as an independent reference implementation so tests can
// check that the bytecode VM and the optimizer behave exactly the same way.
// Arithmetic and comparison semantics come from package object, shared with
// the VM, so the two engines can only differ in control flow and scoping.
package eval

import (
	"fmt"

	"engo/internal/ast"
	"engo/internal/object"
)

// Error is an evaluation failure travelling up the tree as a value.
type Error struct{ Message string }

func (e *Error) Type() object.Type { return "ERROR" }
func (e *Error) Inspect() string   { return "ERROR: " + e.Message }

func newError(format string, a ...interface{}) *Error {
	return &Error{Message: fmt.Sprintf(format, a...)}
}

// IsError reports whether obj is an evaluation error.
func IsError(obj object.Object) bool {
	_, ok := obj.(*Error)
	return ok
}

func Eval(node ast.Node, env *Environment) object.Object {
	switch node := node.(type) {
	case *ast.Program:
		return evalStatements(node.Statements, env)

	case *ast.VarDeclarationNode:
		if env.HasOwn(node.Name) {
			return newError("'%s' already exists", node.Name)
		}
		if node.Value == nil {
			env.Set(node.Name, nil) // declared, unassigned
			return object.Nothing
		}
		val := Eval(node.Value, env)
		if IsError(val) {
			return val
		}
		env.Set(node.Name, val)
		return val

	case *ast.AssignStatement:
		val := Eval(node.Value, env)
		if IsError(val) {
			return val
		}
		if !env.Update(node.Name, val) {
			return newError("undefined variable '%s'", node.Name)
		}
		return val

	case *ast.ShowStatement:
		val := Eval(node.Value, env)
		if IsError(val) {
			return val
		}
		fmt.Fprintln(env.Writer(), object.Display(val))
		return object.Nothing

	case *ast.Identifier:
		val, ok := env.Get(node.Value)
		if !ok {
			return newError("undefined variable '%s'", node.Value)
		}
		if val == nil {
			return newError("'%s' has no value yet", node.Value)
		}
		return val

	case *ast.IntegerLiteral:
		return &object.Integer{Value: node.Value}
	case *ast.FloatLiteral:
		return &object.Float{Value: node.Value}
	case *ast.StringLiteral:
		return &object.String{Value: node.Value}
	case *ast.BooleanLiteral:
		return object.FromBool(node.Value)
	case *ast.NothingLiteral:
		return object.Nothing

	case *ast.PrefixExpression:
		right := Eval(node.Right, env)
		if IsError(right) {
			return right
		}
		if node.Operator == "not" {
			return object.Not(right)
		}
		res, err := object.Negate(right)
		if err != nil {
			return newError("runtime error: %s", err)
		}
		return res

	case *ast.InfixExpression:
		return evalInfix(node, env)

	case *ast.IfConditionNode:
		cond := Eval(node.Condition, env)
		if IsError(cond) {
			return cond
		}
		if object.IsTruthy(cond) {
			return evalStatements(node.Consequent, NewEnclosedEnvironment(env))
		}
		if len(node.Alternative) > 0 {
			return evalStatements(node.Alternative, NewEnclosedEnvironment(env))
		}
		return object.Nothing

	case *ast.LoopBlockNode:
		result := object.Object(object.Nothing)
		for {
			cond := Eval(node.Condition, env)
			if IsError(cond) {
				return cond
			}
			// "repeat while" stops when the condition turns false;
			// "repeat until" stops when it turns true.
			if object.IsTruthy(cond) == node.Until {
				break
			}
			result = evalStatements(node.Body, NewEnclosedEnvironment(env))
			if IsError(result) {
				return result
			}
		}
		return result
	}
	return newError("cannot evaluate %T", node)
}

func evalStatements(stmts []ast.Statement, env *Environment) object.Object {
	var result object.Object = object.Nothing
	for _, stmt := range stmts {
		if stmt == nil {
			continue
		}
		result = Eval(stmt, env)
		if IsError(result) {
			return result
		}
	}
	return result
}

func evalInfix(node *ast.InfixExpression, env *Environment) object.Object {
	left := Eval(node.Left, env)
	if IsError(left) {
		return left
	}

	// and / or short-circuit, exactly like the compiled code.
	switch node.Operator {
	case "and":
		if !object.IsTruthy(left) {
			return object.False
		}
		right := Eval(node.Right, env)
		if IsError(right) {
			return right
		}
		return object.FromBool(object.IsTruthy(right))
	case "or":
		if object.IsTruthy(left) {
			return object.True
		}
		right := Eval(node.Right, env)
		if IsError(right) {
			return right
		}
		return object.FromBool(object.IsTruthy(right))
	}

	right := Eval(node.Right, env)
	if IsError(right) {
		return right
	}

	var (
		res object.Object
		err error
	)
	switch node.Operator {
	case "+", "-", "*", "/", "%":
		res, err = object.Arith(node.Operator, left, right)
	default:
		res, err = object.Compare(node.Operator, left, right)
	}
	if err != nil {
		return newError("runtime error: %s", err)
	}
	return res
}
