// Package cost separates provider-reported expenditure, estimated expenditure
// and per-user allocation. An estimate is never labelled as an invoice.
package cost

import (
	"os"
	"strconv"
	"strings"
)

// RateCard is the configurable list-price table used for estimates. Defaults
// are approximate list prices, not a provider invoice; an operator can import
// actual billing records to replace them in the dashboard.
type RateCard struct {
	FlyWebHourlyUSD       float64
	FlyWorkerHourlyUSD    float64
	FlySympyHourlyUSD     float64
	NeonCUHourUSD         float64
	StorageGBMonthUSD     float64
	AIInputPerMillionUSD  float64
	AIOutputPerMillionUSD float64
}

func envFloat(name string, fallback float64) float64 {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || v < 0 {
		return fallback
	}
	return v
}

// FromEnv reads the rate card from environment variables.
func FromEnv() RateCard {
	return RateCard{
		FlyWebHourlyUSD:       envFloat("MATHUA_COST_FLY_WEB_HOURLY_USD", 0.0904),
		FlyWorkerHourlyUSD:    envFloat("MATHUA_COST_FLY_WORKER_HOURLY_USD", 0.0178),
		FlySympyHourlyUSD:     envFloat("MATHUA_COST_FLY_SYMPY_HOURLY_USD", 0.0904),
		NeonCUHourUSD:         envFloat("MATHUA_COST_NEON_CU_HOUR_USD", 0.12),
		StorageGBMonthUSD:     envFloat("MATHUA_COST_STORAGE_GB_MONTH_USD", 0.35),
		AIInputPerMillionUSD:  envFloat("MATHUA_COST_AI_INPUT_PER_MTOK_USD", 0.15),
		AIOutputPerMillionUSD: envFloat("MATHUA_COST_AI_OUTPUT_PER_MTOK_USD", 0.60),
	}
}

// UsageInputs are measured or configured inputs to an estimate. Machine hours
// and CU hours come from imported provider usage or configured topology;
// token and storage values come from app metering or provider imports.
type UsageInputs struct {
	WebMachineHours    float64
	WorkerMachineHours float64
	SympyMachineHours  float64
	NeonCUHours        float64
	StorageGB          float64
	AIInputTokens      float64
	AIOutputTokens     float64
}

// Estimate is the cost breakdown for one period. All fields are estimates.
type Estimate struct {
	Currency    string             `json:"currency"`
	TotalUSD    float64            `json:"total_usd"`
	FixedUSD    float64            `json:"fixed_usd"`
	VariableUSD float64            `json:"variable_usd"`
	Breakdown   map[string]float64 `json:"breakdown_usd"`
}

// EstimateCost computes an estimate from the rate card and usage inputs.
func EstimateCost(card RateCard, in UsageInputs) Estimate {
	breakdown := map[string]float64{
		"fly_web":      in.WebMachineHours * card.FlyWebHourlyUSD,
		"fly_worker":   in.WorkerMachineHours * card.FlyWorkerHourlyUSD,
		"fly_sympy":    in.SympyMachineHours * card.FlySympyHourlyUSD,
		"neon_compute": in.NeonCUHours * card.NeonCUHourUSD,
		"storage":      in.StorageGB * card.StorageGBMonthUSD,
		"ai_input":     in.AIInputTokens / 1_000_000 * card.AIInputPerMillionUSD,
		"ai_output":    in.AIOutputTokens / 1_000_000 * card.AIOutputPerMillionUSD,
	}
	var fixed, variable float64
	for k, v := range breakdown {
		switch k {
		case "fly_web", "fly_worker", "fly_sympy", "storage":
			fixed += v
		default:
			variable += v
		}
	}
	return Estimate{
		Currency: "USD", TotalUSD: fixed + variable,
		FixedUSD: fixed, VariableUSD: variable, Breakdown: breakdown,
	}
}

// AllocatePerSubject distributes a total cost by a subject's share of a usage
// metric. It returns 0 when the denominator is zero.
func AllocatePerSubject(total, subjectUsage, allUsage float64) float64 {
	if allUsage <= 0 || total <= 0 {
		return 0
	}
	return total * (subjectUsage / allUsage)
}

// PerUser divides a total cost by a user count. It is an allocation, not a
// provider charge for that learner.
func PerUser(total float64, users int64) float64 {
	if users <= 0 || total <= 0 {
		return 0
	}
	return total / float64(users)
}
