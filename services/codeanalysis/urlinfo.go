package main

import (
	"strings"
)

// repoNameFromURL extracts the repository name from a URL like
// https://github.com/owner/repository (or with .git suffix).
func repoNameFromURL(raw string) string {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimSuffix(raw, "/")
	raw = strings.TrimSuffix(raw, ".git")
	raw = strings.TrimSuffix(raw, "/")
	if i := strings.LastIndex(raw, "/"); i >= 0 {
		return raw[i+1:]
	}
	return raw
}
