package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"engo/internal/bundle"
)

func exec(t *testing.T, stdin string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code = run(args, strings.NewReader(stdin), &out, &errOut)
	return code, out.String(), errOut.String()
}

func writeTemp(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestVersion(t *testing.T) {
	code, out, _ := exec(t, "", "version")
	if code != 0 || strings.TrimSpace(out) != "engo "+version {
		t.Errorf("code %d out %q", code, out)
	}
}

func TestUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"bogus"}} {
		code, out, _ := exec(t, "", args...)
		if code != 2 || !strings.Contains(out, "Usage:") || !strings.Contains(out, "engo run") {
			t.Errorf("args %v: code %d out %q", args, code, out)
		}
	}
}

func TestRunFile(t *testing.T) {
	path := writeTemp(t, "ok.eng", "define twice with n.\ngive back n times 2.\nend define.\nshow call twice with 21.\n")
	code, out, errOut := exec(t, "", "run", path)
	if code != 0 || out != "42\n" || errOut != "" {
		t.Errorf("code %d out %q err %q", code, out, errOut)
	}
}

func TestRunDefaultsToMainEng(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.eng"), []byte("show \"default\".\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	old, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(old)
	code, out, _ := exec(t, "", "run")
	if code != 0 || out != "default\n" {
		t.Errorf("code %d out %q", code, out)
	}
}

func TestRunMissingFile(t *testing.T) {
	code, _, errOut := exec(t, "", "run", filepath.Join(t.TempDir(), "nope.eng"))
	if code != 1 || !strings.Contains(errOut, "Error reading") {
		t.Errorf("code %d err %q", code, errOut)
	}
}

func TestRunSyntaxError(t *testing.T) {
	path := writeTemp(t, "bad.eng", "show 1 plus.\n")
	code, out, errOut := exec(t, "", "run", path)
	if code != 1 || out != "" || !strings.Contains(errOut, "line 1:") || !strings.Contains(errOut, "syntax error") {
		t.Errorf("code %d out %q err %q", code, out, errOut)
	}
}

func TestRunRuntimeErrorShowsTraceAndKeepsEarlierOutput(t *testing.T) {
	path := writeTemp(t, "boom.eng", "define boom.\ngive back 1 divided by 0.\nend define.\nshow \"before\".\ncall boom.\n")
	code, out, errOut := exec(t, "", "run", path)
	if code != 1 || out != "before\n" {
		t.Errorf("code %d out %q", code, out)
	}
	for _, want := range []string{"runtime error: division by zero", "line 2, in boom", "line 5, in the main program"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("stderr missing %q:\n%s", want, errOut)
		}
	}
}

func TestRepl(t *testing.T) {
	code, out, _ := exec(t, "show 1 plus 2.\nexit\n", "repl")
	if code != 0 || !strings.Contains(out, "3\n") || !strings.Contains(out, "Goodbye!") {
		t.Errorf("code %d out %q", code, out)
	}
}

func TestBuildStandaloneExecutable(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "app.eng")
	outBin := filepath.Join(dir, "app.bin")
	os.WriteFile(src, []byte("show 2 plus 3.\n"), 0o644)

	code, out, errOut := exec(t, "", "build", src, "-o", outBin)
	if code != 0 || !strings.Contains(out, "Built standalone executable") || errOut != "" {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
	data, err := os.ReadFile(outBin)
	if err != nil {
		t.Fatal(err)
	}
	payload, ok := bundle.ExtractPayload(data)
	if !ok {
		t.Fatal("built executable missing bundled bytecode payload")
	}
	if _, err := bundle.Decode(payload); err != nil {
		t.Fatalf("invalid bundled bytecode: %v", err)
	}

	os.WriteFile(src, []byte("show .\n"), 0o644)
	if code, _, errOut = exec(t, "", "build", src, "-o", outBin); code != 1 || !strings.Contains(errOut, "syntax error") {
		t.Errorf("code %d err %q", code, errOut)
	}
	if code, _, errOut = exec(t, "", "build", filepath.Join(dir, "missing.eng")); code != 1 || !strings.Contains(errOut, "Error reading") {
		t.Errorf("code %d err %q", code, errOut)
	}
}

func TestFmtCheckAndTestCommands(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "sample.eng")
	os.WriteFile(f, []byte("check if true.\nshow 1.\nend check.\n"), 0o644)

	code, out, errOut := exec(t, "", "fmt", "--check", f)
	if code != 1 || !strings.Contains(out, f) || errOut != "" {
		t.Errorf("fmt --check unformatted: code %d out %q err %q", code, out, errOut)
	}
	code, _, errOut = exec(t, "", "fmt", "--write", f)
	if code != 0 || errOut != "" {
		t.Errorf("fmt --write: code %d err %q", code, errOut)
	}
	code, _, errOut = exec(t, "", "fmt", "--check", f)
	if code != 0 || errOut != "" {
		t.Errorf("fmt --check formatted: code %d err %q", code, errOut)
	}

	code, out, errOut = exec(t, "", "check", f)
	if code != 0 || !strings.Contains(out, "OK:") || errOut != "" {
		t.Errorf("check ok: code %d out %q err %q", code, out, errOut)
	}
	bad := filepath.Join(dir, "bad.eng")
	os.WriteFile(bad, []byte("show missing.\n"), 0o644)
	if code, _, errOut = exec(t, "", "check", bad); code != 1 || !strings.Contains(errOut, "undefined variable") {
		t.Errorf("check bad: code %d err %q", code, errOut)
	}

	testDir := t.TempDir()
	os.WriteFile(filepath.Join(testDir, "ok_test.eng"), []byte("define test_ok.\nshow 1.\nend define.\n"), 0o644)
	code, out, errOut = exec(t, "", "test", testDir)
	if code != 0 || !strings.Contains(out, "1 passed, 0 failed") || errOut != "" {
		t.Errorf("test ok: code %d out %q err %q", code, out, errOut)
	}
}

func TestRunSandboxFlags(t *testing.T) {
	loopFile := writeTemp(t, "spin.eng", "repeat while true.\nend repeat.\n")
	code, _, errOut := exec(t, "", "run", "--max-steps", "500", loopFile)
	if code != 1 || !strings.Contains(errOut, "500 steps") {
		t.Errorf("max-steps: code %d err %q", code, errOut)
	}

	listFile := writeTemp(t, "big.eng", "create variable named a set to [1, 2, 3, 4].\nshow a.\n")
	code, _, errOut = exec(t, "", "run", "--max-collection=2", listFile)
	if code != 1 || !strings.Contains(errOut, "sandbox limit") {
		t.Errorf("max-collection: code %d err %q", code, errOut)
	}

	code, _, errOut = exec(t, "", "run", "--timeout=bad", loopFile)
	if code != 2 || !strings.Contains(errOut, "invalid --timeout") {
		t.Errorf("bad timeout: code %d err %q", code, errOut)
	}
}
