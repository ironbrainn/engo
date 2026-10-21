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

// MaxCallDepth bounds nested calls, like the VM's frame limit.
const MaxCallDepth = 10000

// ReturnValue carries a `give back` result up through enclosing blocks until
// the call that started the function unwraps it.
type ReturnValue struct{ Value object.Object }

func (r *ReturnValue) Type() object.Type { return "RETURN" }
func (r *ReturnValue) Inspect() string   { return r.Value.Inspect() }

func isReturn(obj object.Object) bool {
	_, ok := obj.(*ReturnValue)
	return ok
}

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
		// Functions may be called before they are defined, so declare them all first.
		root := env.Root()
		if root.functions == nil {
			root.functions = map[string]*ast.FunctionDefinition{}
		}
		for _, stmt := range node.Statements {
			if def, ok := stmt.(*ast.FunctionDefinition); ok {
				if _, exists := root.functions[def.Name]; exists {
					return newError("a function named '%s' already exists", def.Name)
				}
				root.functions[def.Name] = def
			}
		}
		return evalStatements(node.Statements, env)

	case *ast.FunctionDefinition:
		return object.Nothing // already declared by the enclosing Program

	case *ast.GiveBackStatement:
		if node.Value == nil {
			return &ReturnValue{Value: object.Nothing}
		}
		val := Eval(node.Value, env)
		if IsError(val) {
			return val
		}
		return &ReturnValue{Value: val}

	case *ast.ExpressionStatement:
		val := Eval(node.Expression, env)
		if IsError(val) {
			return val
		}
		return object.Nothing

	case *ast.CallExpression:
		return evalCall(node, env)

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
			if IsError(result) || isReturn(result) {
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
		if IsError(result) || isReturn(result) {
			return result
		}
	}
	return result
}

func evalCall(node *ast.CallExpression, env *Environment) object.Object {
	root := env.Root()
	def, ok := root.functions[node.Name]
	if !ok {
		return newError("undefined function '%s'", node.Name)
	}
	if len(node.Arguments) != len(def.Params) {
		return newError("'%s' takes %d values but was given %d", node.Name, len(def.Params), len(node.Arguments))
	}

	// Arguments are evaluated left to right, in the caller's scope.
	args := make([]object.Object, len(node.Arguments))
	for i, a := range node.Arguments {
		v := Eval(a, env)
		if IsError(v) {
			return v
		}
		args[i] = v
	}

	if root.callDepth >= MaxCallDepth {
		return newError("runtime error: too many nested calls (limit %d)", MaxCallDepth)
	}
	root.callDepth++
	defer func() { root.callDepth-- }()

	// A function body sees only the top level (never the caller's blocks).
	fnEnv := NewEnclosedEnvironment(root)
	for i, p := range def.Params {
		fnEnv.Set(p, args[i])
	}
	result := evalStatements(def.Body, fnEnv)
	if IsError(result) {
		return result
	}
	if rv, ok := result.(*ReturnValue); ok {
		return rv.Value
	}
	return object.Nothing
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
