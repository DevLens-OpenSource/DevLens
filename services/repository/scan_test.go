package main

import (
	"os"
	"path/filepath"
	"testing"
)

// helper creates a temp dir with given files.
func makeRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestScanBasic(t *testing.T) {
	dir := makeRepo(t, map[string]string{
		"README.md":     "# hi",
		"src/main.go":   "package main\n",
		"src/util.go":   "package main\n",
		".git/config":   "[core]\n",
		"node_modules/x": "ignored",
	})

	res, err := Scan(dir, Limits{MaxFiles: 100, MaxBytes: 1 << 20, MaxFileSize: 1 << 20}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Files) != 3 {
		t.Errorf("expected 3 files, got %d", len(res.Files))
	}
	if res.Truncated {
		t.Error("expected no truncation")
	}
}

func TestScanRejectsPathEscape(t *testing.T) {
	dir := t.TempDir()
	// Create a symlink pointing outside the repo root.
	target := filepath.Join(t.TempDir(), "outside.txt")
	if err := os.WriteFile(target, []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "escape")
	if err := os.Symlink(target, link); err != nil {
		t.Skip("symlink not supported on this platform: " + err.Error())
	}

	res, err := Scan(dir, Limits{MaxFiles: 100, MaxBytes: 1 << 20, MaxFileSize: 1 << 20}, nil)
	if err != nil {
		t.Fatal(err)
	}
	// The symlink should be recorded but never followed, and its target
	// (outside the root) must not appear in the manifest.
	for _, f := range res.Files {
		if filepath.Clean(f.Path) == "escape" && !f.Symlink {
			t.Errorf("symlink should be marked as symlink")
		}
		if filepath.Base(f.Path) == "outside.txt" {
			t.Errorf("escaped file should not be visible: %s", f.Path)
		}
	}
}

func TestScanMaxFiles(t *testing.T) {
	files := map[string]string{}
	for i := 0; i < 10; i++ {
		files[filepath.Join("f", string(rune('a'+i))+".txt")] = "x"
	}
	dir := makeRepo(t, files)

	res, err := Scan(dir, Limits{MaxFiles: 3, MaxBytes: 1 << 20, MaxFileSize: 1 << 20}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Truncated {
		t.Error("expected truncation due to max files")
	}
	if len(res.Files) > 3 {
		t.Errorf("expected at most 3 files, got %d", len(res.Files))
	}
}

func TestScanMaxBytes(t *testing.T) {
	dir := makeRepo(t, map[string]string{
		"a.txt": "12345",
		"b.txt": "67890",
	})

	res, err := Scan(dir, Limits{MaxFiles: 100, MaxBytes: 6, MaxFileSize: 1 << 20}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Truncated {
		t.Error("expected truncation due to max bytes")
	}
}

func TestScanMaxFileSize(t *testing.T) {
	dir := makeRepo(t, map[string]string{
		"big.txt": "0123456789",
	})

	res, err := Scan(dir, Limits{MaxFiles: 100, MaxBytes: 1 << 20, MaxFileSize: 3}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Truncated {
		t.Error("expected truncation due to file size")
	}
}

func TestIsWithinRoot(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if !isWithinRoot(root, sub) {
		t.Error("sub should be within root")
	}
	if isWithinRoot(root, filepath.Join(root, "..")) {
		t.Error("parent should not be within root")
	}
}
