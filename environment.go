package main

import (
	"io"
	"os"
	"sync"
)

type Environment struct {
	mu    sync.RWMutex
	store map[string]Object
	outer *Environment

	// Out is where `show` writes; enclosed environments inherit it.
	Out io.Writer
}

func NewEnvironment() *Environment {
	return &Environment{
		store: make(map[string]Object),
		outer: nil,
	}
}

func NewEnclosedEnvironment(outer *Environment) *Environment {
	env := NewEnvironment()
	env.outer = outer
	env.Out = outer.Out
	return env
}

// Writer returns the output destination, defaulting to stdout.
func (e *Environment) Writer() io.Writer {
	if e.Out != nil {
		return e.Out
	}
	return os.Stdout
}

// HasOwn reports whether name is declared in THIS scope (not an outer one).
func (e *Environment) HasOwn(name string) bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	_, ok := e.store[name]
	return ok
}

func (e *Environment) Get(name string) (Object, bool) {
	e.mu.RLock()
	obj, ok := e.store[name]
	e.mu.RUnlock()

	if !ok && e.outer != nil {
		return e.outer.Get(name)
	}
	return obj, ok
}

func (e *Environment) Set(name string, val Object) Object {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.store[name] = val
	return val
}

func (e *Environment) Update(name string, val Object) bool {
	e.mu.Lock()
	_, ok := e.store[name]
	if ok {
		e.store[name] = val
		e.mu.Unlock()
		return true
	}
	e.mu.Unlock()

	if e.outer != nil {
		return e.outer.Update(name, val)
	}
	return false
}
