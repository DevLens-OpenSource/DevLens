package pricing

import (
	"github.com/devlens/shared/ir"
	"github.com/devlens/infrawise/domain"
)

// Adapter resolves a specific cloud provider's pricing. Implementers must
// be provider-specific but the engine is agnostic.
type Adapter interface {
	// Name returns the provider identifier (aws|azure|gcp).
	Name() string

	// Price returns a line item for a single resource, or nil if the resource
	// type is not priced by this provider.
	Price(res ir.InfraResource, region, currency string) (*domain.CostItem, error)

	// CatalogMeta describes the versioned pricing dataset used.
	CatalogMeta(region, currency string) CatalogMeta
}

// CatalogMeta carries provenance for a pricing dataset.
type CatalogMeta struct {
	Source      string
	LastUpdated string
	Disclaimer  string
}
