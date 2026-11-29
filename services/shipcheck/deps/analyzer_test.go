package deps

import (
	"testing"

	"github.com/devlens/shared/ir"
)

// fakeAdvisor is a stub Advisor for testing independent of the bundled dataset.
type fakeAdvisor struct {
	meta  DatasetMeta
	lookups map[string][]Advisory
}

func (f *fakeAdvisor) Meta() DatasetMeta { return f.meta }

func (f *fakeAdvisor) Lookup(name, version, ecosystem string) []Advisory {
	key := ecosystem + "|" + name
	if advs, ok := f.lookups[key]; ok {
		var out []Advisory
		for _, a := range advs {
			if versionInRange(version, a.AffectedVersions) {
				out = append(out, a)
			}
		}
		return out
	}
	return nil
}

func TestVersionInRange(t *testing.T) {
	cases := []struct {
		version, expr string
		want          bool
	}{
		{"1.2.3", "<1.2.4", true},
		{"1.2.3", "<1.2.3", false},
		{"1.2.3", "<=1.2.3", true},
		{"1.2.3", ">=1.0.0", true},
		{"1.2.3", ">1.0.0", true},
		{"1.2.3", "1.2.x", true},
		{"1.3.0", "1.2.x", false},
		{"1.2.3", "*", true},
		{"1.2.3", "1.2.3", true},
		{"1.2.3", "1.2.4", false},
		{"2.0.0", ">=2.0, <2.17.1", true},
		{"2.20.0", ">=2.0, <2.17.1", false},
	}
	for _, tc := range cases {
		got := versionInRange(tc.version, tc.expr)
		if got != tc.want {
			t.Errorf("versionInRange(%q, %q) = %v, want %v", tc.version, tc.expr, got, tc.want)
		}
	}
}

func TestAnalyzeClassifiesDependencies(t *testing.T) {
	adv := &fakeAdvisor{
		meta: DatasetMeta{Version: "1.0.0", LastUpdated: "2026-11-01"},
		lookups: map[string][]Advisory{
			"gomod|golang.org/x/crypto": {
				{ID: "CVE-2023-5678", Package: "golang.org/x/crypto", AffectedVersions: "<0.17.0", Severity: "medium"},
			},
		},
	}

	env := &ir.Envelope{
		Dependencies: []ir.Dependency{
			{Kind: "package", To: "golang.org/x/crypto", Version: "0.16.0", Detail: map[string]string{"ecosystem": "gomod"}},
			{Kind: "package", To: "golang.org/x/crypto", Version: "0.18.0", Detail: map[string]string{"ecosystem": "gomod"}},
			{Kind: "package", To: "unknown-mod", Version: "1.0.0", Detail: map[string]string{"ecosystem": "gomod"}},
			{Kind: "package", To: "no-version-dep", Version: ""},
			{Kind: "service-call", To: "internal-api", Version: ""},
		},
	}

	findings, err := Analyze(env, adv)
	if err != nil {
		t.Fatalf("Analyze returned error: %v", err)
	}

	byName := map[string]DependencyFinding{}
	for _, f := range findings {
		byName[f.Name+"|"+f.Version] = f
	}

	// Confirmed vulnerability.
	cf := byName["golang.org/x/crypto|0.16.0"]
	if cf.Status != StatusConfirmed {
		t.Errorf("vulnerable dep status = %v, want confirmed", cf.Status)
	}
	if len(cf.Advisories) != 1 {
		t.Errorf("expected 1 advisory, got %d", len(cf.Advisories))
	}

	// Ok — no advisory for this version.
	okf := byName["golang.org/x/crypto|0.18.0"]
	if okf.Status != StatusOk {
		t.Errorf("safe dep status = %v, want ok", okf.Status)
	}

	// No advisory info for unknown package.
	nf := byName["unknown-mod|1.0.0"]
	if nf.Status != StatusNoAdvisory {
		t.Errorf("unknown package status = %v, want no_advisory", nf.Status)
	}

	// No version — cannot evaluate.
	uv := byName["no-version-dep|"]
	if uv.Status != StatusUncertain {
		t.Errorf("no-version status = %v, want cannot_evaluate", uv.Status)
	}

	// Non-package dependency is skipped.
	if _, ok := byName["internal-api|"]; ok {
		t.Errorf("service-call dependency should not be analyzed as a package")
	}
}

func TestAnalyzeDoesNotClaimOutdatedAsVulnerable(t *testing.T) {
	adv := &fakeAdvisor{
		meta: DatasetMeta{Version: "1.0.0", LastUpdated: "2026-11-01"},
		lookups: map[string][]Advisory{
			"npm|left-pad": {
				{ID: "CVE-2020-12345", Package: "left-pad", AffectedVersions: "<1.0.0", Severity: "medium"},
			},
		},
	}

	// An outdated dependency (old version) with NO matching advisory.
	env := &ir.Envelope{
		Dependencies: []ir.Dependency{
			{Kind: "package", To: "left-pad", Version: "1.2.0", Detail: map[string]string{"ecosystem": "npm"}},
		},
	}

	findings, _ := Analyze(env, adv)
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding, got %d", len(findings))
	}
	if findings[0].Status != StatusOk {
		t.Errorf("outdated-but-not-vulnerable status = %v, want ok", findings[0].Status)
	}
}
