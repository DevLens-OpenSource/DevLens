// Package deps provides dependency vulnerability intelligence. It matches
// detected dependency names/versions against a bundled, versioned advisory
// dataset. The dataset has clear provenance and update information. The
// adapter is designed so additional vulnerability databases (OSV, NVD,
// GitHub Advisories) can be integrated later without rewriting core analysis.
package deps

import _ "embed"

// Advisory is a single known vulnerability advisory entry.
type Advisory struct {
	// ID is the advisory identifier (e.g. CVE or GHSA id).
	ID string `json:"id"`
	// Package is the affected package/module name.
	Package string `json:"package"`
	// Ecosystem is the package ecosystem (gomod, npm, pypi, maven, nuget).
	Ecosystem string `json:"ecosystem"`
	// AffectedVersions are semver ranges that are affected.
	AffectedVersions string `json:"affectedVersions"`
	// Severity is the advisory severity.
	Severity string `json:"severity"`
	// Summary is a short description.
	Summary string `json:"summary"`
	// References are URLs to advisories/detail.
	References []string `json:"references,omitempty"`
}

// DatasetMeta describes the provenance and freshness of the bundled dataset.
type DatasetMeta struct {
	// Source is the upstream source of advisories.
	Source string `json:"source"`
	// Version is the bundled dataset semantic version.
	Version string `json:"version"`
	// LastUpdated is the ISO-8601 date the dataset was last refreshed.
	LastUpdated string `json:"lastUpdated"`
	// License is the data license (for redistribution compliance).
	License string `json:"license"`
}

//go:embed data/advisories.json
var embeddedAdvisories []byte

// Dataset is the loaded advisory dataset.
type Dataset struct {
	Meta DatasetMeta `json:"meta"`
	Advisories []Advisory `json:"advisories"`
}

// NewDataset loads the bundled dataset. It is deterministic and requires no
// network access. On parse failure it returns an error.
func NewDataset() (*Dataset, error) {
	d, err := parseDataset(embeddedAdvisories)
	if err != nil {
		return nil, err
	}
	return d, nil
}
