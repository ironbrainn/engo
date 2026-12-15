package runner

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunnerPassAndFail(t *testing.T) {
	dir := t.TempDir()
	src := `define test_pass.
    create variable named x set to 2 plus 2.
    check if x is not equal to 4.
        raise "math broken".
    end check.
end define.

define test_fail.
    raise "expected failure".
end define.
`
	file := filepath.Join(dir, "sample_test.eng")
	if err := os.WriteFile(file, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	sum, err := Run(dir, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sum.Passed != 1 || sum.Failed != 1 {
		t.Fatalf("expected 1 passed and 1 failed, got %d passed, %d failed\n%s", sum.Passed, sum.Failed, out.String())
	}
	if !strings.Contains(out.String(), "PASS") || !strings.Contains(out.String(), "FAIL") {
		t.Fatalf("unexpected output: %s", out.String())
	}
}
