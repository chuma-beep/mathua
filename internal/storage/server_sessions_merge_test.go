package storage

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestMergeServerSessionsPreservesConcurrentQuestions(t *testing.T) {
	ctx := context.Background()
	repo := newTestStore(t)
	merger, ok := repo.(ServerSessionMerger)
	if !ok {
		t.Fatalf("store %T lacks ServerSessionMerger", repo)
	}
	kind, key := "study_expected", "student-1|concept-1"
	expires := "2026-12-19T00:00:00Z"
	merge := func(question, answer string) func(string) (string, error) {
		return func(existing string) (string, error) {
			return mergeStudyJSON(existing, question, answer)
		}
	}
	if _, err := merger.MergeServerSessions(ctx, []ServerSessionMerge{
		{Kind: kind, Key: key, ExpiresAt: expires, Merge: merge("Q1", "1")},
	}); err != nil {
		t.Fatalf("first merge: %v", err)
	}
	values, err := merger.MergeServerSessions(ctx, []ServerSessionMerge{
		{Kind: kind, Key: key, ExpiresAt: expires, Merge: merge("Q2", "2")},
	})
	if err != nil {
		t.Fatalf("second merge: %v", err)
	}
	if len(values) != 1 || !containsAll(values[0], `"Q1"`, `"Q2"`, `"1"`, `"2"`) {
		t.Fatalf("merged value lost questions: %s", values)
	}
	// A merge that returns the same value must still be idempotent.
	values, err = merger.MergeServerSessions(ctx, []ServerSessionMerge{
		{Kind: kind, Key: key, ExpiresAt: expires, Merge: merge("Q1", "1")},
	})
	if err != nil || len(values) != 1 || !containsAll(values[0], `"Q1"`, `"Q2"`) {
		t.Fatalf("idempotent merge: values=%v err=%v", values, err)
	}
}

func mergeStudyJSON(existing, question, answer string) (string, error) {
	// Small independent JSON merge for the storage test so it does not depend
	// on the engine package.
	out := map[string]map[string]string{}
	if existing != "" {
		if err := json.Unmarshal([]byte(existing), &out); err != nil {
			return "", err
		}
	}
	out[question] = map[string]string{"answer": answer, "explanation": "why"}
	blob, err := json.Marshal(out)
	return string(blob), err
}

func containsAll(s string, parts ...string) bool {
	for _, p := range parts {
		if !strings.Contains(s, p) {
			return false
		}
	}
	return true
}
