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
