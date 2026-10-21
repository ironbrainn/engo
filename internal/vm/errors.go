package vm

import (
	"fmt"
	"strings"
)

// TraceEntry is one line of a stack trace: where a call currently was.
type TraceEntry struct {
	Function string // "" means the main program
	Line     int    // 0 if unknown
}

// RuntimeError is a failure while running a program, with the stack of
// active calls (innermost first) at the moment it happened.
type RuntimeError struct {
	Message string
	Trace   []TraceEntry
}

func (e *RuntimeError) Error() string {
	var b strings.Builder
	b.WriteString("runtime error: ")
	b.WriteString(e.Message)

	// Very deep recursion would print thousands of identical lines; keep the
	// innermost few and the outermost few.
	const head, tail = 8, 3
	n := len(e.Trace)
	for i, t := range e.Trace {
		if n > head+tail+1 && i >= head && i < n-tail {
			if i == head {
				fmt.Fprintf(&b, "\n  ... %d more calls ...", n-head-tail)
			}
			continue
		}
		where := "the main program"
		if t.Function != "" {
			where = t.Function
		}
		if t.Line > 0 {
			fmt.Fprintf(&b, "\n  line %d, in %s", t.Line, where)
		} else {
			fmt.Fprintf(&b, "\n  in %s", where)
		}
	}
	return b.String()
}
