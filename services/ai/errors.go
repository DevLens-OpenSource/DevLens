package main

import "fmt"

type noProviderError struct{}
func (e noProviderError) Error() string { return "no AI provider configured" }

type noKeyError struct{}
func (e noKeyError) Error() string { return "no AI API key configured" }

type unknownProviderError struct {
	Provider string
}
func (e unknownProviderError) Error() string {
	return fmt.Sprintf("unknown AI provider: %s", e.Provider)
}

var (
	errNoProvider = noProviderError{}
	errNoKey     = noKeyError{}
)
