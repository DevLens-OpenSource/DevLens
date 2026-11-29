package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	serr "github.com/devlens/shared/errors"
	"github.com/devlens/shared/httpx"
)

// RepoReader fetches file content from the Repository Service's internal
// file endpoint, which enforces path containment and size caps.
type RepoReader struct {
	repoBase string
	sourceID string
	client   *http.Client
}

func NewRepoReader(repoBase, sourceID string) *RepoReader {
	return &RepoReader{
		repoBase: repoBase,
		sourceID: sourceID,
		client:   httpx.NewClient(60 * time.Second),
	}
}

func (r *RepoReader) Read(ctx context.Context, path string) ([]byte, error) {
	endpoint := fmt.Sprintf("%s/api/v1/sources/%s/file?path=%s", r.repoBase, r.sourceID, url.QueryEscape(path))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := r.client.Do(req)
	if err != nil {
		return nil, serr.Wrap(serr.CodeInternal, "repository file read unreachable", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, serr.New(serr.CodeInternal, "repository file read returned "+resp.Status)
	}
	return io.ReadAll(resp.Body)
}
