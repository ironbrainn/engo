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
