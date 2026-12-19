package server

import (
	"context"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/cost"
	"github.com/chuma-beep/mathua/internal/metering"
	"github.com/chuma-beep/mathua/internal/storage"
)

type infraBillingImportRequest struct {
	Provider    string `json:"provider"`
	PeriodStart string `json:"period_start"`
	PeriodEnd   string `json:"period_end"`
	Currency    string `json:"currency"`
	AmountMinor int64  `json:"amount_minor"`
	Category    string `json:"category"`
	Source      string `json:"source"`
	Note        string `json:"note"`
}

type infraUsageImportRequest struct {
	Provider    string  `json:"provider"`
	Resource    string  `json:"resource"`
	Metric      string  `json:"metric"`
	PeriodStart string  `json:"period_start"`
	PeriodEnd   string  `json:"period_end"`
	Value       float64 `json:"value"`
	Unit        string  `json:"unit"`
	Source      string  `json:"source"`
}

func envCount(name string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return fallback
	}
	return n
}

func envFloat64(name string, fallback float64) float64 {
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

// nonNilSlice keeps JSON report arrays as [] when a query has no rows. Go
// encodes a nil slice as null, which breaks the client's array validation.
func nonNilSlice[T any](in []T) []T {
	if in == nil {
		return []T{}
	}
	return in
}

func usageTotalValue(rows []storage.UsageTotal, metric, kind string) int64 {
	var total int64
	for _, r := range rows {
		if r.Metric == metric && (kind == "" || r.SubjectKind == kind) {
			total += r.Value
		}
	}
	return total
}

func usageTotalSubjects(rows []storage.UsageTotal, metric, kind, plan string) int64 {
	var total int64
	for _, r := range rows {
		if r.Metric != metric || r.SubjectKind != kind {
			continue
		}
		if plan != "" && r.Plan != plan {
			continue
		}
		total += r.Subjects
	}
	return total
}

// handleAdminInfrastructure returns a cost and resource report. It separates
// provider-reported records from estimates and per-user allocations.
func (s *Server) handleAdminInfrastructure(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	usageStore, ok := s.repo.(storage.UsageStore)
	if !ok {
		writeError(w, "usage metering is not available", http.StatusNotImplemented)
		return
	}
	days := 30
	if raw := strings.TrimSpace(r.URL.Query().Get("range")); raw != "" {
		if n, err := strconv.Atoi(strings.TrimSuffix(raw, "d")); err == nil && n >= 1 && n <= 366 {
			days = n
		}
	}
	now := time.Now().UTC()
	toDay := now.Format("2006-01-02")
	fromDay := now.AddDate(0, 0, -(days - 1)).Format("2006-01-02")
	month := now.Format("2006-01")
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	totals, err := usageStore.UsageTotals(ctx, fromDay, toDay)
	if err != nil {
		writeError(w, "failed to load usage totals", http.StatusInternalServerError)
		return
	}
	daily, err := usageStore.UsageDaily(ctx, fromDay, toDay)
	if err != nil {
		writeError(w, "failed to load daily usage", http.StatusInternalServerError)
		return
	}
	monthly, err := usageStore.UsageMonthlyTotals(ctx, month)
	if err != nil {
		writeError(w, "failed to load monthly usage", http.StatusInternalServerError)
		return
	}
	gauges, err := usageStore.LatestGauges(ctx, toDay)
	if err != nil {
		writeError(w, "failed to load gauges", http.StatusInternalServerError)
		return
	}
	totals = nonNilSlice(totals)
	daily = nonNilSlice(daily)
	monthly = nonNilSlice(monthly)
	gauges = nonNilSlice(gauges)

	var (
		billingRecords []storage.InfraBillingRecord
		usageSamples   []storage.InfraUsageSample
		actualTotal    int64
	)
	if billingStore, ok := s.repo.(storage.InfraBillingStore); ok {
		billingRecords, _ = billingStore.ListInfraBillingRecords(ctx, fromDay, toDay)
		usageSamples, _ = billingStore.ListInfraUsageSamples(ctx, fromDay, toDay)
		for _, rec := range billingRecords {
			actualTotal += rec.AmountMinor
		}
	}
	billingRecords = nonNilSlice(billingRecords)
	usageSamples = nonNilSlice(usageSamples)

	var (
		activeDaily = make([]storage.UsageDayActive, 0, days)
	)
	if activeStore, ok := s.repo.(storage.ActiveUsageStore); ok {
		rows, err := activeStore.UsageDayActive(ctx, fromDay, toDay)
		if err != nil {
			writeError(w, "failed to load active learner trend", http.StatusInternalServerError)
			return
		}
		byDay := make(map[string]storage.UsageDayActive, len(rows))
		for _, row := range rows {
			byDay[row.Day] = row
		}
		start := now.AddDate(0, 0, -(days - 1))
		for d := 0; d < days; d++ {
			day := start.AddDate(0, 0, d).Format("2006-01-02")
			point := byDay[day]
			point.Day = day
			activeDaily = append(activeDaily, point)
		}
	}

	activeFree := usageTotalSubjects(totals, metering.MetricAPIRequests, storage.UsageSubjectUser, metering.PlanFree)
	activePlus := usageTotalSubjects(totals, metering.MetricAPIRequests, storage.UsageSubjectUser, metering.PlanPlus)
	activeAnon := usageTotalSubjects(totals, metering.MetricAPIRequests, storage.UsageSubjectAnonymous, "")
	activeUsers := activeFree + activePlus

	aiRequests := usageTotalValue(totals, metering.MetricAIRequests, "")
	aiTokens := usageTotalValue(totals, metering.MetricAITokens, "")
	aiInput := usageTotalValue(totals, metering.MetricAIPromptTokens, "")
	aiOutput := usageTotalValue(totals, metering.MetricAIOutputTokens, "")
	aiReasoning := usageTotalValue(totals, metering.MetricAIReasoningTokens, "")
	dbQueries := usageTotalValue(totals, metering.MetricDBQueries, "")
	dbUS := usageTotalValue(totals, metering.MetricDBQueryUS, "")
	sympyGrades := usageTotalValue(totals, metering.MetricSympyGrades, "")
	sympyUS := usageTotalValue(totals, metering.MetricSympyUS, "")
	bgJobs := usageTotalValue(totals, metering.MetricBackgroundJobs, "")
	bgUS := usageTotalValue(totals, metering.MetricBackgroundJobMS, "")
	bandwidth := usageTotalValue(totals, metering.MetricBandwidthBytes, "")
	quotaDenials := usageTotalValue(totals, metering.MetricQuotaDenials, "")
	abuseFlags := usageTotalValue(totals, metering.MetricAbuseFlags, "")

	var storageBytes int64
	for _, g := range gauges {
		if g.Metric == metering.MetricStorageBytes {
			storageBytes += g.Value
		}
	}

	// Provider usage samples replace configured assumptions when an operator
	// imports them. They are kept separate from app-measured metrics.
	var neonCUHours float64
	for _, sample := range usageSamples {
		if sample.Provider == "neon" && sample.Resource == "postgres" {
			switch sample.Metric {
			case "compute_cu_hours":
				neonCUHours += sample.Value
			case "compute_cu_seconds":
				neonCUHours += sample.Value / 3600
			}
		}
	}

	card := cost.FromEnv()
	monthlyHours := 730.0
	webMachines := envCount("MATHUA_COST_WEB_MACHINES", 2)
	workerMachines := envCount("MATHUA_COST_WORKER_MACHINES", 1)
	sympyMachines := envCount("MATHUA_COST_SYMPY_MACHINES", 1)
	storageGB := float64(storageBytes) / (1024 * 1024 * 1024)
	scale := 30.0 / float64(days)
	estimate := cost.EstimateCost(card, cost.UsageInputs{
		WebMachineHours:    float64(webMachines) * monthlyHours,
		WorkerMachineHours: float64(workerMachines) * monthlyHours,
		SympyMachineHours:  float64(sympyMachines) * monthlyHours,
		NeonCUHours:        neonCUHours * scale,
		StorageGB:          storageGB,
		AIInputTokens:      float64(aiInput) * scale,
		AIOutputTokens:     float64(aiOutput) * scale,
	})

	budget := envFloat64("MATHUA_MONTHLY_BUDGET_USD", 0)
	budgetExceeded := budget > 0 && estimate.TotalUSD > budget

	response := map[string]any{
		"generated_at": now.Format(time.RFC3339),
		"range":        map[string]any{"from": fromDay, "to": toDay, "days": days},
		"labels": map[string]string{
			"actual_provider_reported": "Imported provider billing records. Empty until an operator imports them.",
			"estimated":                "Configured rate card multiplied by measured or configured usage. Not a provider invoice.",
			"allocated_per_user":       "Estimated total divided by active users. This is an allocation, not a provider charge per learner.",
		},
		"usage": map[string]any{
			"active_users": map[string]int64{
				"free_registered":  activeFree,
				"plus_registered":  activePlus,
				"anonymous":        activeAnon,
				"registered_total": activeUsers,
			},
			"totals":       totals,
			"daily":        daily,
			"active_daily": activeDaily,
			"monthly":      monthly,
			"gauges":       gauges,
			"summary": map[string]any{
				"api_requests":        usageTotalValue(totals, metering.MetricAPIRequests, ""),
				"ai_requests":         aiRequests,
				"ai_tokens":           aiTokens,
				"ai_prompt_tokens":    aiInput,
				"ai_output_tokens":    aiOutput,
				"ai_reasoning_tokens": aiReasoning,
				"db_queries":          dbQueries,
				"db_query_ms":         float64(dbUS) / 1000,
				"db_query_us":         dbUS,
				"sympy_grades":        sympyGrades,
				"sympy_ms":            float64(sympyUS) / 1000,
				"background_jobs":     bgJobs,
				"background_job_ms":   float64(bgUS) / 1000,
				"bandwidth_bytes":     bandwidth,
				"storage_bytes":       storageBytes,
				"quota_denials":       quotaDenials,
				"abuse_flags":         abuseFlags,
			},
		},
		"cost": map[string]any{
			"currency": "USD",
			"actual_provider_reported": map[string]any{
				"amount_minor": actualTotal,
				"records":      billingRecords,
			},
			"estimated_monthly": map[string]any{
				"total_usd":    estimate.TotalUSD,
				"fixed_usd":    estimate.FixedUSD,
				"variable_usd": estimate.VariableUSD,
				"breakdown":    estimate.Breakdown,
				"inputs": map[string]any{
					"web_machines": webMachines, "worker_machines": workerMachines,
					"sympy_machines": sympyMachines, "neon_cu_hours": neonCUHours * scale,
					"storage_gb": storageGB,
				},
				"rate_card": card,
			},
			"allocated_per_user": map[string]any{
				"cost_per_active_user_usd": cost.PerUser(estimate.TotalUSD, activeUsers),
				"cost_per_paying_user_usd": cost.PerUser(estimate.TotalUSD, activePlus),
			},
			"monthly_budget_usd": budget,
			"budget_exceeded":    budgetExceeded,
		},
		"imported_usage_samples": usageSamples,
	}
	w.Header().Set("Cache-Control", "private, no-store")
	writeJSON(w, response)
}

func (s *Server) handleAdminInfrastructureBilling(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	store, ok := s.repo.(storage.InfraBillingStore)
	if !ok {
		writeError(w, "billing import is not available", http.StatusNotImplemented)
		return
	}
	var req infraBillingImportRequest
	if err := decodeJSON(w, r, &req); err != nil {
		return
	}
	if req.AmountMinor < 0 {
		writeError(w, "amount_minor must be non-negative", http.StatusBadRequest)
		return
	}
	importedBy, _ := r.Context().Value(authStudentKey{}).(string)
	inserted, err := store.RecordInfraBillingRecord(r.Context(), storage.InfraBillingRecord{
		Provider: req.Provider, PeriodStart: req.PeriodStart, PeriodEnd: req.PeriodEnd,
		Currency: req.Currency, AmountMinor: req.AmountMinor, Category: req.Category,
		Source: req.Source, Note: req.Note, ImportedBy: importedBy,
	})
	if err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]any{"recorded": inserted, "duplicate": !inserted})
}

func (s *Server) handleAdminInfrastructureUsage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	store, ok := s.repo.(storage.InfraBillingStore)
	if !ok {
		writeError(w, "usage import is not available", http.StatusNotImplemented)
		return
	}
	var req infraUsageImportRequest
	if err := decodeJSON(w, r, &req); err != nil {
		return
	}
	if req.Value < 0 {
		writeError(w, "value must be non-negative", http.StatusBadRequest)
		return
	}
	inserted, err := store.RecordInfraUsageSample(r.Context(), storage.InfraUsageSample{
		Provider: req.Provider, Resource: req.Resource, Metric: req.Metric,
		PeriodStart: req.PeriodStart, PeriodEnd: req.PeriodEnd,
		Value: req.Value, Unit: req.Unit, Source: req.Source,
	})
	if err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]any{"recorded": inserted, "duplicate": !inserted})
}

// Keep the response shape documented for tests and future typed imports.
