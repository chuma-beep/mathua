package server

import (
	"encoding/json"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/reasoning"
	"github.com/chuma-beep/mathua/internal/storage"
)

// The Reasoning Lab is a standalone practice surface for data-structures and
// algorithms reasoning. It is intentionally outside the study session: an
// answer here awards no XP, moves no mastery, touches no streak and is never
// read by the scheduler. The only durable record is reasoning_attempts, which
// keeps the verdict and the learner's submission for replay.
//
// The catalogue's private key stays in internal/reasoning. Public exercises are
// served without roles, verdicts, answer ids or dependency edges, and a grade
// response carries only the feedback the learner can act on.

// GET /api/reasoning/exercises
// Optional filters: kind, concept_id.
func (s *Server) handleReasoningExercises(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	if strings.HasPrefix(studentID, "guest_") {
		writeError(w, "create an account to use the reasoning lab", http.StatusForbidden)
		return
	}
	all, err := reasoning.Catalogue()
	if err != nil {
		writeError(w, "reasoning catalogue is unavailable", http.StatusServiceUnavailable)
		return
	}
	kind := strings.TrimSpace(r.URL.Query().Get("kind"))
	conceptID := strings.TrimSpace(r.URL.Query().Get("concept_id"))
	public := make([]reasoning.PublicExercise, 0, len(all))
	for i := range all {
		if kind != "" && string(all[i].Kind) != kind {
			continue
		}
		if conceptID != "" && all[i].ConceptID != conceptID {
			continue
		}
		public = append(public, all[i].Public())
	}
	sort.Slice(public, func(i, j int) bool {
		if public[i].Kind != public[j].Kind {
			return public[i].Kind < public[j].Kind
		}
		return public[i].ID < public[j].ID
	})
	writeJSON(w, map[string]any{"exercises": public})
}

// POST /api/reasoning/attempts
// GET  /api/reasoning/attempts
func (s *Server) handleReasoningAttempts(w http.ResponseWriter, r *http.Request) {
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	if strings.HasPrefix(studentID, "guest_") {
		writeError(w, "create an account to use the reasoning lab", http.StatusForbidden)
		return
	}
	store, ok := s.repo.(storage.ReasoningStore)
	if !ok {
		writeError(w, "reasoning history is unavailable", http.StatusServiceUnavailable)
		return
	}
	switch r.Method {
	case http.MethodGet:
		attempts, err := store.ListReasoningAttempts(studentID, 20)
		if err != nil {
			writeError(w, "could not read reasoning history", http.StatusInternalServerError)
			return
		}
		summary, err := store.ListReasoningSummary(studentID)
		if err != nil {
			writeError(w, "could not read reasoning summary", http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]any{"attempts": attempts, "summary": summary})
	case http.MethodPost:
		var req struct {
			ExerciseID string               `json:"exercise_id"`
			AttemptKey string               `json:"attempt_key"`
			Submission reasoning.Submission `json:"submission"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
			writeError(w, "invalid request body", http.StatusBadRequest)
			return
		}
		req.ExerciseID = strings.TrimSpace(req.ExerciseID)
		req.AttemptKey = strings.TrimSpace(req.AttemptKey)
		if req.ExerciseID == "" {
			writeError(w, "exercise_id is required", http.StatusBadRequest)
			return
		}
		if len(req.AttemptKey) > 128 {
			writeError(w, "attempt_key is too long", http.StatusBadRequest)
			return
		}
		exercise, found := reasoning.Lookup(req.ExerciseID)
		if !found {
			writeError(w, "exercise not found", http.StatusNotFound)
			return
		}
		if req.AttemptKey != "" {
			if existing, ok, err := store.GetReasoningAttempt(studentID, req.AttemptKey); err != nil {
				writeError(w, "could not read the attempt", http.StatusInternalServerError)
				return
			} else if ok {
				if existing.ExerciseID != req.ExerciseID {
					writeError(w, "attempt_key was already used for a different exercise", http.StatusConflict)
					return
				}
				writeReasoningAttempt(w, existing)
				return
			}
		}
		verdict := reasoning.Grade(exercise, req.Submission)
		submission, _ := json.Marshal(reasoning.Translate(exercise, req.Submission))
		now := time.Now().UTC()
		saved, _, err := store.RecordReasoningAttempt(storage.ReasoningAttempt{
			StudentID:  studentID,
			ExerciseID: exercise.ID,
			Kind:       string(exercise.Kind),
			ConceptID:  exercise.ConceptID,
			Submission: string(submission),
			AttemptKey: req.AttemptKey,
			Score:      verdict.Score,
			Correct:    verdict.Correct,
			Feedback:   verdict.Feedback,
			CreatedAt:  now,
		})
		if err != nil {
			writeError(w, "could not record the attempt", http.StatusInternalServerError)
			return
		}
		writeReasoningAttempt(w, saved)
	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func writeReasoningAttempt(w http.ResponseWriter, attempt storage.ReasoningAttempt) {
	writeJSON(w, map[string]any{
		"attempt_id":  attempt.ID,
		"exercise_id": attempt.ExerciseID,
		"kind":        attempt.Kind,
		"concept_id":  attempt.ConceptID,
		"correct":     attempt.Correct,
		"score":       attempt.Score,
		"feedback":    attempt.Feedback,
		"created_at":  attempt.CreatedAt,
	})
}
