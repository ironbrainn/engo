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

func (gc *GC) MarkAndSweep(stack []Object, sp int, globals []Object) int {
	marked := make(map[Object]bool)

	for i := 0; i < sp; i++ {
		if stack[i] != nil {
			marked[stack[i]] = true
		}
	}
	for _, global := range globals {
		if global != nil {
			marked[global] = true
		}
	}

	var survivors []Object
	sweptCount := 0

	for _, obj := range gc.allocated {
		if marked[obj] {
			survivors = append(survivors, obj)
		} else {
			sweptCount++
		}
	}

	gc.allocated = survivors
	return sweptCount
}
