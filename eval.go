package main

func Eval(node Node, env *Environment) Object {
	switch node := node.(type) {
	case *Program:
		return evalProgram(node, env)

	case *VarDeclarationNode:
		val := &Integer{Value: 0}
		env.Set(node.Name, val)
		return val
	}
	return nil
}

func evalProgram(program *Program, env *Environment) Object {
	var result Object
	for _, statement := range program.Statements {
		if statement != nil {
			result = Eval(statement, env)
		}
	}
	return result
}
