package main

type GC struct {
	allocated []Object
}

func NewGC() *GC {
	return &GC{
		allocated: []Object{},
	}
}
