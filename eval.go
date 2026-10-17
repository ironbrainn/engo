package main

import (
	"fmt"
)

// Eval is the tree-walking evaluator. It is not used by `run`/the REPL; it
// exists as a reference implementation so tests can check that the bytecode
// VM (and the optimizer) produce exactly the same behavior.
func Eval(node Node, env *Environment) Object {
	switch node := node.(type) {
	case *Program:
		return evalProgram(node, env)

	case *VarDeclarationNode:
		if env.HasOwn(node.Name) {
			return newError("'%s' already exists", node.Name)
		}
		var val Object = &Null{}
		if node.Value != nil {
			val = Eval(node.Value, env)
			if isError(val) {
				return val
			}
		}
		env.Set(node.Name, val)
		return val

	case *AssignStatement:
		val := Eval(node.Value, env)
		if isError(val) {
			return val
		}
		if !env.Update(node.Name, val) {
			return newError("undefined variable '%s'", node.Name)
		}
		return val

	case *ShowStatement:
		val := Eval(node.Value, env)
		if isError(val) {
			return val
		}
		fmt.Fprintln(env.Writer(), displayString(val))
		return &Null{}

	case *Identifier:
		val, ok := env.Get(node.Value)
		if !ok {
			return newError("identifier not found: %s", node.Value)
		}
		return val

	case *IntegerLiteral:
		return &Integer{Value: node.Value}

	case *StringLiteral:
		return &String{Value: node.Value}

	case *InfixExpression:
		left := Eval(node.Left, env)
		if isError(left) {
			return left
		}
		right := Eval(node.Right, env)
		if isError(right) {
			return right
		}
		return evalInfixExpression(node.Operator, left, right)

	case *IfConditionNode:
		return evalIfCondition(node, env)

	case *LoopBlockNode:
		return evalLoopBlock(node, env)
	}
	return nil
}

func evalProgram(program *Program, env *Environment) Object {
	var result Object
	for _, statement := range program.Statements {
		if statement != nil {
			result = Eval(statement, env)
			if isError(result) {
				return result
			}
		}
	}
	return result
}

func evalInfixExpression(operator string, left, right Object) Object {
	if left.Type() == NUMBER_OBJ && right.Type() == NUMBER_OBJ {
		return evalIntegerInfixExpression(operator, left.(*Integer), right.(*Integer))
	}
	if left.Type() == STRING_OBJ && right.Type() == STRING_OBJ {
		return evalStringInfixExpression(operator, left.(*String), right.(*String))
	}
	return newError("type mismatch or unsupported operator: %s %s %s", left.Type(), operator, right.Type())
}

func evalIntegerInfixExpression(operator string, left, right *Integer) Object {
	leftVal := left.Value
	rightVal := right.Value

	switch operator {
	case "plus", "added with", "+":
		return &Integer{Value: leftVal + rightVal}
	case "minus", "subtracted by", "-":
		return &Integer{Value: leftVal - rightVal}
	case "times", "multiplied by", "*":
		return &Integer{Value: leftVal * rightVal}
	case "divided by", "/":
		if rightVal == 0 {
			return newError("runtime error: division by zero is prohibited")
		}
		return &Integer{Value: leftVal / rightVal}
	case "is equal to", "equals", "=":
		return nativeBoolToObj(leftVal == rightVal)
	case "is greater than", ">":
		return nativeBoolToObj(leftVal > rightVal)
	case "is less than", "<":
		return nativeBoolToObj(leftVal < rightVal)
	default:
		return newError("unknown operator: %s", operator)
	}
}

func evalStringInfixExpression(operator string, left, right *String) Object {
	switch operator {
	case "plus", "added with", "+":
		return &String{Value: left.Value + right.Value}
	case "is equal to", "equals", "=":
		return nativeBoolToObj(left.Value == right.Value)
	default:
		return newError("unknown string operator: %s", operator)
	}
}

func evalIfCondition(node *IfConditionNode, env *Environment) Object {
	condition := Eval(node.Condition, env)
	if isError(condition) {
		return condition
	}

	if isTruthy(condition) {
		enclosedEnv := NewEnclosedEnvironment(env)
		var result Object = &Null{}
		for _, stmt := range node.Consequent {
			if stmt != nil {
				result = Eval(stmt, enclosedEnv)
				if isError(result) {
					return result
				}
			}
		}
		return result
	}
	return &Null{}
}

func evalLoopBlock(node *LoopBlockNode, env *Environment) Object {
	var result Object = &Null{}

	for {
		condition := Eval(node.Condition, env)
		if isError(condition) {
			return condition
		}

		// "repeat while" stops when the condition turns false;
		// "repeat until" stops when it turns true.
		if isTruthy(condition) == node.Until {
			break
		}

		enclosedEnv := NewEnclosedEnvironment(env)
		for _, stmt := range node.Body {
			if stmt != nil {
				result = Eval(stmt, enclosedEnv)
				if isError(result) {
					return result
				}
			}
		}
	}
	return result
}

func nativeBoolToObj(input bool) Object {
	if input {
		return &Integer{Value: 1}
	}
	return &Integer{Value: 0}
}

type Error struct {
	Message string
}

func (e *Error) Type() ObjectType { return "ERROR" }
func (e *Error) Inspect() string  { return "ERROR: " + e.Message }

func newError(format string, a ...interface{}) *Error {
	return &Error{Message: fmt.Sprintf(format, a...)}
}

func isError(obj Object) bool {
	if obj != nil {
		return obj.Type() == "ERROR"
	}
	return false
}
