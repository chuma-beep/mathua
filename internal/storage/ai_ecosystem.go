package storage

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// AIConnectionRecord stores non-secret metadata for one learner AI provider
// connection. Secret API keys live strictly in internal/credentials keyed by
// (student_id, "ai:" + provider_id, id).
type AIConnectionRecord struct {
	ID               string    `json:"id"`
	StudentID        string    `json:"-"`
	ProviderID       string    `json:"provider_id"`
	Label            string    `json:"label"`
	ConnectionType   string    `json:"connection_type"`
	Region           string    `json:"region"`
	BaseURL          string    `json:"base_url,omitempty"`
	APIFormat        string    `json:"api_format"`
	ExecutionMode    string    `json:"execution_mode"` // server | browser_local
	DefaultModel     string    `json:"default_model"`
	KeyHint          string    `json:"key_hint"`
	SpendingLimitUSD float64   `json:"spending_limit_usd"`
	LastTestStatus   string    `json:"last_test_status,omitempty"`
	LastTestError    string    `json:"last_test_error,omitempty"`
	LastTestedAt     time.Time `json:"last_tested_at,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// AIRoutingPrefsRecord holds a learner's explicit default connection, per-task
// routing overrides and explicit fallback consent.
type AIRoutingPrefsRecord struct {
	StudentID                 string    `json:"-"`
	DefaultConnectionID       string    `json:"default_connection_id"`
	DefaultModel              string    `json:"default_model"`
	TaskRoutesJSON            string    `json:"task_routes_json"`
	ExplicitFallbackEnabled   bool      `json:"explicit_fallback_enabled"`
	FallbackConnectionIDsJSON string    `json:"fallback_connection_ids_json"`
	FallbackConsentAt         time.Time `json:"fallback_consent_at,omitempty"`
	DataDisclosureAckAt       time.Time `json:"data_disclosure_ack_at,omitempty"`
	UpdatedAt                 time.Time `json:"updated_at"`
}

// AIUsageEventRecord records one attributed AI request for a learner and
// connection (including underlying_provider for aggregators like OpenRouter).
type AIUsageEventRecord struct {
	ID                 int64     `json:"id"`
	StudentID          string    `json:"-"`
	ConnectionID       string    `json:"connection_id"`
	ProviderID         string    `json:"provider_id"`
	UnderlyingProvider string    `json:"underlying_provider,omitempty"`
	ModelID            string    `json:"model_id"`
	TaskKey            string    `json:"task_key"`
	PromptTokens       int       `json:"prompt_tokens"`
	OutputTokens       int       `json:"output_tokens"`
	EstimatedCostUSD   float64   `json:"estimated_cost_usd"`
	Currency           string    `json:"currency"`
	Status             string    `json:"status"`
	LatencyMS          int       `json:"latency_ms"`
	CreatedAt          time.Time `json:"created_at"`
}

// AIUsageSummary aggregates monthly usage per connection for one learner.
type AIUsageSummary struct {
	ConnectionID     string  `json:"connection_id"`
	ProviderID       string  `json:"provider_id"`
	Requests         int     `json:"requests"`
	PromptTokens     int     `json:"prompt_tokens"`
	OutputTokens     int     `json:"output_tokens"`
	EstimatedCostUSD float64 `json:"estimated_cost_usd"`
}

// AIEcosystemStore is implemented by both SQLiteStore and PostgresStore.
type AIEcosystemStore interface {
	UpsertAIConnection(rec AIConnectionRecord) (AIConnectionRecord, error)
	GetAIConnection(studentID, connectionID string) (*AIConnectionRecord, error)
	ListAIConnections(studentID string) ([]AIConnectionRecord, error)
	UpdateAIConnectionTest(studentID, connectionID, status, errMsg string, testedAt time.Time) error
	DeleteAIConnection(studentID, connectionID string) (bool, error)

	GetAIRoutingPrefs(studentID string) (*AIRoutingPrefsRecord, error)
	UpsertAIRoutingPrefs(rec AIRoutingPrefsRecord) (AIRoutingPrefsRecord, error)

	RecordAIUsageEvent(ev AIUsageEventRecord) error
	ListAIUsageEvents(studentID string, limit int) ([]AIUsageEventRecord, error)
	SummarizeAIUsageSince(studentID string, since time.Time) ([]AIUsageSummary, error)
	MonthlySpendForConnection(studentID, connectionID string, since time.Time) (float64, error)
}

type aiEcosystemAccess struct {
	db     *sql.DB
	rebind func(string) string
}

func (s *SQLiteStore) AIEcosystem() AIEcosystemStore {
	return aiEcosystemAccess{db: s.db, rebind: func(q string) string { return q }}
}

func (s *PostgresStore) AIEcosystem() AIEcosystemStore {
	return aiEcosystemAccess{db: s.db, rebind: rebindDollars}
}

func (a aiEcosystemAccess) UpsertAIConnection(rec AIConnectionRecord) (AIConnectionRecord, error) {
	rec.ID = strings.TrimSpace(rec.ID)
	rec.StudentID = strings.TrimSpace(rec.StudentID)
	rec.ProviderID = strings.TrimSpace(rec.ProviderID)
	rec.Label = strings.TrimSpace(rec.Label)
	if rec.ID == "" || rec.StudentID == "" || rec.ProviderID == "" || rec.Label == "" {
		return AIConnectionRecord{}, fmt.Errorf("ai connection: id, student_id, provider_id and label are required")
	}
	if rec.ConnectionType == "" {
		rec.ConnectionType = "direct_api_key"
	}
	if rec.Region == "" {
		rec.Region = "global"
	}
	if rec.APIFormat == "" {
		rec.APIFormat = "openai"
	}
	if rec.ExecutionMode == "" {
		rec.ExecutionMode = "server"
	}
	now := time.Now().UTC()
	if rec.CreatedAt.IsZero() {
		rec.CreatedAt = now
	}
	if rec.UpdatedAt.IsZero() {
		rec.UpdatedAt = now
	}
	var testedNs int64
	if !rec.LastTestedAt.IsZero() {
		testedNs = rec.LastTestedAt.UnixNano()
	}

	_, err := a.db.ExecContext(context.Background(), a.rebind(`
		INSERT INTO ai_connections (
			id, student_id, provider_id, label, connection_type, region,
			base_url, api_format, execution_mode, default_model, key_hint,
			spending_limit_usd, last_test_status, last_test_error, last_tested_at,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			label = excluded.label,
			connection_type = excluded.connection_type,
			region = excluded.region,
			base_url = excluded.base_url,
			api_format = excluded.api_format,
			execution_mode = excluded.execution_mode,
			default_model = excluded.default_model,
			key_hint = excluded.key_hint,
			spending_limit_usd = excluded.spending_limit_usd,
			updated_at = excluded.updated_at
		WHERE ai_connections.student_id = excluded.student_id
	`),
		rec.ID, rec.StudentID, rec.ProviderID, rec.Label, rec.ConnectionType, rec.Region,
		rec.BaseURL, rec.APIFormat, rec.ExecutionMode, rec.DefaultModel, rec.KeyHint,
		rec.SpendingLimitUSD, rec.LastTestStatus, rec.LastTestError, testedNs,
		rec.CreatedAt.UnixNano(), rec.UpdatedAt.UnixNano(),
	)
	if err != nil {
		return AIConnectionRecord{}, fmt.Errorf("ai connection: upsert: %w", err)
	}
	return rec, nil
}

func (a aiEcosystemAccess) GetAIConnection(studentID, connectionID string) (*AIConnectionRecord, error) {
	if strings.TrimSpace(studentID) == "" || strings.TrimSpace(connectionID) == "" {
		return nil, nil
	}
	var rec AIConnectionRecord
	var testedNs, createdNs, updatedNs int64
	err := a.db.QueryRowContext(context.Background(), a.rebind(`
		SELECT id, student_id, provider_id, label, connection_type, region,
		       base_url, api_format, execution_mode, default_model, key_hint,
		       spending_limit_usd, last_test_status, last_test_error, last_tested_at,
		       created_at, updated_at
		FROM ai_connections
		WHERE id = ? AND student_id = ?
	`), connectionID, studentID).Scan(
		&rec.ID, &rec.StudentID, &rec.ProviderID, &rec.Label, &rec.ConnectionType, &rec.Region,
		&rec.BaseURL, &rec.APIFormat, &rec.ExecutionMode, &rec.DefaultModel, &rec.KeyHint,
		&rec.SpendingLimitUSD, &rec.LastTestStatus, &rec.LastTestError, &testedNs,
		&createdNs, &updatedNs,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ai connection: get: %w", err)
	}
	if testedNs > 0 {
		rec.LastTestedAt = time.Unix(0, testedNs).UTC()
	}
	rec.CreatedAt = time.Unix(0, createdNs).UTC()
	rec.UpdatedAt = time.Unix(0, updatedNs).UTC()
	return &rec, nil
}

func (a aiEcosystemAccess) ListAIConnections(studentID string) ([]AIConnectionRecord, error) {
	if strings.TrimSpace(studentID) == "" {
		return []AIConnectionRecord{}, nil
	}
	rows, err := a.db.QueryContext(context.Background(), a.rebind(`
		SELECT id, student_id, provider_id, label, connection_type, region,
		       base_url, api_format, execution_mode, default_model, key_hint,
		       spending_limit_usd, last_test_status, last_test_error, last_tested_at,
		       created_at, updated_at
		FROM ai_connections
		WHERE student_id = ?
		ORDER BY updated_at DESC, id ASC
	`), studentID)
	if err != nil {
		return nil, fmt.Errorf("ai connection: list: %w", err)
	}
	defer rows.Close()
	out := make([]AIConnectionRecord, 0)
	for rows.Next() {
		var rec AIConnectionRecord
		var testedNs, createdNs, updatedNs int64
		if err := rows.Scan(
			&rec.ID, &rec.StudentID, &rec.ProviderID, &rec.Label, &rec.ConnectionType, &rec.Region,
			&rec.BaseURL, &rec.APIFormat, &rec.ExecutionMode, &rec.DefaultModel, &rec.KeyHint,
			&rec.SpendingLimitUSD, &rec.LastTestStatus, &rec.LastTestError, &testedNs,
			&createdNs, &updatedNs,
		); err != nil {
			return nil, fmt.Errorf("ai connection: scan: %w", err)
		}
		if testedNs > 0 {
			rec.LastTestedAt = time.Unix(0, testedNs).UTC()
		}
		rec.CreatedAt = time.Unix(0, createdNs).UTC()
		rec.UpdatedAt = time.Unix(0, updatedNs).UTC()
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (a aiEcosystemAccess) UpdateAIConnectionTest(studentID, connectionID, status, errMsg string, testedAt time.Time) error {
	if testedAt.IsZero() {
		testedAt = time.Now().UTC()
	}
	_, err := a.db.ExecContext(context.Background(), a.rebind(`
		UPDATE ai_connections
		SET last_test_status = ?, last_test_error = ?, last_tested_at = ?, updated_at = ?
		WHERE id = ? AND student_id = ?
	`), status, errMsg, testedAt.UnixNano(), testedAt.UnixNano(), connectionID, studentID)
	return err
}

func (a aiEcosystemAccess) DeleteAIConnection(studentID, connectionID string) (bool, error) {
	res, err := a.db.ExecContext(context.Background(), a.rebind(`
		DELETE FROM ai_connections WHERE id = ? AND student_id = ?
	`), connectionID, studentID)
	if err != nil {
		return false, fmt.Errorf("ai connection: delete: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, nil
	}
	return n > 0, nil
}

func (a aiEcosystemAccess) GetAIRoutingPrefs(studentID string) (*AIRoutingPrefsRecord, error) {
	if strings.TrimSpace(studentID) == "" {
		return nil, nil
	}
	var rec AIRoutingPrefsRecord
	var consentNs, ackNs, updatedNs int64
	err := a.db.QueryRowContext(context.Background(), a.rebind(`
		SELECT student_id, default_connection_id, default_model, task_routes_json,
		       explicit_fallback_enabled, fallback_connection_ids_json,
		       fallback_consent_at, data_disclosure_ack_at, updated_at
		FROM ai_routing_prefs
		WHERE student_id = ?
	`), studentID).Scan(
		&rec.StudentID, &rec.DefaultConnectionID, &rec.DefaultModel, &rec.TaskRoutesJSON,
		&rec.ExplicitFallbackEnabled, &rec.FallbackConnectionIDsJSON,
		&consentNs, &ackNs, &updatedNs,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ai routing prefs: get: %w", err)
	}
	if consentNs > 0 {
		rec.FallbackConsentAt = time.Unix(0, consentNs).UTC()
	}
	if ackNs > 0 {
		rec.DataDisclosureAckAt = time.Unix(0, ackNs).UTC()
	}
	rec.UpdatedAt = time.Unix(0, updatedNs).UTC()
	return &rec, nil
}

func (a aiEcosystemAccess) UpsertAIRoutingPrefs(rec AIRoutingPrefsRecord) (AIRoutingPrefsRecord, error) {
	rec.StudentID = strings.TrimSpace(rec.StudentID)
	if rec.StudentID == "" {
		return AIRoutingPrefsRecord{}, fmt.Errorf("ai routing prefs: student_id is required")
	}
	if rec.TaskRoutesJSON == "" {
		rec.TaskRoutesJSON = "{}"
	}
	if rec.FallbackConnectionIDsJSON == "" {
		rec.FallbackConnectionIDsJSON = "[]"
	}
	if rec.UpdatedAt.IsZero() {
		rec.UpdatedAt = time.Now().UTC()
	}
	var consentNs, ackNs int64
	if !rec.FallbackConsentAt.IsZero() {
		consentNs = rec.FallbackConsentAt.UnixNano()
	}
	if !rec.DataDisclosureAckAt.IsZero() {
		ackNs = rec.DataDisclosureAckAt.UnixNano()
	}
	_, err := a.db.ExecContext(context.Background(), a.rebind(`
		INSERT INTO ai_routing_prefs (
			student_id, default_connection_id, default_model, task_routes_json,
			explicit_fallback_enabled, fallback_connection_ids_json,
			fallback_consent_at, data_disclosure_ack_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(student_id) DO UPDATE SET
			default_connection_id = excluded.default_connection_id,
			default_model = excluded.default_model,
			task_routes_json = excluded.task_routes_json,
			explicit_fallback_enabled = excluded.explicit_fallback_enabled,
			fallback_connection_ids_json = excluded.fallback_connection_ids_json,
			fallback_consent_at = excluded.fallback_consent_at,
			data_disclosure_ack_at = excluded.data_disclosure_ack_at,
			updated_at = excluded.updated_at
	`),
		rec.StudentID, rec.DefaultConnectionID, rec.DefaultModel, rec.TaskRoutesJSON,
		rec.ExplicitFallbackEnabled, rec.FallbackConnectionIDsJSON,
		consentNs, ackNs, rec.UpdatedAt.UnixNano(),
	)
	if err != nil {
		return AIRoutingPrefsRecord{}, fmt.Errorf("ai routing prefs: upsert: %w", err)
	}
	return rec, nil
}

func (a aiEcosystemAccess) RecordAIUsageEvent(ev AIUsageEventRecord) error {
	if strings.TrimSpace(ev.StudentID) == "" || strings.TrimSpace(ev.ConnectionID) == "" {
		return fmt.Errorf("ai usage event: student_id and connection_id are required")
	}
	if ev.Currency == "" {
		ev.Currency = "USD"
	}
	if ev.Status == "" {
		ev.Status = "ok"
	}
	if ev.CreatedAt.IsZero() {
		ev.CreatedAt = time.Now().UTC()
	}
	_, err := a.db.ExecContext(context.Background(), a.rebind(`
		INSERT INTO ai_usage_events (
			student_id, connection_id, provider_id, underlying_provider, model_id,
			task_key, prompt_tokens, output_tokens, estimated_cost_usd, currency,
			status, latency_ms, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`),
		ev.StudentID, ev.ConnectionID, ev.ProviderID, ev.UnderlyingProvider, ev.ModelID,
		ev.TaskKey, ev.PromptTokens, ev.OutputTokens, ev.EstimatedCostUSD, ev.Currency,
		ev.Status, ev.LatencyMS, ev.CreatedAt.UnixNano(),
	)
	if err != nil {
		return fmt.Errorf("ai usage event: record: %w", err)
	}
	return nil
}

func (a aiEcosystemAccess) ListAIUsageEvents(studentID string, limit int) ([]AIUsageEventRecord, error) {
	if strings.TrimSpace(studentID) == "" {
		return []AIUsageEventRecord{}, nil
	}
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	rows, err := a.db.QueryContext(context.Background(), a.rebind(`
		SELECT id, student_id, connection_id, provider_id, underlying_provider, model_id,
		       task_key, prompt_tokens, output_tokens, estimated_cost_usd, currency,
		       status, latency_ms, created_at
		FROM ai_usage_events
		WHERE student_id = ?
		ORDER BY created_at DESC
		LIMIT ?
	`), studentID, limit)
	if err != nil {
		return nil, fmt.Errorf("ai usage event: list: %w", err)
	}
	defer rows.Close()
	out := make([]AIUsageEventRecord, 0)
	for rows.Next() {
		var ev AIUsageEventRecord
		var createdNs int64
		if err := rows.Scan(
			&ev.ID, &ev.StudentID, &ev.ConnectionID, &ev.ProviderID, &ev.UnderlyingProvider, &ev.ModelID,
			&ev.TaskKey, &ev.PromptTokens, &ev.OutputTokens, &ev.EstimatedCostUSD, &ev.Currency,
			&ev.Status, &ev.LatencyMS, &createdNs,
		); err != nil {
			return nil, fmt.Errorf("ai usage event: scan: %w", err)
		}
		ev.CreatedAt = time.Unix(0, createdNs).UTC()
		out = append(out, ev)
	}
	return out, rows.Err()
}

func (a aiEcosystemAccess) SummarizeAIUsageSince(studentID string, since time.Time) ([]AIUsageSummary, error) {
	if strings.TrimSpace(studentID) == "" {
		return []AIUsageSummary{}, nil
	}
	rows, err := a.db.QueryContext(context.Background(), a.rebind(`
		SELECT connection_id, provider_id, COUNT(*), COALESCE(SUM(prompt_tokens), 0),
		       COALESCE(SUM(output_tokens), 0), COALESCE(SUM(estimated_cost_usd), 0)
		FROM ai_usage_events
		WHERE student_id = ? AND created_at >= ?
		GROUP BY connection_id, provider_id
		ORDER BY COALESCE(SUM(estimated_cost_usd), 0) DESC, COUNT(*) DESC
	`), studentID, since.UnixNano())
	if err != nil {
		return nil, fmt.Errorf("ai usage summary: %w", err)
	}
	defer rows.Close()
	out := make([]AIUsageSummary, 0)
	for rows.Next() {
		var row AIUsageSummary
		if err := rows.Scan(
			&row.ConnectionID, &row.ProviderID, &row.Requests,
			&row.PromptTokens, &row.OutputTokens, &row.EstimatedCostUSD,
		); err != nil {
			return nil, fmt.Errorf("ai usage summary scan: %w", err)
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func (a aiEcosystemAccess) MonthlySpendForConnection(studentID, connectionID string, since time.Time) (float64, error) {
	var total float64
	err := a.db.QueryRowContext(context.Background(), a.rebind(`
		SELECT COALESCE(SUM(estimated_cost_usd), 0)
		FROM ai_usage_events
		WHERE student_id = ? AND connection_id = ? AND created_at >= ?
	`), studentID, connectionID, since.UnixNano()).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("ai usage spend: %w", err)
	}
	return total, nil
}
