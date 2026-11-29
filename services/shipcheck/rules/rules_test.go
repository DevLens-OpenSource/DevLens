package rules_test

import (
	"context"
	"testing"

	"github.com/devlens/shared/ir"
	"github.com/devlens/shipcheck/findings"
	"github.com/devlens/shipcheck/rules"

	_ "github.com/devlens/shipcheck/rules/deployment"
	_ "github.com/devlens/shipcheck/rules/operations"
	_ "github.com/devlens/shipcheck/rules/reliability"
	_ "github.com/devlens/shipcheck/rules/security"
	_ "github.com/devlens/shipcheck/rules/testing"
)

type memReader struct {
	files map[string]string
}

func (m *memReader) Read(_ context.Context, path string) ([]byte, error) {
	content, ok := m.files[path]
	if !ok {
		return nil, errNotFound{path}
	}
	return []byte(content), nil
}

type errNotFound struct{ path string }

func (e errNotFound) Error() string { return "file not found: " + e.path }

func testEnv(files map[string]string) *ir.Envelope {
	env := &ir.Envelope{SchemaVersion: ir.SchemaVersion}
	for path := range files {
		env.Components = append(env.Components, ir.Component{Path: path, Type: "service"})
	}
	return env
}

func hasSubstr(haystack, needle string) bool {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}

func findingHasSecret(f findings.Finding, secret string) bool {
	for _, s := range []string{f.Title, f.Description, f.WhyMatters, f.Remediation} {
		if hasSubstr(s, secret) {
			return true
		}
	}
	for _, e := range f.Evidence {
		if hasSubstr(e.File, secret) || hasSubstr(e.Confidence, secret) {
			return true
		}
	}
	return false
}
func TestRuleRegistryContainsAllCategories(t *testing.T) {
	byCat := map[findings.Category]int{}
	for _, r := range rules.All() {
		byCat[r.Category()]++
	}
	for _, c := range []findings.Category{
		findings.CategorySecurity, findings.CategoryReliability,
		findings.CategoryTesting, findings.CategoryDeployment, findings.CategoryOperations,
	} {
		if byCat[c] == 0 {
			t.Errorf("category %s has no rules registered", c)
		}
	}
}
func TestAllRuleIDsAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, r := range rules.All() {
		id := r.ID()
		if id == "" {
			t.Errorf("rule has empty ID")
		}
		if seen[id] {
			t.Errorf("duplicate rule ID %q", id)
		}
		seen[id] = true
	}
}
func TestRulesAreDeterministic(t *testing.T) {
	files := map[string]string{
		"main.go":      `apiKey := "abc123def456ghi789"`,
		"deploy.yaml":  `image: myorg/app:1.0.0`,
		"worker.py":    `import os; os.system("ls")`,
		"test_test.go": `func TestX(t *testing.T) {}`,
	}
	env := testEnv(files)
	reader := &memReader{files: files}

	for _, r := range rules.All() {
		c1 := r.Evaluate(context.Background(), env, reader)
		c2 := r.Evaluate(context.Background(), env, reader)
		if c1.Status != c2.Status || len(c1.Findings) != len(c2.Findings) {
			t.Errorf("rule %s is not deterministic", r.ID())
		}
	}
}
func TestEmptyReaderNeverFailsUnknown(t *testing.T) {
	files := map[string]string{
		"main.go": `package main`,
	}
	env := testEnv(files)
	reader := &memReader{files: map[string]string{}}

	for _, r := range rules.All() {
		c := r.Evaluate(context.Background(), env, reader)
		if c.RuleID == "" {
			continue
		}
		if c.Status == findings.StatusFail {
			t.Errorf("rule %s failed with empty reader; want UNKNOWN or PASS", r.ID())
		}
	}
}
func TestSecretRuleDetectsHardcodedSecret(t *testing.T) {
	files := map[string]string{
		"app.go": `var apiKey = "AKIA-fake-example-key-for-testing"`,
	}
	env := testEnv(files)
	reader := &memReader{files: files}

	found := false
	for _, r := range rules.All() {
		if r.ID() != "sec/hardcoded-secret/v1" {
			continue
		}
		c := r.Evaluate(context.Background(), env, reader)
		if c.Status == findings.StatusFail && len(c.Findings) > 0 {
			found = true
		}
	}
	if !found {
		t.Errorf("hardcoded secret not detected")
	}
}
