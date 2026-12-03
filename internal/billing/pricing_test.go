package billing

import "testing"

// The price list is the owner of the numbers the pricing page displays. These
// assertions pin the arithmetic so a copy change cannot quietly contradict it.
func TestPlusPriceListIsTenAndEightyFour(t *testing.T) {
	p := PlusPriceList()
	if p.Currency != "USD" {
		t.Errorf("currency = %q, want USD", p.Currency)
	}
	if p.MonthlyMinor != 1000 {
		t.Errorf("monthly = %d, want 1000 minor units", p.MonthlyMinor)
	}
	if p.AnnualMinor != 8400 {
		t.Errorf("annual = %d, want 8400 minor units", p.AnnualMinor)
	}
	if p.AnnualMonthlyEquivalentMinor != 700 {
		t.Errorf("monthly equivalent = %d, want 700", p.AnnualMonthlyEquivalentMinor)
	}
	if p.AnnualMonthlyEquivalentMinor*12 != p.AnnualMinor {
		t.Errorf("equivalent %d x 12 != annual %d", p.AnnualMonthlyEquivalentMinor, p.AnnualMinor)
	}
	if !p.AnnualBilledUpfront {
		t.Error("annual must be billed upfront")
	}
	if p.TrialDays != 0 {
		t.Errorf("trial = %d days, want none", p.TrialDays)
	}
}

func TestPlusAnnualSavingIsThirtyPercent(t *testing.T) {
	p := PlusPriceList()
	yearOfMonthly := p.MonthlyMinor * 12
	saving := (yearOfMonthly - p.AnnualMinor) * 100 / yearOfMonthly
	if saving != int64(p.SavingsPercent) {
		t.Fatalf("published saving %d%% does not match the prices (%d%%)", p.SavingsPercent, saving)
	}
	if saving != 30 {
		t.Fatalf("saving = %d%%, want 30", saving)
	}
}
