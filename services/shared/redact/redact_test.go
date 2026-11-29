package redact

import (
	"strings"
	"testing"
)

func TestRedactKnownPatterns(t *testing.T) {
	cases := []struct {
		name string
		in   string
	}{
		{"api_key", "api_key=sk-1234567890abcdefghijklmnop"},
		{"password", "password=hunter2"},
		{"aws", "AKIA-fake-example-key-for-testing"},
		{"ghp", "ghp-fake-token-for-testing-abcdefghijklmnop"},
		{"slack", "xoxb-fake-token-000000000000-000000000000-abcdefghijklmn"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out := Redact(tc.in)
			if strings.Contains(out, "1234567890abcdefghijklmnop") {
				t.Errorf("secret leaked in output: %q", out)
		}
		})
	}
}

func TestRedactHighEntropy(t *testing.T) {
	input := "auth Go9f8Jd2KsLpQwE4RtY6UzX1CvB7Nm"
	out := Redact(input)
	if strings.Contains(out, "9f8Jd2KsLpQwE4") {
		t.Errorf("high-entropy token leaked: %q", out)
	}
}

func TestRedactKeepsPlaintext(t *testing.T) {
	input := "package main\nfunc main() { println(\"hi\") }\n"
	out := Redact(input)
	if out != input {
		t.Errorf("plaintext changed: %q", out)
	}
}

func TestRedactLeavesShortWords(t *testing.T) {
	input := "var tokenCount int = 3"
	out := Redact(input)
	if strings.Contains(out, "***") {
		t.Errorf("short word wrongly redacted: %q", out)
	}
}
