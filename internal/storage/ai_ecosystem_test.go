package storage

import (
	"testing"
	"time"
)

func TestAIEcosystemStorageIsolationAndUsage(t *testing.T) {
	store, err := NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("new sqlite store: %v", err)
	}
	defer store.Close()

	alice, err := store.CreateStudent("Alice")
	if err != nil {
		t.Fatalf("create alice: %v", err)
	}
	bob, err := store.CreateStudent("Bob")
	if err != nil {
		t.Fatalf("create bob: %v", err)
	}

	eco := store.AIEcosystem()
	// Multiple connections including two accounts for the same provider.
	_, err = eco.UpsertAIConnection(AIConnectionRecord{
		ID:               "conn_or_1",
		StudentID:        alice.ID,
		ProviderID:       "openrouter",
		Label:            "Personal OpenRouter",
		ConnectionType:   "aggregator_key",
		DefaultModel:     "google/gemini-2.5-flash",
		KeyHint:          "sk-or-...1234",
		SpendingLimitUSD: 10.0,
	})
	if err != nil {
		t.Fatalf("upsert conn_or_1: %v", err)
	}
	_, err = eco.UpsertAIConnection(AIConnectionRecord{
		ID:             "conn_or_2",
		StudentID:      alice.ID,
		ProviderID:     "openrouter",
		Label:          "Lab OpenRouter",
		ConnectionType: "aggregator_key",
		DefaultModel:   "deepseek/deepseek-chat",
		KeyHint:        "sk-or-...9999",
	})
	if err != nil {
		t.Fatalf("upsert conn_or_2: %v", err)
	}

	aliceConns, err := eco.ListAIConnections(alice.ID)
	if err != nil || len(aliceConns) != 2 {
		t.Fatalf("expected 2 connections for alice, got %d err=%v", len(aliceConns), err)
	}
	// Bob must never see Alice's connections.
	bobConn, err := eco.GetAIConnection(bob.ID, "conn_or_1")
	if err != nil || bobConn != nil {
		t.Fatalf("expected nil for bob reading alice connection, got %+v err=%v", bobConn, err)
	}

	// Routing prefs default to explicit fallback off and round-trip cleanly.
	_, err = eco.UpsertAIRoutingPrefs(AIRoutingPrefsRecord{
		StudentID:                 alice.ID,
		DefaultConnectionID:       "conn_or_1",
		DefaultModel:              "google/gemini-2.5-flash",
		TaskRoutesJSON:            `{"socratic_tutor":{"connection_id":"conn_or_2","model":"deepseek/deepseek-chat"}}`,
		ExplicitFallbackEnabled:   false,
		FallbackConnectionIDsJSON: `[]`,
	})
	if err != nil {
		t.Fatalf("upsert prefs: %v", err)
	}
	prefs, err := eco.GetAIRoutingPrefs(alice.ID)
	if err != nil || prefs == nil || prefs.DefaultConnectionID != "conn_or_1" || prefs.ExplicitFallbackEnabled {
		t.Fatalf("unexpected prefs: %+v err=%v", prefs, err)
	}

	// Record and summarize usage per student and connection.
	now := time.Now().UTC()
	if err := eco.RecordAIUsageEvent(AIUsageEventRecord{
		StudentID:          alice.ID,
		ConnectionID:       "conn_or_1",
		ProviderID:         "openrouter",
		UnderlyingProvider: "google",
		ModelID:            "google/gemini-2.5-flash",
		TaskKey:            "socratic_tutor",
		PromptTokens:       500,
		OutputTokens:       200,
		EstimatedCostUSD:   0.0025,
		CreatedAt:          now,
	}); err != nil {
		t.Fatalf("record usage: %v", err)
	}

	spend, err := eco.MonthlySpendForConnection(alice.ID, "conn_or_1", now.Add(-time.Hour))
	if err != nil || spend < 0.0024 {
		t.Fatalf("unexpected spend=%f err=%v", spend, err)
	}
	bobEvents, err := eco.ListAIUsageEvents(bob.ID, 10)
	if err != nil || len(bobEvents) != 0 {
		t.Fatalf("expected 0 events for bob, got %d", len(bobEvents))
	}

	// Non-owner cannot delete; owner can.
	deleted, err := eco.DeleteAIConnection(bob.ID, "conn_or_1")
	if err != nil || deleted {
		t.Fatalf("expected bob delete false, got %v err=%v", deleted, err)
	}
	deleted, err = eco.DeleteAIConnection(alice.ID, "conn_or_1")
	if err != nil || !deleted {
		t.Fatalf("expected alice delete true, got %v err=%v", deleted, err)
	}
}
