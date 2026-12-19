package server

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/billing"
	"github.com/chuma-beep/mathua/internal/storage"
)

type billingRevenueReport struct {
	GeneratedAt    string                             `json:"generated_at"`
	Range          map[string]any                     `json:"range"`
	PreviousRange  map[string]any                     `json:"previous_range"`
	Labels         map[string]string                  `json:"labels"`
	Totals         []storage.BillingTransactionTotal  `json:"totals"`
	PreviousTotals []storage.BillingTransactionTotal  `json:"previous_totals"`
	Daily          []storage.BillingTransactionDaily  `json:"daily"`
	Subscriptions  []storage.BillingSubscriptionCount `json:"subscriptions"`
	MRR            map[string]any                     `json:"mrr_estimate"`
	Recent         []storage.BillingTransactionRecord `json:"recent"`
	Commercial     any                                `json:"commercial_counts,omitempty"`
}

// fillBillingDaily returns one point per UTC day and currency so the revenue
// chart has a continuous series. Currencies with no activity stay absent.
func fillBillingDaily(rows []storage.BillingTransactionDaily, totals []storage.BillingTransactionTotal, from time.Time, days int) []storage.BillingTransactionDaily {
	currencies := make(map[string]bool)
	for _, t := range totals {
		if t.Currency != "" {
			currencies[t.Currency] = true
		}
	}
	for _, r := range rows {
		if r.Currency != "" {
			currencies[r.Currency] = true
		}
	}
	if len(currencies) == 0 {
		return nonNilSlice(rows)
	}
	byKey := make(map[string]storage.BillingTransactionDaily, len(rows))
	for _, r := range rows {
		byKey[r.Day+"|"+r.Currency] = r
	}
	currenciesSorted := make([]string, 0, len(currencies))
	for c := range currencies {
		currenciesSorted = append(currenciesSorted, c)
	}
	sort.Strings(currenciesSorted)
	out := make([]storage.BillingTransactionDaily, 0, len(currenciesSorted)*days)
	for d := 0; d < days; d++ {
		day := from.AddDate(0, 0, d).Format("2006-01-02")
		for _, currency := range currenciesSorted {
			point, ok := byKey[day+"|"+currency]
			if !ok {
				point = storage.BillingTransactionDaily{Day: day, Currency: currency}
			}
			out = append(out, point)
		}
	}
	return out
}

// handleAdminBillingRevenue returns provider-recorded user payments, refunds
// and subscription estimates. It is separate from infrastructure provider
// bills and contains no card data or provider credentials.
func (s *Server) handleAdminBillingRevenue(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	store, ok := s.repo.(storage.BillingRevenueStore)
	if !ok {
		writeError(w, "billing revenue reporting is unavailable", http.StatusServiceUnavailable)
		return
	}
	days := 30
	if raw := strings.TrimSpace(r.URL.Query().Get("days")); raw != "" {
		if n, err := strconv.Atoi(strings.TrimSuffix(raw, "d")); err == nil && n >= 1 && n <= 366 {
			days = n
		}
	}
	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	from := today.AddDate(0, 0, -(days - 1))
	previousTo := from.Add(-time.Second)
	previousFrom := from.AddDate(0, 0, -days)
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	totals, err := store.BillingTransactionTotals(ctx, from, now)
	if err != nil {
		writeError(w, "could not load payment totals", http.StatusInternalServerError)
		return
	}
	daily, err := store.BillingTransactionDaily(ctx, from, now)
	if err != nil {
		writeError(w, "could not load daily payments", http.StatusInternalServerError)
		return
	}
	previousTotals, err := store.BillingTransactionTotals(ctx, previousFrom, previousTo)
	if err != nil {
		writeError(w, "could not load previous payment totals", http.StatusInternalServerError)
		return
	}
	recent, err := store.ListBillingTransactions(ctx, from, now, 100)
	if err != nil {
		writeError(w, "could not load recent payments", http.StatusInternalServerError)
		return
	}
	subs, err := store.BillingSubscriptionCounts(ctx)
	if err != nil {
		writeError(w, "could not load subscription counts", http.StatusInternalServerError)
		return
	}
	totals = nonNilSlice(totals)
	daily = fillBillingDaily(daily, totals, from, days)
	previousTotals = nonNilSlice(previousTotals)
	recent = nonNilSlice(recent)
	subs = nonNilSlice(subs)
	prices := billing.PlusPriceList()
	var monthlyPriceID, annualPriceID string
	if s.paddle != nil {
		monthlyPriceID = s.paddle.PriceID("monthly")
		annualPriceID = s.paddle.PriceID("annual")
	}
	var activeSubs int
	var mrrMinor int64
	priceMatched := 0
	for _, sub := range subs {
		status := strings.ToLower(strings.TrimSpace(sub.Status))
		if status != "active" && status != "trialing" {
			continue
		}
		activeSubs += sub.Count
		switch sub.PriceID {
		case monthlyPriceID:
			if monthlyPriceID != "" {
				mrrMinor += int64(sub.Count) * prices.MonthlyMinor
				priceMatched += sub.Count
			}
		case annualPriceID:
			if annualPriceID != "" {
				mrrMinor += int64(sub.Count) * prices.AnnualMonthlyEquivalentMinor
				priceMatched += sub.Count
			}
		}
	}
	var commercial any
	if summaryStore, ok := s.repo.(storage.BillingSummaryStore); ok {
		if summary, err := summaryStore.BillingSummary(from); err == nil {
			commercial = summary
		}
	}
	report := billingRevenueReport{
		GeneratedAt:   now.Format(time.RFC3339),
		Range:         map[string]any{"from": from.Format(time.RFC3339), "to": now.Format(time.RFC3339), "days": days},
		PreviousRange: map[string]any{"from": previousFrom.Format(time.RFC3339), "to": previousTo.Format(time.RFC3339), "days": days},
		Labels: map[string]string{
			"actual_provider_reported": "Payments, refunds and chargebacks recorded from verified provider webhooks, operator imports or reconciliation. Net uses provider earnings after provider fees and tax. No card data is stored.",
			"estimated_mrr":            "Active and trialing subscriptions multiplied by the configured price list. This is an estimate, not collected cash.",
			"daily_series":             "One point per UTC day and currency. Zero days are filled for currencies with activity in the selected range.",
			"previous_period":          "The immediately preceding window of the same length, used only for period-over-period comparison.",
		},
		Totals:         totals,
		PreviousTotals: previousTotals,
		Daily:          daily,
		Subscriptions:  subs,
		MRR: map[string]any{
			"currency":                    prices.Currency,
			"estimated_monthly_minor":     mrrMinor,
			"active_subscriptions":        activeSubs,
			"price_matched_subscriptions": priceMatched,
			"prices_configured":           monthlyPriceID != "" && annualPriceID != "",
			"note":                        "Estimated recurring revenue from active and trialing subscriptions; not a provider invoice.",
		},
		Recent:     recent,
		Commercial: commercial,
	}
	w.Header().Set("Cache-Control", "private, no-store")
	writeJSON(w, report)
}

type billingTransactionImportRequest struct {
	Provider               string `json:"provider"`
	ProviderTransactionID  string `json:"provider_transaction_id"`
	EventID                string `json:"event_id"`
	StudentID              string `json:"student_id"`
	ProviderCustomerID     string `json:"provider_customer_id"`
	ProviderSubscriptionID string `json:"provider_subscription_id"`
	Kind                   string `json:"kind"`
	Status                 string `json:"status"`
	Currency               string `json:"currency"`
	GrossMinor             int64  `json:"gross_minor"`
	FeeMinor               int64  `json:"fee_minor"`
	NetMinor               int64  `json:"net_minor"`
	OccurredAt             string `json:"occurred_at"`
	Source                 string `json:"source"`
	Note                   string `json:"note"`
}

func (s *Server) handleAdminBillingTransactionImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	store, ok := s.repo.(storage.BillingRevenueStore)
	if !ok {
		writeError(w, "billing revenue reporting is unavailable", http.StatusServiceUnavailable)
		return
	}
	var req billingTransactionImportRequest
	if err := decodeJSON(w, r, &req); err != nil {
		return
	}
	if strings.TrimSpace(req.Provider) == "" {
		req.Provider = "manual"
	}
	if strings.TrimSpace(req.Kind) == "" {
		writeError(w, "kind is required", http.StatusBadRequest)
		return
	}
	if req.GrossMinor < 0 || req.FeeMinor < 0 {
		writeError(w, "gross_minor and fee_minor must be non-negative", http.StatusBadRequest)
		return
	}
	occurred := parseBillingTime(req.OccurredAt, time.Now().UTC())
	net := req.NetMinor
	if net == 0 && req.GrossMinor != 0 {
		switch strings.ToLower(req.Kind) {
		case "payment":
			net = req.GrossMinor - req.FeeMinor
		case "refund", "chargeback":
			net = req.GrossMinor
		}
	}
	inserted, err := store.RecordBillingTransaction(r.Context(), storage.BillingTransactionRecord{
		Provider: req.Provider, ProviderTransactionID: req.ProviderTransactionID,
		EventID: req.EventID, StudentID: req.StudentID,
		ProviderCustomerID: req.ProviderCustomerID, ProviderSubscriptionID: req.ProviderSubscriptionID,
		Kind: req.Kind, Status: req.Status, Currency: req.Currency,
		GrossMinor: req.GrossMinor, FeeMinor: req.FeeMinor, NetMinor: net,
		OccurredAt: occurred, Source: strings.TrimSpace(req.Source), Note: req.Note,
	})
	if err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]any{"recorded": inserted, "duplicate": !inserted})
}
