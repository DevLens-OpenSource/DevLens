package pricing

import (
	"fmt"
	"strings"

	"github.com/devlens/shared/ir"
	"github.com/devlens/infrawise/domain"
)

// GCPAdapter prices Google Cloud resources from a versioned sample catalog.
type GCPAdapter struct{}

func (a *GCPAdapter) Name() string { return "gcp" }

func (a *GCPAdapter) CatalogMeta(region, currency string) CatalogMeta {
	c, err := LoadCatalog("gcp")
	if err != nil {
		return CatalogMeta{Source: "sample", LastUpdated: "unknown", Disclaimer: "no dataset loaded"}
	}
	return CatalogMeta{Source: c.Source, LastUpdated: c.LastUpdated, Disclaimer: c.Disclaimer}
}

func (a *GCPAdapter) Price(res ir.InfraResource, region, currency string) (*domain.CostItem, error) {
	c, err := LoadCatalog("gcp")
	if err != nil {
		return nil, err
	}
	rg, ok := c.Regions[region]
	if !ok {
		return nil, fmt.Errorf("no GCP sample pricing for region %q", region)
	}

	switch strings.ToLower(res.Subtype) {
	case "google_compute_instance", "google_compute_instance_group_manager", "google_managed_instance_group":
		fam := pickInstance(rg.Compute, res.Config.CPU, res.Config.Memory)
		if fam == "" {
			fam = "e2-medium"
		}
		inst := rg.Compute[fam]
		cost := inst.Hourly * 730
		return &domain.CostItem{
			ResourceID: res.ID, Description: "Compute Engine " + fam, Quantity: 1, Unit: "instance/month",
			UnitPrice: inst.Hourly * 730, MonthlyCost: cost, IsUsageBased: false,
		}, nil
	case "google_sql_database_instance":
		fam := pickInstance(rg.RDS, res.Config.CPU, res.Config.Memory)
		if fam == "" {
			fam = "cloudsql-small"
		}
		inst := rg.RDS[fam]
		cost := inst.Hourly * 730
		return &domain.CostItem{
			ResourceID: res.ID, Description: "Cloud SQL " + fam, Quantity: 1, Unit: "instance/month",
			UnitPrice: inst.Hourly * 730, MonthlyCost: cost, IsUsageBased: false,
		}, nil
	case "google_storage_bucket":
		price := rg.Storage["gcs"].PerGBMonth
		gb := guessStorageGB(res)
		cost := price * gb
		return &domain.CostItem{
			ResourceID: res.ID, Description: "Cloud Storage", Quantity: gb, Unit: "GB/month",
			UnitPrice: price, MonthlyCost: cost, IsUsageBased: true,
		}, nil
	case "google_compute_disk":
		price := rg.Storage["pd-standard"].PerGBMonth
		gb := guessStorageGB(res)
		cost := price * gb
		return &domain.CostItem{
			ResourceID: res.ID, Description: "Persistent disk", Quantity: gb, Unit: "GB/month",
			UnitPrice: price, MonthlyCost: cost, IsUsageBased: false,
		}, nil
	case "google_cloud_run_service", "google_cloudfunctions_function":
		sl := rg.Serverless["cloud-run"]
		cost := sl.PerMillionRequests + sl.GBSeconds*730
		return &domain.CostItem{
			ResourceID: res.ID, Description: "Cloud Run/Functions", Quantity: 1, Unit: "invocations+GBs",
			UnitPrice: sl.PerMillionRequests, MonthlyCost: cost, IsUsageBased: true,
		}, nil
	}
	return nil, nil
}
