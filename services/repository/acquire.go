package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	serr "github.com/devlens/shared/errors"
	"github.com/devlens/shared/logging"
)

// Acquirer acquires repositories safely into a sandboxed directory.
type Acquirer struct {
	rootDir string // sandbox root
	gitBin  string
	log     *logging.Logger
}

func NewAcquirer(rootDir string, log *logging.Logger) *Acquirer {
	return &Acquirer{rootDir: rootDir, gitBin: "git", log: log}
}

// Acquire clones a public repo into a fresh, empty subdir and returns its path.
func (a *Acquirer) Acquire(ctx context.Context, repoURL string, depth int) (string, error) {
	if err := validateSourceURL(repoURL); err != nil {
		return "", err
	}

	dir, err := os.MkdirTemp(a.rootDir, "repo-")
	if err != nil {
		return "", serr.Wrap(serr.CodeInternal, "failed to create temp dir", err)
	}

	a.log.Info("acquiring repository", "url", repoURL, "dir", dir)

	// Use a context with timeout for the clone.
	cloneCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	depthArg := "--depth=" + fmt.Sprintf("%d", depth)
	cmd := exec.CommandContext(cloneCtx, a.gitBin, "clone", "--quiet", "--single-branch", depthArg, "--", repoURL, dir)
	out, err := cmd.CombinedOutput()
	if err != nil {
		// Cleanup partial clone.
		a.Cleanup(dir)
		return "", serr.Wrap(serr.CodeAcquireFailed, "git clone failed", fmt.Errorf("%s: %v", strings.TrimSpace(string(out)), err))
	}

	return dir, nil
}

// AcquireLocal copies a local directory into a fresh sandbox subdir. It is
// only used when the gateway explicitly allows local paths (off by default).
// The source path is resolved safely; only a real directory is accepted.
func (a *Acquirer) AcquireLocal(srcPath string) (string, error) {
	abs, err := filepath.Abs(srcPath)
	if err != nil {
		return "", serr.New(serr.CodeInvalidSource, "invalid local path")
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", serr.New(serr.CodeInvalidSource, "local path does not exist")
	}
	if !info.IsDir() {
		return "", serr.New(serr.CodeInvalidSource, "local path is not a directory")
	}

	dir, err := os.MkdirTemp(a.rootDir, "repo-")
	if err != nil {
		return "", serr.Wrap(serr.CodeInternal, "failed to create temp dir", err)
	}

	a.log.Info("acquiring local path", "src", abs, "dir", dir)

	if err := copyDir(abs, dir); err != nil {
		a.Cleanup(dir)
		return "", serr.Wrap(serr.CodeAcquireFailed, "failed to copy local path", err)
	}
	return dir, nil
}

// copyDir recursively copies src into dst, skipping symlinks, VCS metadata,
// and heavy dependency/build directories to avoid copying gigabytes of noise.
func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, d os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		// Skip VCS dirs, heavyweight dependency trees, and build output.
		if d.IsDir() && rel != "." {
			switch filepath.Base(path) {
			case ".git", ".hg", ".svn", "node_modules", "vendor", "dist", "build", "__pycache__", ".venv", "venv", "target", ".next", ".turbo":
				return filepath.SkipDir
			}
		}
		if d.Mode()&os.ModeSymlink != 0 {
			return nil
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}

// Cleanup removes a repo dir if it stays inside the sandbox root.
func (a *Acquirer) Cleanup(dir string) {
	if !isWithinRoot(a.rootDir, dir) {
		a.log.Warn("refusing cleanup outside sandbox", "dir", dir)
		return
	}
	if err := os.RemoveAll(dir); err != nil {
		a.log.Warn("cleanup failed", "dir", dir, "err", err)
	}
}

// validateSourceURL enforces https and a reasonable host.
func validateSourceURL(raw string) error {
	if raw == "" {
		return serr.New(serr.CodeInvalidSource, "source URL is empty")
	}
	if !strings.HasPrefix(raw, "https://") {
		return serr.New(serr.CodeInvalidSource, "source URL must use https")
	}
	host := strings.TrimPrefix(raw, "https://")
	host = host[:strings.IndexAny(host, "/")]
	// Allow only github.com and gitlab.com for now; configurable via env later.
	switch host {
	case "github.com", "gitlab.com", "bitbucket.org":
		return nil
	default:
		return serr.New(serr.CodeInvalidSource, "source host not allowed: "+host)
	}
}

// isWithinRoot reports whether path is strictly inside root.
func isWithinRoot(root, p string) bool {
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return false
	}
	pAbs, err := filepath.Abs(p)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(rootAbs, pAbs)
	if err != nil {
		return false
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return false
	}
	return true
}
