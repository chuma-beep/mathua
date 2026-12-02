package server

import (
	"crypto/sha256"
	"encoding/hex"
	"log"
	"strings"

	"github.com/chuma-beep/mathua/internal/storage"
)

// First-party product event names. They are deliberately few and stable; a
// dashboard can be built without a second event vocabulary growing in handlers.
const (
	productEventDiagnosticCompleted = "diagnostic_completed"
	productEventFirstMastery        = "first_mastery"
	productEventReturnReview        = "return_review"
	productEventLearningProgression = "learning_progression"

	productEventPlusOverviewViewed     = "plus_overview_viewed"
	productEventUpgradeCTAClicked      = "upgrade_cta_clicked"
	productEventCheckoutCompleted      = "checkout_completed"
	productEventTrialStarted           = "trial_started"
	productEventTrialConverted         = "trial_converted"
	productEventSubscriptionRenewed    = "subscription_renewed"
	productEventSubscriptionCanceled   = "subscription_canceled"
	productEventPaymentFailed          = "payment_failed"
	productEventRefundIssued           = "refund_issued"
	productEventChargebackOpened       = "chargeback_opened"
	productEventPlusCapabilityDenied   = "plus_capability_denied"
	productEventPlusCapabilityAccessed = "plus_capability_accessed"
)

// productEventStore returns the analytics surface when the repository offers
// it. An embedded or minimal test repository simply records nothing.
func (s *Server) productEventStore() (storage.ProductEventStore, bool) {
	store, ok := s.repo.(storage.ProductEventStore)
	return store, ok
}

// opaqueEventKey hashes client or session identifiers before they reach the
// analytics table. The dedup key must be stable across retries, but it must not
// become a free-text channel: a submission id is client-supplied and could
// contain an email address. The event type is in the prefix, and the table's
// unique key is (student_id, dedup_key), so two learners cannot collide.
func opaqueEventKey(prefix, value string) string {
	sum := sha256.Sum256([]byte(value))
	return prefix + ":" + hex.EncodeToString(sum[:16])
}

// recordProductEvent writes one event. It is best-effort on purpose: analytics
// must never fail a diagnostic, a review or an answer that was already graded.
// An empty identity is skipped rather than inventing an anonymous learner.
func (s *Server) recordProductEvent(studentID, name, dedupKey, conceptID, source string, value int64) {
	studentID = strings.TrimSpace(studentID)
	dedupKey = strings.TrimSpace(dedupKey)
	if studentID == "" || dedupKey == "" {
		return
	}
	store, ok := s.productEventStore()
	if !ok {
		return
	}
	if _, err := store.RecordProductEvent(storage.ProductEvent{
		StudentID: studentID,
		Name:      name,
		DedupKey:  dedupKey,
		ConceptID: conceptID,
		Source:    source,
		Value:     value,
	}); err != nil {
		log.Printf("warning: record product event %s for %s: %v", name, studentID, err)
	}
}

// emitDiagnosticCompleted records one completed diagnostic run. The session id
// is the dedup key, so a retried plan request cannot count the completion twice
// while a legitimate retake remains a separate event.
func (s *Server) emitDiagnosticCompleted(studentID, sessionID string) {
	if sessionID == "" {
		return
	}
	s.recordProductEvent(studentID, productEventDiagnosticCompleted, opaqueEventKey("diagnostic", sessionID), "", "diagnostic", 0)
}

// emitFirstMastery records the first time a learner reaches mastery on one
// concept. The concept id is the dedup key: later correct answers on an already
// mastered concept are progression, not a first mastery.
func (s *Server) emitFirstMastery(studentID, conceptID, source string) {
	if conceptID == "" {
		return
	}
	s.recordProductEvent(studentID, productEventFirstMastery, opaqueEventKey("mastery", conceptID), conceptID, source, 0)
}

// emitReturnReview records one completed review run. It is emitted from the
// answer path only when the run reaches its end, not when it is created, so an
// abandoned session is not learning activity.
func (s *Server) emitReturnReview(studentID, sessionID string) {
	if sessionID == "" {
		return
	}
	s.recordProductEvent(studentID, productEventReturnReview, opaqueEventKey("review", sessionID), "", "review", 0)
}

// emitLearningProgression records one accepted study answer. The submission id
// is chosen once per logical answer by the client and is already the engine's
// idempotency key, so a retry writes no second event. Value is the XP the answer
// earned, never the answer itself.
func (s *Server) emitLearningProgression(studentID, submissionID, conceptID string, xp int) {
	if submissionID == "" {
		return
	}
	s.recordProductEvent(studentID, productEventLearningProgression, opaqueEventKey("submission", submissionID), conceptID, "study", int64(xp))
}

// emitReviewProgression records an accepted review answer with its own source,
// so review work is not indistinguishable from study in the event stream.
func (s *Server) emitReviewProgression(studentID, attemptID, conceptID string, xp int) {
	if attemptID == "" {
		return
	}
	s.recordProductEvent(studentID, productEventLearningProgression,
		"review:"+opaqueEventKey("attempt", attemptID), conceptID, "review", int64(xp))
}

// emitQuizProgression is the quiz path's version. A quiz answer has no client
// submission id, so the quiz session plus concept is the natural retry key.
func (s *Server) emitQuizProgression(studentID, sessionID, conceptID string, xp int) {
	if sessionID == "" || conceptID == "" {
		return
	}
	s.recordProductEvent(studentID, productEventLearningProgression,
		opaqueEventKey("quiz", sessionID+":"+conceptID), conceptID, "quiz", int64(xp))
}
