package main

type SymbolScope string

const GlobalScope SymbolScope = "GLOBAL"

type Symbol struct {
	Name  string
	Scope SymbolScope
	Index int
}
