package pricing

import (
	"fmt"
	"math"
	"strings"

	"github.com/devlens/shared/ir"
	"github.com/devlens/infrawise/domain"
)

// AWSAdapter prices AWS resources from a versioned sample catalog.
type AWSAdapter struct{}

func (a *AWSAdapter) Name() string { return "aws" }

func (a *AWSAdapter) CatalogMeta(region, currency string) CatalogMeta {
	c, err := LoadCatalog("aws")
	if err != nil {
		return CatalogMeta{Source: "sample", LastUpdated: "unknown", Disclaimer: "no dataset loaded"}
	}
	return CatalogMeta{Source: c.Source, LastUpdated: c.LastUpdated, Disclaimer: c.Disclaimer}
}

func (a *AWSAdapter) Price(res ir.InfraResource, region, currency string) (*domain.CostItem, error) {
	c, err := LoadCatalog("aws")
	if err != nil {
		return nil, err
	}
	rg, ok := c.Regions[region]
	if !ok {
		return nil, fmt.Errorf("no AWS sample pricing for region %q", region)
	}

	switch strings.ToLower(res.Subtype) {
	case "aws_instance", "aws_launch_template", "aws_autoscaling_group":
		fam := pickInstance(rg.Compute, res.Config.CPU, res.Config.Memory)
		if fam == "" {
			fam = "t3.micro"
		}
		inst := rg.Compute[fam]
		cost := inst.Hourly * 730
		return &domain.CostItem{
			ResourceID: res.ID, Description: "EC2 " + fam, Quantity: 1, Unit: "instance/month",
			UnitPrice: inst.Hourly * 730, MonthlyCost: cost, IsUsageBased: false,
		}, nil
	case "aws_db_instance", "aws_rds_cluster":
		fam := pickInstance(rg.RDS, res.Config.CPU, res.Config.Memory)
		if fam == "" {
			fam = "db.t3.small"
		}
		inst := rg.RDS[fam]
		cost := inst.Hourly * 730
		return &domain.CostItem{
			ResourceID: res.ID, Description: "RDS " + fam, Quantity: 1, Unit: "instance/month",
			UnitPrice: inst.Hourly * 730, MonthlyCost: cost, IsUsageBased: false,
		}, nil
	case "aws_s3_bucket":
		price := rg.Storage["s3"].PerGBMonth
		gb := guessStorageGB(res)
		cost := price * gb
		return &domain.CostItem{
			ResourceID: res.ID, Description: "S3 storage", Quantity: gb, Unit: "GB/month",
			UnitPrice: price, MonthlyCost: cost, IsUsageBased: true,
		}, nil
	case "aws_ebs_volume":
		price := rg.Storage["ebs"].PerGBMonth
		gb := guessStorageGB(res)
		cost := price * gb
		return &domain.CostItem{
			ResourceID: res.ID, Description: "EBS volume", Quantity: gb, Unit: "GB/month",
			UnitPrice: price, MonthlyCost: cost, IsUsageBased: false,
		}, nil
	case "aws_lambda_function":
		sl := rg.Serverless["lambda"]
		cost := sl.PerMillionRequests + sl.GBSeconds*730
		return &domain.CostItem{
			ResourceID: res.ID, Description: "Lambda", Quantity: 1, Unit: "invocations+GBs",
			UnitPrice: sl.PerMillionRequests, MonthlyCost: cost, IsUsageBased: true,
		}, nil
	case "aws_lb", "aws_alb", "aws_elb":
		const lbCost = 16.0
		return &domain.CostItem{
			ResourceID: res.ID, Description: "Load balancer", Quantity: 1, Unit: "lb/month",
			UnitPrice: lbCost, MonthlyCost: lbCost, IsUsageBased: false,
		}, nil
	case "aws_nat_gateway":
		const natCost = 32.0
		return &domain.CostItem{
			ResourceID: res.ID, Description: "NAT gateway", Quantity: 1, Unit: "gw/month",
			UnitPrice: natCost, MonthlyCost: natCost, IsUsageBased: false,
		}, nil
	case "aws_eip", "aws_eip_association":
		const eipCost = 3.6
		return &domain.CostItem{
			ResourceID: res.ID, Description: "Elastic IP", Quantity: 1, Unit: "eip/month",
			UnitPrice: eipCost, MonthlyCost: eipCost, IsUsageBased: false,
		}, nil
	case "aws_cloudwatch_log_group":
		const logCost = 5.0
		return &domain.CostItem{
			ResourceID: res.ID, Description: "CloudWatch Logs", Quantity: 1, Unit: "log group/month",
			UnitPrice: logCost, MonthlyCost: logCost, IsUsageBased: true,
		}, nil
	}
	return nil, nil
}

func pickInstance(specs map[string]InstanceSpec, cpu, mem string) string {
	if len(specs) == 0 {
		return ""
	}
	wantCPU := parseCPU(cpu)
	wantMem := parseMemory(mem)
	if wantCPU > 0 || wantMem > 0 {
		best := ""
		bestDist := math.MaxFloat64
		for name, s := range specs {
			d := math.Abs(float64(s.CPU-wantCPU)) + math.Abs(s.MemoryGB-wantMem)
			if d < bestDist {
				bestDist = d
				best = name
			}
		}
		if best != "" {
			return best
		}
	}
	var names []string
	for name := range specs {
		names = append(names, name)
	}
	if len(names) == 0 {
		return ""
	}
	smallest := names[0]
	for _, n := range names[1:] {
		if n < smallest {
			smallest = n
		}
	}
	return smallest
}

func parseCPU(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	if strings.HasSuffix(s, "m") {
		f := parseFloat(strings.TrimSuffix(s, "m")) / 1000
		return int(math.Round(f))
	}
	return int(math.Round(parseFloat(s)))
}

func parseMemory(s string) float64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	switch {
	case strings.HasSuffix(s, "Gi"), strings.HasSuffix(s, "GiB"), strings.HasSuffix(s, "G"):
		v := strings.TrimSuffix(strings.TrimSuffix(s, "GiB"), "Gi")
		return parseFloat(v)
	case strings.HasSuffix(s, "Mi"), strings.HasSuffix(s, "MiB"), strings.HasSuffix(s, "M"):
		v := strings.TrimSuffix(strings.TrimSuffix(s, "MiB"), "Mi")
		return parseFloat(v) / 1024
	case strings.HasSuffix(s, "Ki"), strings.HasSuffix(s, "KiB"):
		v := strings.TrimSuffix(strings.TrimSuffix(s, "KiB"), "Ki")
		return parseFloat(v) / (1024 * 1024)
	}
	return parseFloat(s)
}

func parseFloat(s string) float64 {
	var f float64
	fmt.Sscanf(s, "%f", &f)
	return f
}

func guessStorageGB(res ir.InfraResource) float64 {
	s := strings.ToLower(res.Config.Storage)
	gb := parseFloat(s)
	if gb > 0 {
		return gb
	}
	return 10
}
