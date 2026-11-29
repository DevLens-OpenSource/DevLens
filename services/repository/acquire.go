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
