package cost

import (
	"math"
	"testing"
)

func TestEstimateCostSeparatesFixedAndVariable(t *testing.T) {
	card := RateCard{
		FlyWebHourlyUSD: 1, FlyWorkerHourlyUSD: 1, FlySympyHourlyUSD: 1,
		NeonCUHourUSD: 1, StorageGBMonthUSD: 1,
		AIInputPerMillionUSD: 2, AIOutputPerMillionUSD: 4,
	}
	est := EstimateCost(card, UsageInputs{
		WebMachineHours: 10, WorkerMachineHours: 5, SympyMachineHours: 2,
		NeonCUHours: 3, StorageGB: 4,
		AIInputTokens: 1_000_000, AIOutputTokens: 500_000,
	})
	if est.FixedUSD != 21 {
		t.Errorf("fixed = %v, want 21", est.FixedUSD)
	}
	if math.Abs(est.VariableUSD-7) > 1e-9 {
		t.Errorf("variable = %v, want 7", est.VariableUSD)
	}
	if math.Abs(est.TotalUSD-28) > 1e-9 {
		t.Errorf("total = %v, want 28", est.TotalUSD)
	}
}

func TestAllocationIsZeroWhenDenominatorIsZero(t *testing.T) {
	if got := AllocatePerSubject(100, 10, 0); got != 0 {
		t.Errorf("allocation with zero total = %v, want 0", got)
	}
	if got := PerUser(100, 0); got != 0 {
		t.Errorf("per user with zero users = %v, want 0", got)
	}
	if got := PerUser(100, 4); got != 25 {
		t.Errorf("per user = %v, want 25", got)
	}
}
