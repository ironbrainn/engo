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
	if obj == nil {
		return
	}
	gc.allocated = append(gc.allocated, obj)
}

func (gc *GC) MarkAndSweep(stack []Object, sp int, globals []Object) int {
	marked := make(map[Object]bool)

	for i := 0; i < sp; i++ {
		if stack[i] != nil {
			gc.mark(stack[i], marked)
		}
	}

	for _, global := range globals {
		if global != nil {
			gc.mark(global, marked)
		}
	}

	var survivors []Object
	sweptCount := 0

	for _, obj := range gc.allocated {
		if marked[obj] {
			survivors = append(survivors, obj)
		} else {
			obj = nil
			sweptCount++
		}
	}

	gc.allocated = survivors
	return sweptCount
}

func (gc *GC) mark(obj Object, marked map[Object]bool) {
	if obj == nil || marked[obj] {
		return
	}
	marked[obj] = true
}

func (gc *GC) HeapSize() int {
	return len(gc.allocated)
}
