package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIVersion(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"version"}, strings.NewReader(""), &out, &errBuf)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (%s)", code, errBuf.String())
	}
	if strings.TrimSpace(out.String()) != "engo 1.0.0" {
		t.Fatalf("expected 'engo 1.0.0', got %q", out.String())
	}
}

func TestCLIRunWithNoIOAndAllowDir(t *testing.T) {
	dir := t.TempDir()
	allowed := filepath.Join(dir, "safe")
	if err := os.MkdirAll(allowed, 0o755); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(dir, "io.eng")
	inside := filepath.Join(allowed, "a.txt")
	src := "call write_file with \"" + filepath.ToSlash(inside) + "\" and \"hi\".\nshow call read_file with \"" + filepath.ToSlash(inside) + "\".\n"
	if err := os.WriteFile(script, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errBuf bytes.Buffer
	code := run([]string{"run", "--no-io", script}, strings.NewReader(""), &out, &errBuf)
	if code == 0 || !strings.Contains(errBuf.String(), "security policy violation") {
		t.Fatalf("expected --no-io failure, got code=%d stderr=%q", code, errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	code = run([]string{"run", "--allow-dir", allowed, "--max-file-size", "1024", script}, strings.NewReader(""), &out, &errBuf)
	if code != 0 {
		t.Fatalf("expected --allow-dir success, got code=%d stderr=%q", code, errBuf.String())
	}
	if strings.TrimSpace(out.String()) != "hi" {
		t.Fatalf("expected 'hi', got %q", out.String())
	}
}

func TestCLICheckFmtAndTest(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "app.eng")
	if err := os.WriteFile(file, []byte("check if true.\nshow 1.\nend check.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errBuf bytes.Buffer
	if code := run([]string{"check", file}, strings.NewReader(""), &out, &errBuf); code != 0 || strings.TrimSpace(out.String()) != "OK" {
		t.Fatalf("check failed: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"fmt", "-c", file}, strings.NewReader(""), &out, &errBuf); code == 0 {
		t.Fatal("expected fmt -c to flag unformatted file")
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"fmt", "-w", file}, strings.NewReader(""), &out, &errBuf); code != 0 {
		t.Fatalf("fmt -w failed: code=%d err=%q", code, errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"fmt", "-c", file}, strings.NewReader(""), &out, &errBuf); code != 0 {
		t.Fatalf("expected fmt -c to pass after -w, got code=%d", code)
	}

	testFile := filepath.Join(dir, "math_test.eng")
	if err := os.WriteFile(testFile, []byte("define test_add.\n    show 1 plus 1.\nend define.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"test", dir}, strings.NewReader(""), &out, &errBuf); code != 0 {
		t.Fatalf("test command failed: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}
}
