package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	serr "github.com/devlens/shared/errors"
	"github.com/devlens/shared/logging"
)

// Limits bound repository scanning to prevent resource exhaustion.
type Limits struct {
	MaxFiles      int64
	MaxBytes      int64
	MaxFileSize   int64
	MaxDepth      int
}

// FileEntry is a discovered file in the manifest.
type FileEntry struct {
	Path     string `json:"path"`
	SizeBytes int64 `json:"sizeBytes"`
	Symlink  bool   `json:"symlink"`
}

// ScanResult is the manifest of a repository.
type ScanResult struct {
	Root       string
	Files      []FileEntry
	Dirs       int
	BytesTotal int64
	Truncated  bool // true if limits were hit
	Reason     string
}

// Scan walks a repository tree enforcing safety limits.
func Scan(root string, lim Limits, log *logging.Logger) (*ScanResult, error) {
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return nil, serr.Wrap(serr.CodeInternal, "invalid root", err)
	}

	res := &ScanResult{Root: rootAbs}
	skip := map[string]bool{
		".git": true, "node_modules": true, "vendor": true,
		"dist": true, "build": true, "__pycache__": true,
	}

	err = filepath.WalkDir(rootAbs, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Enforce containment: every visited path must stay inside root.
		if !isWithinRoot(rootAbs, path) {
			if log != nil {
				log.Warn("path escaped root; skipping", "path", path)
			}
			return fs.SkipDir
		}

		// Depth limit.
		rel, _ := filepath.Rel(rootAbs, path)
		depth := strings.Count(rel, string(os.PathSeparator))
		if lim.MaxDepth > 0 && depth > lim.MaxDepth {
			return fs.SkipDir
		}

		// Skip heavy/vendored dirs.
		if d.IsDir() {
			first := rel
			if i := strings.Index(first, string(os.PathSeparator)); i >= 0 {
				first = first[:i]
			}
			if skip[first] {
				return fs.SkipDir
			}
			res.Dirs++
			return nil
		}

		// Symlink: never follow. Record as symlink, do not read.
		info, err := d.Info()
		if err != nil {
			return nil
		}
		if info.Mode()&os.ModeSymlink != 0 {
			res.Files = append(res.Files, FileEntry{Path: rel, SizeBytes: 0, Symlink: true})
			return nil
		}

		// File count limit.
		if lim.MaxFiles > 0 && int64(len(res.Files)) >= lim.MaxFiles {
			res.Truncated = true
			res.Reason = "max_files"
			return fs.SkipAll
		}

		// File size limit.
		if lim.MaxFileSize > 0 && info.Size() > lim.MaxFileSize {
			res.Truncated = true
			res.Reason = "file_size"
			return nil
		}

		// Total bytes limit.
		if lim.MaxBytes > 0 && res.BytesTotal+info.Size() > lim.MaxBytes {
			res.Truncated = true
			res.Reason = "max_bytes"
			return fs.SkipAll
		}

		res.BytesTotal += info.Size()
		res.Files = append(res.Files, FileEntry{Path: rel, SizeBytes: info.Size()})
		return nil
	})

	if err != nil && !os.IsNotExist(err) {
		return nil, serr.Wrap(serr.CodeAcquireFailed, "failed to scan repository", err)
	}

	return res, nil
}
