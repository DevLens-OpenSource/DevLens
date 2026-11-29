package main

import "testing"

func TestDetectLanguage(t *testing.T) {
	cases := []struct {
		path string
		want string
	}{
		{"main.go", "Go"},
		{"pkg/util.java", "Java"},
		{"app.ts", "TypeScript"},
		{"app.tsx", "TypeScript"},
		{"index.js", "JavaScript"},
		{"main.py", "Python"},
		{"Dockerfile", "Dockerfile"},
		{"Makefile", "Makefile"},
		{"deploy.yaml", "YAML"},
		{"config.json", "JSON"},
		{"README.md", "Markdown"},
		{"main.rs", "Rust"},
		{"file.unknown", ""},
		{"noextension", ""},
	}
	for _, tc := range cases {
		got := detectLanguage(tc.path)
		if got != tc.want {
			t.Errorf("detectLanguage(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}

func TestDetectLanguagesCounts(t *testing.T) {
	paths := []string{
		"main.go",
		"util.go",
		"app.ts",
		"README.md",
		"file.unknown",
	}
	counts := detectLanguages(paths)
	if counts["Go"] != 2 {
		t.Errorf("expected 2 Go files, got %d", counts["Go"])
	}
	if counts["TypeScript"] != 1 {
		t.Errorf("expected 1 TypeScript file, got %d", counts["TypeScript"])
	}
	if counts["Markdown"] != 1 {
		t.Errorf("expected 1 Markdown file, got %d", counts["Markdown"])
	}
}
