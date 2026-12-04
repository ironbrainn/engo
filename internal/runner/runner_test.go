package runner

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunnerDiscoversAndExecutesTests(t *testing.T) {
	dir := t.TempDir()
	testFile := filepath.Join(dir, "math_test.eng")
	src := `define test_add.
check if 2 plus 2 is not equal to 4.
raise "math broken".
end check.
end define.

define test_fail.
raise "intentional failure".
end define.
`
	if err := os.WriteFile(testFile, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ignored.eng"), []byte("raise \"should not run\".\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	passed, failed, err := Run(dir, &out)
	if err != nil {
		t.Fatal(err)
	}
	if passed != 1 || failed != 1 {
		t.Errorf("got %d passed, %d failed; output:\n%s", passed, failed, out.String())
	}
	if !strings.Contains(out.String(), "PASS") || !strings.Contains(out.String(), "FAIL") {
		t.Errorf("unexpected output:\n%s", out.String())
	}
}

func TestRunnerEmptyDir(t *testing.T) {
	var out bytes.Buffer
	passed, failed, err := Run(t.TempDir(), &out)
	if err != nil || passed != 0 || failed != 0 || !strings.Contains(out.String(), "no *_test.eng files found") {
		t.Errorf("got %d/%d err %v out %q", passed, failed, err, out.String())
	}
}
