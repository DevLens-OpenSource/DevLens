package main

import (
	"path/filepath"
	"strings"
)

// languageInfo holds detection metadata for a language.
type languageInfo struct {
	Name        string
	Extensions  []string
	Filenames   []string
	Parent      string // e.g. "TypeScript" parent of ".tsx"
}

var languageTable = []languageInfo{
	{"Go", []string{".go"}, nil, ""},
	{"Java", []string{".java"}, nil, ""},
	{"Kotlin", []string{".kt", ".kts"}, nil, ""},
	{"JavaScript", []string{".js", ".mjs", ".cjs"}, nil, ""},
	{"TypeScript", []string{".ts", ".tsx", ".mts"}, nil, ""},
	{"Python", []string{".py", ".pyi"}, nil, ""},
	{"Rust", []string{".rs"}, nil, ""},
	{"C", []string{".c", ".h"}, nil, ""},
	{"C++", []string{".cpp", ".cc", ".cxx", ".hpp", ".hh"}, nil, ""},
	{"C#", []string{".cs"}, nil, ""},
	{"Ruby", []string{".rb"}, nil, ""},
	{"PHP", []string{".php"}, nil, ""},
	{"Shell", []string{".sh", ".bash"}, nil, ""},
	{"Makefile", []string{".mk"}, []string{"Makefile", "makefile"}, ""},
	{"YAML", []string{".yml", ".yaml"}, nil, ""},
	{"JSON", []string{".json"}, nil, ""},
	{"HTML", []string{".html", ".htm"}, nil, ""},
	{"CSS", []string{".css"}, nil, ""},
	{"Markdown", []string{".md", ".markdown"}, nil, ""},
	{"Dockerfile", []string{".dockerfile"}, []string{"Dockerfile", "Containerfile"}, ""},
	{"Protocol Buffers", []string{".proto"}, nil, ""},
	{"SQL", []string{".sql"}, nil, ""},
	{"HCL", []string{".tf", ".hcl"}, nil, ""},
}

// detectLanguage returns the language name for a file, or "" if unknown.
func detectLanguage(path string) string {
	base := filepath.Base(path)
	ext := strings.ToLower(filepath.Ext(path))

	for _, lang := range languageTable {
		for _, fn := range lang.Filenames {
			if base == fn || strings.EqualFold(base, fn) {
				return lang.Name
			}
		}
		for _, e := range lang.Extensions {
			if ext == strings.ToLower(e) {
				return lang.Name
			}
		}
	}
	return ""
}

// detectLanguages returns a map of language name -> file count for a list of paths.
func detectLanguages(paths []string) map[string]int {
	counts := make(map[string]int)
	for _, p := range paths {
		if lang := detectLanguage(p); lang != "" {
			counts[lang]++
		}
	}
	return counts
}
