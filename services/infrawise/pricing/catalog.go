// Package pricing provides a provider-agnostic cost estimation engine.
// It consumes normalized resource specs and resolves them to line-item costs
// via provider-specific adapters backed by versioned pricing datasets.
// Prices are public-catalog snapshots, not live invoices; estimates carry
// explicit uncertainty and a disclaimer.
package pricing

import (
	"embed"
	"encoding/json"
	"fmt"
	"sync"
)

//go:embed data/*.json
var catalogFS embed.FS

// Catalog is a parsed pricing dataset snapshot.
type Catalog struct {
	Provider    string                  `json:"provider"`
	Version     string                  `json:"version"`
	Source      string                  `json:"source"`
	LastUpdated string                  `json:"lastUpdated"`
	Disclaimer  string                  `json:"disclaimer"`
	Currency    string                  `json:"currency"`
	Regions     map[string]RegionCatalog `json:"regions"`
}

// RegionCatalog holds per-region prices.
type RegionCatalog struct {
	Compute    map[string]InstanceSpec      `json:"compute"`
	RDS       map[string]InstanceSpec      `json:"rds"`
	Storage   map[string]StorageSpec       `json:"storage"`
	Serverless map[string]ServerlessSpec    `json:"serverless"`
}

// InstanceSpec is an hourly instance price.
type InstanceSpec struct {
	CPU     int     `json:"cpu"`
	MemoryGB float64 `json:"memoryGb"`
	Hourly  float64 `json:"hourly"`
}

// StorageSpec is a per-GB-month storage price.
type StorageSpec struct {
	PerGBMonth float64 `json:"perGbMonth"`
}

// ServerlessSpec is invocation/execution pricing.
type ServerlessSpec struct {
	PerMillionRequests float64 `json:"perMillionRequests"`
	GBSeconds          float64 `json:"gbSeconds"`
}

var (
	catalogCache = map[string]*Catalog{}
	catalogMu    sync.Mutex
)

// LoadCatalog loads and caches a versioned pricing dataset.
func LoadCatalog(provider string) (*Catalog, error) {
	catalogMu.Lock()
	defer catalogMu.Unlock()
	if c, ok := catalogCache[provider]; ok {
		return c, nil
	}
	data, err := catalogFS.ReadFile("data/" + provider + ".json")
	if err != nil {
		return nil, fmt.Errorf("pricing dataset %q not found: %w", provider, err)
	}
	var c Catalog
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("invalid pricing dataset %q: %w", provider, err)
	}
	catalogCache[provider] = &c
	return &c, nil
}
