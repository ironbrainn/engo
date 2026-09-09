package main

func Eval(node Node, env *Environment) Object {
	switch node := node.(type) {
	case *Program:
		return evalProgram(node, env)

	case *VarDeclarationNode:
		val := &Integer{Value: 0}
	}
}
