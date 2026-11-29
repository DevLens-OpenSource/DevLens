// Package pricing provides a provider-agnostic cost estimation engine.
// It consumes normalized resource specs and resolves them to line-item costs
// via provider-specific adapters backed by versioned pricing datasets.
// Prices are public-catalog snapshots, not live invoices; estimates carry
// explicit uncertainty and a disclaimer.
package pricing

import (
	"fmt"
	"strings"

	"github.com/devlens/shared/ir"
	"github.com/devlens/infrawise/domain"
)

// Engine turns a set of IR infrastructure resources into provider cost
// estimates. It is intentionally provider-agnostic: adapters do the mapping.
type Engine struct {
	adapters map[string]Adapter
}

// NewEngine registers all available provider adapters.
func NewEngine() *Engine {
	return &Engine{adapters: map[string]Adapter{
		"aws":   &AWSAdapter{},
		"azure": &AzureAdapter{},
		"gcp":   &GCPAdapter{},
	}}
}

// Estimate returns a monthly cost estimate for the given resources. If no
// adapter supports a resource, it is skipped and recorded in warnings.
func (e *Engine) Estimate(resources []ir.InfraResource, assumptions domain.WorkloadAssumptions) (*domain.CostEstimate, []string) {
	currency := assumptions.Currency
	if currency == "" {
		currency = "USD"
	}
	region := assumptions.Region
	if region == "" {
		region = "us-east-1"
	}

	perProvider := map[string]*domain.CostEstimate{}
	var warnings []string

	for _, res := range resources {
		provider := normalizeProvider(res.Provider)
		if provider == "" || provider == "none" || provider == "self-hosted" {
			// Infer provider from the resource subtype prefix when it was not
			// explicitly declared (e.g. aws_subnet -> aws).
			provider = inferProviderFromSubtype(res.Subtype)
		}
		if provider == "" || provider == "none" || provider == "self-hosted" {
			continue
		}
		adapter, ok := e.adapters[provider]
		if !ok {
			warnings = append(warnings, fmt.Sprintf("no pricing adapter for provider %q (resource %s)", provider, res.ID))
			continue
		}
		item, err := adapter.Price(res, region, currency)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("could not price %s: %v", res.ID, err))
			continue
		}
		if item == nil {
			continue
		}
		est, ok := perProvider[provider]
		if !ok {
			meta := adapter.CatalogMeta(region, currency)
			est = &domain.CostEstimate{
				Provider:   provider,
				Region:     region,
				Currency:   currency,
				Source:     meta.Source,
				LastUpdated: meta.LastUpdated,
				Disclaimer: meta.Disclaimer,
				Uncertainty: "medium",
			}
			perProvider[provider] = est
		}
		est.Items = append(est.Items, *item)
		est.MonthlyTotal += item.MonthlyCost
	}

	// For now, return the estimate for the first provider that produced items.
	// (A richer UI will compare providers.)
	for _, est := range perProvider {
		if len(est.Items) > 0 {
			return est, warnings
		}
	}
	return nil, warnings
}

func normalizeProvider(p string) string {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case "aws", "amazon", "amazon web services":
		return "aws"
	case "azure", "microsoft azure", "microsoft":
		return "azure"
	case "gcp", "google", "google cloud", "google cloud platform":
		return "gcp"
	}
	return p
}

// inferProviderFromSubtype infers the cloud provider from a resource subtype
// prefix when it was not explicitly declared. This lets cost estimation work
// on Terraform/k8s resources whose provider is implicit in the resource type.
func inferProviderFromSubtype(st string) string {
	s := strings.ToLower(strings.TrimSpace(st))
	switch {
	case strings.HasPrefix(s, "aws_"), strings.HasPrefix(s, "aws:"):
		return "aws"
	case strings.HasPrefix(s, "azurerm_"), strings.HasPrefix(s, "azurerm:"), strings.HasPrefix(s, "azure_"):
		return "azure"
	case strings.HasPrefix(s, "google_"), strings.HasPrefix(s, "google:"), strings.HasPrefix(s, "gcp_"):
		return "gcp"
	}
	return ""
}
