package main

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/storage"
)

func TestMigrateSQLiteToPostgresRoundTrip(t *testing.T) {
	pgDSN := os.Getenv("TEST_POSTGRES_DSN")
	if pgDSN == "" {
		t.Skip("TEST_POSTGRES_DSN not set")
	}

	sqlitePath := filepath.Join(t.TempDir(), "mathua-source.db")
	srcStore, err := storage.NewSQLiteStore(sqlitePath)
	if err != nil {
		t.Fatalf("NewSQLiteStore: %v", err)
	}

	now := time.Now().UTC().Truncate(time.Second)

	// Populate representative parent and child tables, including BOOLEAN, BYTEA,
	// SERIAL/BIGSERIAL sequences, billing records, tokens and server sessions.
	student, err := srcStore.CreateStudent("Ada Lovelace")
	if err != nil {
		t.Fatalf("CreateStudent: %v", err)
	}
	if err := srcStore.UpsertProgress(&storage.ConceptProgress{
		StudentID:  student.ID,
		ConceptID:  "algebra.linear_equations",
		Status:     "PRACTICING",
		Streak:     2,
		BestStreak: 2,
		Attempts:   3,
		SM2EFactor: 2.5,
	}); err != nil {
		t.Fatalf("UpsertProgress: %v", err)
	}
	sess, err := srcStore.CreateSession(student.ID)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	if _, err := srcStore.RecordAttempt(storage.AttemptEntry{
		SessionID:      sess.ID,
		StudentID:      student.ID,
		ConceptID:      "algebra.linear_equations",
		Answer:         "42",
		Expected:       "42",
		Correct:        true,
		ElapsedSeconds: 12.5,
		Timestamp:      now,
		Source:         "practice",
	}); err != nil {
		t.Fatalf("RecordAttempt: %v", err)
	}
	if err := srcStore.PersonalTokens().CreatePersonalToken(storage.PersonalAccessToken{
		ID:          "pat_migrate_1",
		StudentID:   student.ID,
		Name:        "Claude Desktop",
		TokenPrefix: "mth_dead",
		TokenHash:   "deadbeef0123456789abcdef0123456789abcdef0123456789abcdef01234567",
		Scopes:      "mcp:read",
		CreatedAt:   now,
	}); err != nil {
		t.Fatalf("CreatePersonalToken: %v", err)
	}
	applied, outcome, err := srcStore.ApplyBillingEvent(
		storage.BillingSubscriptionRecord{
			StudentID:              student.ID,
			Provider:               "paddle",
			ProviderCustomerID:     "ctm_mig_1",
			ProviderSubscriptionID: "sub_mig_1",
			PriceID:                "pri_pro_monthly",
			Status:                 "active",
			CurrentPeriodEnd:       now.Add(30 * 24 * time.Hour),
			LastEventAt:            now,
			UpdatedAt:              now,
		},
		storage.BillingEventRecord{
			Provider:               "paddle",
			EventID:                "evt_mig_1",
			EventType:              "subscription.activated",
			StudentID:              student.ID,
			ProviderSubscriptionID: "sub_mig_1",
			OccurredAt:             now,
			ReceivedAt:             now,
			Outcome:                "applied",
			Detail:                 "activated",
		},
		storage.EntitlementRecord{
			StudentID:  student.ID,
			Plan:       "pro",
			Status:     "active",
			Source:     "paddle",
			ValidUntil: now.Add(30 * 24 * time.Hour),
			UpdatedAt:  now,
		},
	)
	if err != nil || !applied || outcome != "applied" {
		t.Fatalf("ApplyBillingEvent: applied=%v outcome=%q err=%v", applied, outcome, err)
	}
	if err := srcStore.UpsertServerSession(
		"quiz_session",
		"sess-mig-1",
		`{"id":"sess-mig-1"}`,
		now.Add(time.Hour).Format(time.RFC3339),
	); err != nil {
		t.Fatalf("UpsertServerSession: %v", err)
	}
	if err := srcStore.SaveDiagnosticSession("diag-mig-1", student.ID, []byte("diagnostic-bytes-payload")); err != nil {
		t.Fatalf("SaveDiagnosticSession: %v", err)
	}
	if _, err := srcStore.AIEcosystem().UpsertAIRoutingPrefs(storage.AIRoutingPrefsRecord{
		StudentID:               student.ID,
		ExplicitFallbackEnabled: true,
	}); err != nil {
		t.Fatalf("UpsertAIRoutingPrefs: %v", err)
	}
	if err := srcStore.Close(); err != nil {
		t.Fatalf("close sqlite: %v", err)
	}

	ctx := context.Background()

	// 1. Dry-run succeeds and writes zero rows to Postgres.
	drySummary, err := Migrate(ctx, Options{
		SQLitePath:  sqlitePath,
		PostgresDSN: pgDSN,
		DryRun:      true,
	})
	if err != nil {
		t.Fatalf("dry-run Migrate: %v", err)
	}
	if drySummary.TotalSQLiteRows < 8 {
		t.Fatalf("expected >= 8 source rows in dry-run, got %d", drySummary.TotalSQLiteRows)
	}

	// 2. Full migration copies all rows and resets sequences.
	summary, err := Migrate(ctx, Options{
		SQLitePath:  sqlitePath,
		PostgresDSN: pgDSN,
		BatchSize:   2,
	})
	if err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if summary.SequencesReset == 0 {
		t.Fatalf("expected Postgres sequences to be reset, got 0")
	}

	// 3. Re-running migration is idempotent (ON CONFLICT DO NOTHING).
	summary2, err := Migrate(ctx, Options{
		SQLitePath:  sqlitePath,
		PostgresDSN: pgDSN,
		BatchSize:   2,
	})
	if err != nil {
		t.Fatalf("second (idempotent) Migrate: %v", err)
	}
	if summary2.TotalSQLiteRows != summary.TotalSQLiteRows {
		t.Fatalf("source row total drifted: %d vs %d", summary2.TotalSQLiteRows, summary.TotalSQLiteRows)
	}

	// 4. Verify Postgres store reads migrated data cleanly and can insert new
	// rows using the advanced sequences without key collisions.
	pgStore, err := storage.NewPostgresStore(pgDSN)
	if err != nil {
		t.Fatalf("NewPostgresStore: %v", err)
	}
	defer pgStore.Close()

	gotStudent, err := pgStore.GetStudent(student.ID)
	if err != nil || gotStudent == nil || gotStudent.Name != "Ada Lovelace" {
		t.Fatalf("GetStudent after migration: student=%+v err=%v", gotStudent, err)
	}
	gotSub, err := pgStore.GetBillingSubscription(student.ID)
	if err != nil || gotSub == nil || gotSub.ProviderSubscriptionID != "sub_mig_1" {
		t.Fatalf("GetBillingSubscription after migration: sub=%+v err=%v", gotSub, err)
	}
	gotPrefs, err := pgStore.AIEcosystem().GetAIRoutingPrefs(student.ID)
	if err != nil || gotPrefs == nil || !gotPrefs.ExplicitFallbackEnabled {
		t.Fatalf("GetAIRoutingPrefs BOOLEAN round-trip failed: prefs=%+v err=%v", gotPrefs, err)
	}
	gotVal, _, ok, err := pgStore.GetServerSession("quiz_session", "sess-mig-1")
	if err != nil || !ok || gotVal != `{"id":"sess-mig-1"}` {
		t.Fatalf("GetServerSession round-trip failed: ok=%v val=%q err=%v", ok, gotVal, err)
	}
	gotDiag, found, err := pgStore.LoadDiagnosticSession("diag-mig-1")
	if err != nil || !found || string(gotDiag) != "diagnostic-bytes-payload" {
		t.Fatalf("LoadDiagnosticSession BYTEA round-trip failed: found=%v data=%q err=%v", found, string(gotDiag), err)
	}
	pgSess, err := pgStore.CreateSession(student.ID)
	if err != nil {
		t.Fatalf("pgStore.CreateSession after migration: %v", err)
	}
	if _, err := pgStore.RecordAttempt(storage.AttemptEntry{
		SessionID:      pgSess.ID,
		StudentID:      student.ID,
		ConceptID:      "algebra.linear_equations",
		Answer:         "43",
		Expected:       "42",
		Correct:        false,
		ElapsedSeconds: 8.0,
		Timestamp:      now.Add(time.Minute),
		Source:         "practice",
	}); err != nil {
		t.Fatalf("RecordAttempt after sequence reset failed: %v", err)
	}

	// Verify exact attempt count = 2 in Postgres.
	rawPG, err := sql.Open("pgx", pgDSN)
	if err != nil {
		t.Fatalf("sql.Open pgx: %v", err)
	}
	defer rawPG.Close()
	var attemptCount int
	if err := rawPG.QueryRow(`SELECT COUNT(*) FROM attempts WHERE student_id = $1`, student.ID).Scan(&attemptCount); err != nil {
		t.Fatalf("count attempts: %v", err)
	}
	if attemptCount != 2 {
		t.Fatalf("expected 2 attempts after post-migration insert, got %d", attemptCount)
	}
}

func TestDisambiguateUsername(t *testing.T) {
	seen := make(map[string]bool)
	if got := disambiguateUsername("wisdom", "cb69a601-a3c0", seen); got != "wisdom" {
		t.Fatalf("first row should keep original username, got %q", got)
	}
	if got := disambiguateUsername("Wisdom", "e550affd-1c8a", seen); got != "Wisdom_e550af" {
		t.Fatalf("case-insensitive duplicate should be suffixed, got %q", got)
	}
	if got := disambiguateUsername("wisdom", "e550af99-9999", seen); got != "wisdom_e550af_2" {
		t.Fatalf("colliding suffix should increment counter, got %q", got)
	}
}
