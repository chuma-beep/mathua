package billing

// Mathua sells exactly two subscriptions, at one price in one currency, to
// everyone. These constants are the owner of that price list: the pricing page
// reads them through /api/config, and the Paddle price ids are configured
// separately because an id is deployment configuration, not a fact.
//
// Regional pricing, purchasing-power adjustments and country discounts are out
// of scope. A single reference price keeps the offer explainable and the
// checkout amount equal to the amount the page shows.
const (
	PlusCurrency     = "USD"
	PlusMonthlyMinor = int64(1000) // 10.00 USD per month
	PlusAnnualMinor  = int64(8400) // 84.00 USD per year, collected upfront
)

// PlusAnnualMonthlyEquivalentMinor is the annual price divided by twelve. The
// division is exact: 8400 / 12 = 700, so the page does not round.
const PlusAnnualMonthlyEquivalentMinor = PlusAnnualMinor / 12

// PlusAnnualSavingsPercent is the saving against twelve monthly payments. The
// monthly plan costs 120.00 USD a year, the annual plan 84.00, which is 30%.
const PlusAnnualSavingsPercent = 30

// PlusPricing is the JSON-safe price list the client renders. Amounts are minor
// units so no floating point rounding can turn 10.00 into 9.999.
type PlusPricing struct {
	Currency                     string `json:"currency"`
	MonthlyMinor                 int64  `json:"monthly_minor"`
	AnnualMinor                  int64  `json:"annual_minor"`
	AnnualMonthlyEquivalentMinor int64  `json:"annual_monthly_equivalent_minor"`
	SavingsPercent               int    `json:"savings_percent"`
	AnnualBilledUpfront          bool   `json:"annual_billed_upfront"`
	// TrialDays is always zero. It is published so a client cannot invent a
	// trial the server would refuse, and so the absence is a fact rather than
	// an omission.
	TrialDays int `json:"trial_days"`
}

// PlusPriceList returns the one price list Mathua sells.
func PlusPriceList() PlusPricing {
	return PlusPricing{
		Currency:                     PlusCurrency,
		MonthlyMinor:                 PlusMonthlyMinor,
		AnnualMinor:                  PlusAnnualMinor,
		AnnualMonthlyEquivalentMinor: PlusAnnualMonthlyEquivalentMinor,
		SavingsPercent:               PlusAnnualSavingsPercent,
		AnnualBilledUpfront:          true,
		TrialDays:                    0,
	}
}
