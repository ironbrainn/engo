package main

import "fmt"

type ObjectType string

const (
	NUMBER_OBJ ObjectType = "NUMBER"
	NULL_OBJ  ObjectType = "NULL"
)

type Object interface {
	Type() ObjectType
	Inspect() string
}

type Integer struct {
	Value int64
}

func (i *Integer) Type() ObjectType { return NUMBER_OBJ }
fun