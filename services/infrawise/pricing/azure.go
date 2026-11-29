package pricing

import (
	"fmt"
	"strings"

	"github.com/devlens/shared/ir"
	"github.com/devlens/infrawise/domain"
)

// AzureAdapter prices Azure resources from a versioned sample catalog.
type AzureAdapter struct{}

func (a *AzureAdapter) Name() string { return "azure" }

func (a *AzureAdapter) CatalogMeta(region, currency string) CatalogMeta {
	c, err := LoadCatalog("azure")
	if err != nil {
		return CatalogMeta{Source: "sample", LastUpdated: "unknown", Disclaimer: "no dataset loaded"}
	}
	return CatalogMeta{Source: c.Source, LastUpdated: c.LastUpdated, Disclaimer: c.Disclaimer}
}

func (a *AzureAdapter) Price(res ir.InfraResource, region, currency string) (*domain.CostItem, error) {
	c, err := LoadCatalog("azure")
	if err != nil {
		return nil, err
	}
	rg, ok := c.Regions[region]
	if !ok {
		return nil, fmt.Errorf("no Azure sample pricing for region %q", region)
	}

	switch strings.ToLower(res.Subtype) {
	case "azurerm_virtual_machine", "azurerm_linux_virtual_machine", "azurerm_windows_virtual_machine", "azurerm_virtual_machine_scale_set":
		fam := pickInstance(rg.Compute, res.Config.CPU, res.Config.Memory)
		if fam == "" {
			fam = "Standard_B1s"
		}
		inst := rg.Compute[fam]
		cost := inst.Hourly * 730
		return &domain.CostItem{
			ResourceID: res.ID, Description: "VM " + fam, Quantity: 1, Unit: "instance/month",
			UnitPrice: inst.Hourly * 730, MonthlyCost: cost, IsUsageBased: false,
		}, nil
	case "azurerm_mssql_database", "azurerm_mysql_flexible_server", "azurerm_postgresql_flexible_server":
		fam := pickInstance(rg.RDS, res.Config.CPU, res.Config.Memory)
		if fam == "" {
			fam = "Standard_B1s_db"
		}
		inst := rg.RDS[fam]
		cost := inst.Hourly * 730
		return &domain.CostItem{
			ResourceID: res.ID, Description: "Managed DB " + fam, Quantity: 1, Unit: "instance/month",
			UnitPrice: inst.Hourly * 730, MonthlyCost: cost, IsUsageBased: false,
		}, nil
	case "azurerm_storage_account":
		price := rg.Storage["blob-storage"].PerGBMonth
		gb := guessStorageGB(res)
		cost := price * gb
		return &domain.CostItem{
			ResourceID: res.ID, Description: "Blob storage", Quantity: gb, Unit: "GB/month",
			UnitPrice: price, MonthlyCost: cost, IsUsageBased: true,
		}, nil
	case "azurerm_managed_disk":
		price := rg.Storage["managed-disk"].PerGBMonth
		gb := guessStorageGB(res)
		cost := price * gb
		return &domain.CostItem{
			ResourceID: res.ID, Description: "Managed disk", Quantity: gb, Unit: "GB/month",
			UnitPrice: price, MonthlyCost: cost, IsUsageBased: false,
		}, nil
	case "azurerm_function_app":
		sl := rg.Serverless["functions"]
		cost := sl.PerMillionRequests + sl.GBSeconds*730
		return &domain.CostItem{
			ResourceID: res.ID, Description: "Functions", Quantity: 1, Unit: "invocations+GBs",
			UnitPrice: sl.PerMillionRequests, MonthlyCost: cost, IsUsageBased: true,
		}, nil
	}
	return nil, nil
}
