package server

import (
	"encoding/json"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/entitlements"
	"github.com/chuma-beep/mathua/internal/reasoning"
	"github.com/chuma-beep/mathua/internal/storage"
)

// The Reasoning Lab is a standalone practice surface for mathematical
// argument. It is intentionally outside the study session: an answer here
// awards no XP, moves no mastery, touches no streak and is never read by the
// scheduler. The only durable record is reasoning_attempts, which keeps the
// verdict and the learner's submission for replay.
//
// The catalogue's private key stays in internal/reasoning. Public exercises are
// served without roles, verdicts, answer ids, dependency edges or explanations,
// and a grade response carries only the feedback the learner can act on.

const samplerLockedMessage = "Mathua Plus is required for the full Reasoning Lab"

// GET /api/reasoning/exercises
// Optional filters: domain, kind, concept_id, mode=recommended.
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
	entitled := s.entitlementForStudent(studentID).Allows(entitlements.CapabilityReasoningLab)

	domain := strings.TrimSpace(r.URL.Query().Get("domain"))
	kind := strings.TrimSpace(r.URL.Query().Get("kind"))
	conceptID := strings.TrimSpace(r.URL.Query().Get("concept_id"))
	recommended := strings.TrimSpace(r.URL.Query().Get("mode")) == "recommended"

	visible := make([]reasoning.Exercise, 0, len(all))
	for i := range all {
		e := &all[i]
		if !entitled && !e.IsSampler {
			continue
		}
		if domain != "" && e.Domain != domain {
			continue
		}
		if kind != "" && string(e.Kind) != kind {
			continue
		}
		if conceptID != "" && e.ConceptID != conceptID {
			continue
		}
		visible = append(visible, *e)
	}

	// A recommended request carries its own order, so the client does not have
	// to fetch the catalogue and then a second ranking pass. The sampler set is
	// still sorted for a Free account, which has no ranking to apply.
	if recommended && entitled {
		visible = s.orderRecommended(studentID, visible)
	}

	public := make([]reasoning.PublicExercise, 0, len(visible))
	for i := range visible {
		public = append(public, visible[i].Public())
	}
	if !recommended || !entitled {
		sort.Slice(public, func(i, j int) bool {
			if public[i].Domain != public[j].Domain {
				return public[i].Domain < public[j].Domain
			}
			if public[i].Kind != public[j].Kind {
				return public[i].Kind < public[j].Kind
			}
			return public[i].ID < public[j].ID
		})
	}

	response := map[string]any{
		"exercises":     public,
		"domain_counts": reasoning.DomainCounts(all),
		"is_sampler":    !entitled,
	}
	if recommended {
		// The order is already the answer. Echo it as ids so a client that keeps
		// its own list can align without recomputing the ranking.
		ids := make([]string, 0, len(public))
		for i := range public {
			ids = append(ids, public[i].ID)
		}
		response["recommended_ids"] = ids
	}
	if !entitled {
		response["locked_total"] = len(all) - countSamplers(all)
	}
	writeJSON(w, response)
}

// GET /api/reasoning/index
// Public counts, used by Learn, Concept and Course Mapper to link only to
// concepts that actually have drills. It carries no exercise bodies.
func (s *Server) handleReasoningIndex(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s.reasoningIndexCacheOnce.Do(func() {
		all, err := reasoning.Catalogue()
		if err != nil {
			return
		}
		byConcept := map[string]int{}
		for i := range all {
			byConcept[all[i].ConceptID]++
		}
		if built, berr := buildPreencodedJSON(map[string]any{
			"total":      len(all),
			"by_domain":  reasoning.DomainCounts(all),
			"by_concept": byConcept,
		}); berr == nil {
			s.reasoningIndexCache = built
		}
	})
	if s.reasoningIndexCache != nil {
		s.reasoningIndexCache.serve(w, r, "public, max-age=3600, stale-while-revalidate=86400")
		return
	}
	writeError(w, "reasoning catalogue is unavailable", http.StatusServiceUnavailable)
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
	entitled := s.entitlementForStudent(studentID).Allows(entitlements.CapabilityReasoningLab)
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
		rollup, err := store.ListReasoningRollup(studentID)
		if err != nil {
			writeError(w, "could not read reasoning history", http.StatusInternalServerError)
			return
		}
		now := time.Now().UTC()
		byExercise := make(map[string]any, len(rollup))
		for _, row := range rollup {
			solved := row.LastScore == 100
			byExercise[row.ExerciseID] = map[string]any{
				"attempts":          row.Attempts,
				"best_score":        row.BestScore,
				"last_score":        row.LastScore,
				"solved":            solved,
				"last_attempted_at": row.LastAttemptedAt,
				"needs_review":      reasoning.ReviewDue(row.SolvedCount, row.Attempts, row.LastScore, row.LastAttemptedAt, now),
			}
		}
		writeJSON(w, map[string]any{"attempts": attempts, "summary": summary, "by_exercise": byExercise})
	case http.MethodPost:
		var req struct {
			ExerciseID   string               `json:"exercise_id"`
			AttemptKey   string               `json:"attempt_key"`
			SocraticMode bool                 `json:"socratic_mode"`
			Submission   reasoning.Submission `json:"submission"`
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
		if !entitled && !exercise.IsSampler {
			writeError(w, samplerLockedMessage, http.StatusForbidden)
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
				explanation := ""
				if existing.Correct {
					explanation = exercise.Explanation
				} else {
					// A retry of a key that was already stored must reveal what the
					// fresh POST would have revealed. That is the explanation on a
					// correct answer, or once two misses precede the retry.
					prior, err := store.CountReasoningAttempts(studentID, exercise.ID)
					if err != nil {
						writeError(w, "could not read the attempt count", http.StatusInternalServerError)
						return
					}
					if prior >= 3 {
						explanation = exercise.Explanation
					}
				}
				writeReasoningAttempt(w, existing, explanation, "")
				return
			}
		}
		prior, err := store.CountReasoningAttempts(studentID, exercise.ID)
		if err != nil {
			writeError(w, "could not read the attempt count", http.StatusInternalServerError)
			return
		}
		verdict := reasoning.Grade(exercise, req.Submission)
		explanation := verdict.Explanation
		if explanation == "" && prior >= 2 {
			// A learner who has missed twice has earned the reason even if the
			// third attempt is also wrong, so a stuck learner is never left
			// without the mathematics.
			explanation = exercise.Explanation
		}
		feedback := verdict.Feedback
		socraticHint := verdict.SocraticHint
		if req.SocraticMode && !verdict.Correct && prior == 0 {
			diag := reasoning.Diagnose(exercise, req.Submission)
			if diag.SocraticFeedback != "" {
				feedback = diag.SocraticFeedback
			}
			if diag.SocraticHint != "" {
				socraticHint = diag.SocraticHint
			}
		}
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
			Feedback:   feedback,
			CreatedAt:  now,
		})
		if err != nil {
			writeError(w, "could not record the attempt", http.StatusInternalServerError)
			return
		}
		writeReasoningAttempt(w, saved, explanation, socraticHint)
	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// orderRecommended sorts the visible exercises by the learner's own study
// state. The ranking is deliberately simple and explainable:
//
//  1. due for review, because a missed or due item is the cheapest win;
//  2. unsolved and named in a confirmed Course Mapper map;
//  3. unsolved and in the learner's active concept progress;
//  4. remaining unsolved;
//  5. solved and not yet due.
//
// Within a rank the order is domain, kind and id, so the queue is stable across
// requests and a learner does not see it reshuffle on every load.
func (s *Server) orderRecommended(studentID string, exercises []reasoning.Exercise) []reasoning.Exercise {
	rank := make(map[string]int, len(exercises))
	for i := range exercises {
		rank[exercises[i].ID] = 4
	}
	now := time.Now().UTC()
	if store, ok := s.repo.(storage.ReasoningStore); ok {
		if rollup, err := store.ListReasoningRollup(studentID); err == nil {
			for _, row := range rollup {
				if _, ok := rank[row.ExerciseID]; !ok {
					continue
				}
				switch {
				case reasoning.ReviewDue(row.SolvedCount, row.Attempts, row.LastScore, row.LastAttemptedAt, now):
					rank[row.ExerciseID] = 0
				case row.LastScore == 100:
					rank[row.ExerciseID] = 5
				}
			}
		}
	}
	active := s.activeConcepts(studentID)
	mapped := s.courseMappedConcepts(studentID)
	for i := range exercises {
		id := exercises[i].ID
		if rank[id] == 5 {
			continue
		}
		if mapped[exercises[i].ConceptID] && !solvedExercise(rank[id]) {
			if rank[id] > 1 {
				rank[id] = 1
			}
		}
		if active[exercises[i].ConceptID] && rank[id] > 2 {
			rank[id] = 2
		}
	}
	out := append([]reasoning.Exercise(nil), exercises...)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if rank[a.ID] != rank[b.ID] {
			return rank[a.ID] < rank[b.ID]
		}
		if a.Domain != b.Domain {
			return a.Domain < b.Domain
		}
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.ID < b.ID
	})
	return out
}

// solvedExercise reports whether a rank means the item is finished and not due.
func solvedExercise(rank int) bool { return rank == 5 }

func (s *Server) activeConcepts(studentID string) map[string]bool {
	out := map[string]bool{}
	progress, err := s.repo.GetAllProgress(studentID)
	if err != nil {
		return out
	}
	for id, p := range progress {
		// Placement seeding writes UNSEEN prerequisite-closure rows. They are not
		// learner activity, so a concept nobody has opened must not outrank the
		// rest of the queue.
		if p.Status == "UNSEEN" && p.LastAttempted == nil {
			continue
		}
		out[id] = true
	}
	return out
}

func (s *Server) courseMappedConcepts(studentID string) map[string]bool {
	out := map[string]bool{}
	mapper, ok := s.repo.(storage.CourseMapperStore)
	if !ok {
		return out
	}
	maps, err := mapper.ListCourseMaps(studentID)
	if err != nil {
		return out
	}
	for _, m := range maps {
		if m.Status != "confirmed" {
			continue
		}
		_, topics, err := mapper.GetCourseMap(studentID, m.ID)
		if err != nil {
			continue
		}
		for _, t := range topics {
			if t.ConceptID != "" && t.Status != "excluded" {
				out[t.ConceptID] = true
			}
		}
	}
	return out
}

func countSamplers(all []reasoning.Exercise) int {
	n := 0
	for i := range all {
		if all[i].IsSampler {
			n++
		}
	}
	return n
}

func writeReasoningAttempt(w http.ResponseWriter, attempt storage.ReasoningAttempt, explanation, socraticHint string) {
	payload := map[string]any{
		"attempt_id":  attempt.ID,
		"exercise_id": attempt.ExerciseID,
		"kind":        attempt.Kind,
		"concept_id":  attempt.ConceptID,
		"correct":     attempt.Correct,
		"score":       attempt.Score,
		"feedback":    attempt.Feedback,
		"explanation": explanation,
		"created_at":  attempt.CreatedAt,
	}
	if socraticHint != "" {
		payload["socratic_hint"] = socraticHint
	}
	writeJSON(w, payload)
}
