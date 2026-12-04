package format

import "testing"

func TestFormatIndentsBlocksAndIsIdempotent(t *testing.T) {
	in := `define add with a and b.
check if a is greater than 0.
show a.
otherwise.
show b.
end check.
give back a plus b.
end define.


try.
show call add with 1 and 2.
on error as err.
show err.
end try.`

	want := `define add with a and b.
    check if a is greater than 0.
        show a.
    otherwise.
        show b.
    end check.
    give back a plus b.
end define.

try.
    show call add with 1 and 2.
on error as err.
    show err.
end try.
`
	got := Source(in)
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	if second := Source(got); second != got {
		t.Errorf("formatter is not idempotent:\n%s", second)
	}
}

func TestFormatEmptyAndComments(t *testing.T) {
	if got := Source("   \n\n  "); got != "" {
		t.Errorf("empty input gave %q", got)
	}
	got := Source("for each x in [1, 2].\nshow x. # inline\nend each.")
	want := "for each x in [1, 2].\n    show x. # inline\nend each.\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
