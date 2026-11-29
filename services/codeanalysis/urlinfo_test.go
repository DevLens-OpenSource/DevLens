package main

import "testing"

func TestRepoNameFromURL(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"https://github.com/octocat/Hello-World", "Hello-World"},
		{"https://github.com/octocat/Hello-World.git", "Hello-World"},
		{"https://gitlab.com/group/proj/", "proj"},
		{"git@github.com:user/repo.git", "repo"},
		{"localpath", "localpath"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := repoNameFromURL(tc.in); got != tc.want {
			t.Errorf("repoNameFromURL(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
