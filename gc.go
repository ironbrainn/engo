package main

type GC struct {
	allocated []Object
}

func NewGC() *GC {
	return &GC{
		allocated: []Object{},
	}
}

func (gc *GC) Track(obj Object) {
	gc.allocated = append(gc.allocated, obj)
}
