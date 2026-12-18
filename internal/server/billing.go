package server

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/billing"
	"github.com/chuma-beep/mathua/internal/billing/paddle"
	"github.com/chuma-beep/mathua/internal/entitlements"
	"github.com/chuma-beep/mathua/internal/storage"
)

// billingWebhookMaxBytes bounds one provider callback. A webhook carries
// identifiers and timestamps, not documents, so a few kilobytes is generous.
const billingWebhookMaxBytes = 64 << 10

// billingStatus is the provider-neutral answer the settings and upgrade pages
// render. It deliberately separates the subscription record from the resolved
// entitlement: a canceled subscription can still carry access until the
// paid-through date, and the UI must be able to say both things.
type billingStatus struct {
	Configured          bool   `json:"configured"`
	CheckoutAvailable   bool   `json:"checkout_available"`
	PricesApproved      bool   `json:"prices_approved"`
	Provider            string `json:"provider"`
	Plan                string `json:"plan"`
	Status              string `json:"status"`
	Source              string `json:"source"`
	ValidUntil          string `json:"valid_until,omitempty"`
	TrialEndsAt         string `json:"trial_ends_at,omitempty"`
	CurrentPeriodEnd    string `json:"current_period_end,omitempty"`
	CancelAt            string `json:"cancel_at,omitempty"`
	CanceledAt          string `json:"canceled_at,omitempty"`
	GraceUntil          string `json:"grace_until,omitempty"`
	ProviderCustomerID  string `json:"provider_customer_id,omitempty"`
	ProviderProductName string `json:"provider_product_name,omitempty"`
	Message             string `json:"message"`
}

func (s *Server) billingStore() (storage.BillingStore, bool) {
	store, ok := s.repo.(storage.BillingStore)
	return store, ok
}

// billingConfigured reports whether a webhook secret exists. It does not mean
// a merchant account has been approved or that checkout is open. Those are
// separate external gates and the status payload says so independently.
func (s *Server) billingConfigured() bool {
	return strings.TrimSpace(s.billingSecret) != ""
}

func (s *Server) billingProviderName() string {
	if name := strings.TrimSpace(s.billingProvider); name != "" {
		return name
	}
	return "manual"
}

// handleBillingStatus returns the caller's own billing state. It is a read:
// no subscription can be created, changed or cancelled here.
func (s *Server) handleBillingStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "sign in to see subscription status", http.StatusUnauthorized)
		return
	}
	s.recordProductEvent(studentID, productEventPlusOverviewViewed,
		opaqueEventKey("plus-overview", time.Now().UTC().Format("2006-01-02")), "", "settings", 0)

	ent := s.entitlementForStudent(studentID)
	status := billingStatus{
		Configured: s.billingConfigured(),
		Provider:   s.billingProviderName(),
		Plan:       string(ent.Plan),
		Status:     string(ent.Status),
		Message:    "Billing is not open yet. No payment can be taken from this page.",
	}
	if s.paddle != nil && (s.paddle.WebhookReady() || s.paddle.Configured()) {
		status.Provider = "paddle"
		status.Configured = s.paddle.Configured()
		status.CheckoutAvailable = s.paddle.Configured() && s.billingCheckoutEnabled
		isLive := s.paddle.Environment() == "production"
		status.PricesApproved = isLive && status.CheckoutAvailable
		switch {
		case status.CheckoutAvailable && isLive:
			status.Message = "Mathua Plus checkout is active via Paddle."
		case status.CheckoutAvailable:
			status.Message = "Paddle sandbox checkout is enabled for testing. No live payment is taken."
		case s.paddle.Configured() && isLive:
			status.Message = "Paddle is configured. Checkout is closed until the owner enables it."
		case s.paddle.Configured():
			status.Message = "Paddle sandbox is configured. Checkout is closed until the owner enables it."
		default:
			status.Message = "Paddle is not fully configured. No checkout can be created."
		}
	}
	if store, ok := s.repo.(storage.EntitlementStore); ok {
		if rec, err := store.GetEntitlement(studentID); err == nil && rec != nil {
			status.Source = rec.Source
			status.ValidUntil = formatBillingTime(rec.ValidUntil)
		}
	}
	if store, ok := s.billingStore(); ok {
		if sub, err := store.GetBillingSubscription(studentID); err == nil && sub != nil {
			status.TrialEndsAt = formatBillingTime(sub.TrialEndsAt)
			status.CurrentPeriodEnd = formatBillingTime(sub.CurrentPeriodEnd)
			status.CancelAt = formatBillingTime(sub.CancelAt)
			status.CanceledAt = formatBillingTime(sub.CanceledAt)
			status.GraceUntil = formatBillingTime(sub.GraceUntil)
			status.ProviderCustomerID = sub.ProviderCustomerID
			if sub.Provider != "" {
				status.Provider = sub.Provider
			}
		}
	}
	if ent.Status == entitlements.StatusOwner {
		status.Source = "owner"
		status.Message = "Owner account includes every Mathua Plus capability. No subscription or payment is needed."
	} else if ent.Status == entitlements.StatusAdmin {
		status.Source = "admin"
		status.Message = "Admin account includes every Mathua Plus capability. No subscription or payment is needed."
	} else if ent.Contributor {
		status.Source = "contributor"
		status.Message = "Approved contributor access includes every Mathua Plus capability. No subscription or payment is needed."
	} else if ent.AccessSource == adminPlusGrantSource {
		status.Source = adminPlusGrantSource
		if status.ValidUntil != "" && isIndefinitePlusGrant(status.ValidUntil) {
			status.ValidUntil = ""
		}
		if status.ValidUntil != "" {
			status.Message = "Mathua Plus access was granted by an administrator until the date shown. No subscription or payment is needed."
		} else {
			status.Message = "Mathua Plus access was granted by an administrator. No subscription or payment is needed."
		}
	} else if ent.Premium {
		status.Message = "Mathua Plus is active. Access continues until the date shown."
	}
	writeJSON(w, status)
}

// handleBillingCancel schedules the caller's own subscription to end at the
// close of the paid period. It is the step the account deletion rule points at:
// the server refuses to delete an account with a live subscription, so a learner
// must be able to cancel without asking support.
//
// It changes no local state. Paddle is the source of truth, and the
// subscription.updated webhook records the cancel date when the provider
// confirms it. Writing CancelAt here would show a cancellation the provider
// might reject, and the learner would find out when the next charge arrived.
func (s *Server) handleBillingCancel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "sign in to cancel a subscription", http.StatusUnauthorized)
		return
	}
	if !s.registeredAccount(studentID) {
		writeError(w, "register the account before managing a subscription", http.StatusForbidden)
		return
	}
	store, ok := s.billingStore()
	if !ok {
		writeError(w, "billing is not open yet", http.StatusConflict)
		return
	}
	sub, err := store.GetBillingSubscription(studentID)
	if err != nil {
		log.Printf("billing cancel: read subscription: %v", err)
		writeError(w, "could not read the subscription", http.StatusInternalServerError)
		return
	}
	if sub == nil || sub.ProviderSubscriptionID == "" {
		writeError(w, "there is no subscription to cancel", http.StatusConflict)
		return
	}
	if sub.Provider != "paddle" {
		writeError(w, "this subscription is managed outside Mathua", http.StatusConflict)
		return
	}
	if !sub.CancelAt.IsZero() {
		writeJSON(w, map[string]any{
			"ok":        true,
			"cancel_at": formatBillingTime(sub.CancelAt),
			"message":   "The cancellation is already scheduled.",
		})
		return
	}
	switch sub.Status {
	case "active", "trialing", "past_due":
	default:
		writeError(w, "this subscription is not active", http.StatusConflict)
		return
	}
	if s.paddle == nil {
		writeError(w, "billing is not open yet", http.StatusConflict)
		return
	}
	if err := s.paddle.CancelSubscription(r.Context(), sub.ProviderSubscriptionID); err != nil {
		log.Printf("billing cancel: %v", err)
		writeError(w, "the provider did not confirm the cancellation", http.StatusBadGateway)
		return
	}
	s.invalidateEntitlementCache(studentID)
	writeJSON(w, map[string]any{
		"ok":      true,
		"message": "Cancellation scheduled. Access continues until the paid period ends.",
	})
}

// handleBillingPortal mints a Paddle customer portal session for the caller.
// The portal is where a learner updates the card, downloads invoices and sees
// receipts, so Mathua never stores payment details and support does not have to
// forward invoice requests by hand.
func (s *Server) handleBillingPortal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "sign in to manage billing", http.StatusUnauthorized)
		return
	}
	if !s.registeredAccount(studentID) {
		writeError(w, "register the account before managing billing", http.StatusForbidden)
		return
	}
	store, ok := s.billingStore()
	if !ok {
		writeError(w, "billing is not open yet", http.StatusConflict)
		return
	}
	sub, err := store.GetBillingSubscription(studentID)
	if err != nil {
		log.Printf("billing portal: read subscription: %v", err)
		writeError(w, "could not read the subscription", http.StatusInternalServerError)
		return
	}
	if sub == nil || sub.Provider != "paddle" || sub.ProviderCustomerID == "" {
		writeError(w, "there is no Paddle customer record for this account", http.StatusConflict)
		return
	}
	if s.paddle == nil {
		writeError(w, "billing is not open yet", http.StatusConflict)
		return
	}
	var subscriptionIDs []string
	if sub.ProviderSubscriptionID != "" {
		subscriptionIDs = []string{sub.ProviderSubscriptionID}
	}
	link, err := s.paddle.CreatePortalSession(r.Context(), sub.ProviderCustomerID, subscriptionIDs)
	if err != nil {
		log.Printf("billing portal: %v", err)
		writeError(w, "the provider did not open a billing portal", http.StatusBadGateway)
		return
	}
	writeJSON(w, map[string]any{"url": link})
}

// handleBillingEvents returns the caller's own billing audit trail. Provider
// payloads are not echoed; only the event name, time and processing outcome.
func (s *Server) handleBillingEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "sign in to see billing history", http.StatusUnauthorized)
		return
	}
	store, ok := s.billingStore()
	if !ok {
		writeJSON(w, map[string]any{"events": []any{}})
		return
	}
	events, err := store.ListBillingEvents(studentID, 50)
	if err != nil {
		writeError(w, "could not read billing history", http.StatusInternalServerError)
		return
	}
	out := make([]map[string]any, 0, len(events))
	for _, e := range events {
		out = append(out, map[string]any{
			"event_id":    e.EventID,
			"event":       e.EventType,
			"occurred_at": formatBillingTime(e.OccurredAt),
			"outcome":     e.Outcome,
		})
	}
	writeJSON(w, map[string]any{"events": out})
}

// handleBillingCheckout creates a Paddle checkout transaction for a registered
// free account when checkout is enabled, or returns 503 when billing is off.
func (s *Server) handleBillingCheckout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "sign in before upgrading", http.StatusUnauthorized)
		return
	}
	// A guest id is disposable and can be re-claimed, so a purchase made under
	// one would be tied to a row the buyer cannot keep. Checkout requires a
	// registered account before any provider call.
	if !s.registeredAccount(studentID) {
		writeError(w, "create an account before upgrading", http.StatusForbidden)
		return
	}
	// An account that already has Plus (paid or contributor) must not be sold a
	// second subscription.
	if ent := s.entitlementForStudent(studentID); ent.Plan != entitlements.PlanFree {
		writeError(w, "this account already has Plus", http.StatusConflict)
		return
	}
	s.recordProductEvent(studentID, productEventUpgradeCTAClicked,
		opaqueEventKey("upgrade-cta", time.Now().UTC().Format("2006-01-02")), "", "upgrade", 0)
	if s.paddle == nil || !s.billingCheckoutEnabled || !s.paddle.Configured() {
		writeError(w, "online checkout is not enabled on this server", http.StatusServiceUnavailable)
		return
	}
	var req struct {
		Plan string `json:"plan"`
	}
	_ = decodeJSON(w, r, &req)
	plan := strings.ToLower(strings.TrimSpace(req.Plan))
	if plan == "" {
		plan = "monthly"
	}
	if s.paddle.PriceID(plan) == "" {
		writeError(w, "choose monthly or annual billing", http.StatusBadRequest)
		return
	}
	checkout, err := s.paddle.CreateCheckout(r.Context(), studentID, plan)
	if err != nil {
		writeError(w, "could not create checkout", http.StatusBadGateway)
		return
	}
	writeJSON(w, map[string]any{
		"checkout_url":   checkout.URL,
		"transaction_id": checkout.TransactionID,
		"environment":    s.paddle.Environment(),
	})
}

// handleBillingWebhook verifies and applies one provider event. The signature
// covers the exact bytes received, so a body cannot be altered after signing.
// Processing is idempotent in storage by (provider, event_id).
func (s *Server) handleBillingWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, billingWebhookMaxBytes)
	body, err := io.ReadAll(r.Body)
	if err != nil || len(body) == 0 {
		writeError(w, "could not read the webhook body", http.StatusBadRequest)
		return
	}
	now := time.Now().UTC()

	// Paddle sends Paddle-Signature over the exact bytes. A request with that
	// header is never downgraded to the manual verifier: a provider event must
	// not become valid by removing its signature.
	if s.paddle != nil && s.paddle.WebhookReady() && r.Header.Get("Paddle-Signature") != "" {
		if err := s.paddle.VerifyWebhook(body, r.Header.Get("Paddle-Signature"), now); err != nil {
			writeError(w, "invalid webhook signature", http.StatusUnauthorized)
			return
		}
		event, err := paddle.ParseEvent(body)
		if err != nil {
			writeError(w, "malformed paddle webhook", http.StatusBadRequest)
			return
		}
		if tx, ok, txErr := paddle.ParseTransactionRecord(body); txErr != nil {
			log.Printf("billing: parse payment record: %v", txErr)
		} else if ok {
			s.recordBillingTransactionFromProvider(r.Context(), storage.BillingTransactionRecord{
				Provider:               "paddle",
				ProviderTransactionID:  tx.ProviderTransactionID,
				EventID:                tx.EventID,
				StudentID:              tx.StudentID,
				ProviderCustomerID:     tx.CustomerID,
				ProviderSubscriptionID: tx.SubscriptionID,
				Kind:                   tx.Kind,
				Status:                 tx.Status,
				Currency:               tx.Currency,
				GrossMinor:             tx.GrossMinor,
				FeeMinor:               tx.FeeMinor,
				NetMinor:               tx.NetMinor,
				OccurredAt:             tx.OccurredAt,
				Source:                 "paddle_webhook",
			})
		}
		s.applyVerifiedBillingEvent(w, event, "paddle", now)
		return
	}

	// When the provider verifier is configured, the legacy X-Mathua-Signature
	// path must be off: its HMAC can be replayed, and leaving it live on the
	// same endpoint defeats the provider signature.
	if s.paddle != nil && s.paddle.WebhookReady() {
		writeError(w, "billing webhook requires a provider signature", http.StatusUnauthorized)
		return
	}
	if !s.billingConfigured() {
		writeError(w, "billing webhook is not configured", http.StatusServiceUnavailable)
		return
	}
	if !validBillingSignature(s.billingSecret, body, r.Header.Get("X-Mathua-Signature")) {
		writeError(w, "invalid webhook signature", http.StatusUnauthorized)
		return
	}
	var payload struct {
		ID               string `json:"id"`
		Type             string `json:"type"`
		StudentID        string `json:"student_id"`
		SubscriptionID   string `json:"subscription_id"`
		CustomerID       string `json:"customer_id"`
		PriceID          string `json:"price_id"`
		OccurredAt       string `json:"occurred_at"`
		CurrentPeriodEnd string `json:"current_period_end"`
		TrialEndsAt      string `json:"trial_ends_at"`
		CancelAt         string `json:"cancel_at"`
		GraceUntil       string `json:"grace_until"`
		Kind             string `json:"kind"`
		Status           string `json:"status"`
		Currency         string `json:"currency"`
		GrossMinor       int64  `json:"gross_minor"`
		FeeMinor         int64  `json:"fee_minor"`
		NetMinor         int64  `json:"net_minor"`
		TransactionID    string `json:"transaction_id"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		writeError(w, "malformed webhook payload", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(payload.ID) == "" || strings.TrimSpace(payload.StudentID) == "" {
		writeError(w, "webhook needs an event id and a student id", http.StatusBadRequest)
		return
	}
	event := billing.Event{
		ID:               payload.ID,
		Type:             billing.EventType(payload.Type),
		StudentID:        payload.StudentID,
		SubscriptionID:   payload.SubscriptionID,
		CustomerID:       payload.CustomerID,
		PriceID:          payload.PriceID,
		OccurredAt:       parseBillingTime(payload.OccurredAt, now),
		CurrentPeriodEnd: parseBillingTime(payload.CurrentPeriodEnd, time.Time{}),
		TrialEndsAt:      parseBillingTime(payload.TrialEndsAt, time.Time{}),
		CancelAt:         parseBillingTime(payload.CancelAt, time.Time{}),
		GraceUntil:       parseBillingTime(payload.GraceUntil, time.Time{}),
	}
	if payload.Kind != "" || payload.GrossMinor != 0 || payload.FeeMinor != 0 || payload.NetMinor != 0 {
		s.recordBillingTransactionFromProvider(r.Context(), storage.BillingTransactionRecord{
			Provider:               s.billingProviderName(),
			ProviderTransactionID:  payload.TransactionID,
			EventID:                payload.ID,
			StudentID:              payload.StudentID,
			ProviderCustomerID:     payload.CustomerID,
			ProviderSubscriptionID: payload.SubscriptionID,
			Kind:                   payload.Kind,
			Status:                 payload.Status,
			Currency:               payload.Currency,
			GrossMinor:             payload.GrossMinor,
			FeeMinor:               payload.FeeMinor,
			NetMinor:               payload.NetMinor,
			OccurredAt:             event.OccurredAt,
			Source:                 "webhook",
		})
	}
	s.applyVerifiedBillingEvent(w, event, s.billingProviderName(), now)
}

func (s *Server) recordBillingTransactionFromProvider(ctx context.Context, rec storage.BillingTransactionRecord) {
	store, ok := s.repo.(storage.BillingRevenueStore)
	if !ok {
		return
	}
	if rec.Kind == "" {
		return
	}
	if _, err := store.RecordBillingTransaction(ctx, rec); err != nil {
		log.Printf("billing: record transaction: %v", err)
	}
}

// applyVerifiedBillingEvent resolves the learner, enforces provider ownership
// and applies one already-authenticated event. It is shared by the manual
// test adapter and Paddle so idempotency and entitlement writes have one path.
func (s *Server) applyVerifiedBillingEvent(w http.ResponseWriter, event billing.Event, provider string, now time.Time) {
	store, ok := s.billingStore()
	if !ok {
		writeError(w, "billing storage is not available", http.StatusServiceUnavailable)
		return
	}
	// A verified webhook for a price this deployment does not sell is not a
	// subscription change here, whatever the provider says.
	if event.PriceID != "" && s.paddle != nil {
		if event.PriceID != s.paddle.PriceID("monthly") && event.PriceID != s.paddle.PriceID("annual") {
			log.Printf("billing: ignoring event %s for an unknown price %s", event.ID, event.PriceID)
			writeJSON(w, map[string]any{"ok": true, "outcome": "ignored"})
			return
		}
	}
	eventRecord := storage.BillingEventRecord{
		Provider:               provider,
		EventID:                event.ID,
		EventType:              string(event.Type),
		ProviderSubscriptionID: event.SubscriptionID,
		OccurredAt:             event.OccurredAt,
		ReceivedAt:             now,
	}
	// The stored subscription is read inside this transaction and locked for the
	// write, so two webhooks cannot both decide against the same previous row.
	applied, outcome, err := store.ApplyVerifiedBillingEvent(
		provider, event.StudentID, event.SubscriptionID, event.CustomerID, eventRecord,
		func(studentID string, prev *storage.BillingSubscriptionRecord) (storage.BillingDecision, error) {
			event.StudentID = studentID
			var previous billing.Subscription
			if prev != nil {
				previous = billing.Subscription{
					StudentID:              prev.StudentID,
					Provider:               prev.Provider,
					ProviderCustomerID:     prev.ProviderCustomerID,
					ProviderSubscriptionID: prev.ProviderSubscriptionID,
					PriceID:                prev.PriceID,
					Status:                 prev.Status,
					CurrentPeriodEnd:       prev.CurrentPeriodEnd,
					TrialEndsAt:            prev.TrialEndsAt,
					CancelAt:               prev.CancelAt,
					CanceledAt:             prev.CanceledAt,
					GraceUntil:             prev.GraceUntil,
					LastEventAt:            prev.LastEventAt,
					UpdatedAt:              prev.UpdatedAt,
				}
			}
			// Transaction events often arrive before the subscription event and
			// carry no billing period. The subscription event is the one that
			// grants access, so an activation-shaped event with no period is
			// ignored, not widened to a lifetime grant. A known period from the
			// stored subscription is reused.
			// Reuse a known period only while the subscription is paying. A
			// canceled or past-due row's old period must not be copied onto a
			// paid invoice: that silently reactivates a dead subscription.
			reusable := prev != nil && (prev.Status == "active" || prev.Status == "trialing")
			if (billingNeedsPeriod(event.Type) || event.Type == billing.EventSubscriptionCancel) && event.CurrentPeriodEnd.IsZero() && reusable {
				event.CurrentPeriodEnd = prev.CurrentPeriodEnd
			}
			if billingNeedsPeriod(event.Type) && event.CurrentPeriodEnd.IsZero() {
				return storage.BillingDecision{Outcome: "ignored"}, nil
			}
			decision, applyErr := billing.Apply(&previous, event, now)
			if applyErr == billing.ErrUnknownEvent {
				return storage.BillingDecision{Outcome: "ignored"}, nil
			}
			if applyErr != nil {
				return storage.BillingDecision{}, applyErr
			}
			sub := decision.Subscription
			return storage.BillingDecision{
				Subscription: storage.BillingSubscriptionRecord{
					StudentID:              sub.StudentID,
					Provider:               sub.Provider,
					ProviderCustomerID:     sub.ProviderCustomerID,
					ProviderSubscriptionID: sub.ProviderSubscriptionID,
					PriceID:                sub.PriceID,
					Status:                 sub.Status,
					CurrentPeriodEnd:       sub.CurrentPeriodEnd,
					TrialEndsAt:            sub.TrialEndsAt,
					CancelAt:               sub.CancelAt,
					CanceledAt:             sub.CanceledAt,
					GraceUntil:             sub.GraceUntil,
					LastEventAt:            sub.LastEventAt,
					UpdatedAt:              now,
				},
				Entitlement: storage.EntitlementRecord{
					StudentID:  studentID,
					Plan:       decision.State.Plan,
					Status:     decision.State.Status,
					Source:     "billing:" + provider,
					ValidUntil: decision.State.ValidUntil,
					GraceUntil: decision.State.GraceUntil,
					UpdatedAt:  now,
				},
				Outcome: "applied",
			}, nil
		})
	if err != nil {
		if errors.Is(err, storage.ErrBillingConflict) {
			writeError(w, "provider identity belongs to another account", http.StatusConflict)
			return
		}
		writeError(w, "could not apply the billing event", http.StatusInternalServerError)
		return
	}
	if applied {
		s.invalidateEntitlementCache(event.StudentID)
		s.emitBillingProductEvent(event)
	}
	writeJSON(w, map[string]any{"ok": true, "outcome": outcome})
}

// billingNeedsPeriod lists the event types that grant or extend access and
// therefore must carry a paid-through date.
func billingNeedsPeriod(t billing.EventType) bool {
	switch t {
	case billing.EventTrialConverted, billing.EventSubscriptionActive,
		billing.EventSubscriptionRenewed, billing.EventSubscriptionReact,
		billing.EventInvoicePaid, billing.EventSubscriptionCancelScheduled:
		return true
	default:
		return false
	}
}

// emitBillingProductEvent records a commercial event only after the verified
// state transition committed. A duplicate event is never counted twice because
// the provider event id is the dedup key.
func (s *Server) emitBillingProductEvent(event billing.Event) {
	name := ""
	switch event.Type {
	case billing.EventSubscriptionActive, billing.EventInvoicePaid:
		name = productEventCheckoutCompleted
	case billing.EventTrialStarted:
		name = productEventTrialStarted
	case billing.EventTrialConverted:
		name = productEventTrialConverted
	case billing.EventSubscriptionRenewed:
		name = productEventSubscriptionRenewed
	case billing.EventSubscriptionCancel:
		name = productEventSubscriptionCanceled
	case billing.EventPaymentFailed:
		name = productEventPaymentFailed
	case billing.EventRefundIssued:
		name = productEventRefundIssued
	case billing.EventChargebackOpened:
		name = productEventChargebackOpened
	default:
		return
	}
	s.recordProductEvent(event.StudentID, name, opaqueEventKey("billing", event.ID), "", "billing", 0)
}

func validBillingSignature(secret string, body []byte, header string) bool {
	header = strings.TrimSpace(header)
	if header == "" || secret == "" {
		return false
	}
	if strings.HasPrefix(header, "sha256=") {
		header = strings.TrimPrefix(header, "sha256=")
	}
	got, err := hex.DecodeString(header)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hmac.Equal(got, mac.Sum(nil))
}

func parseBillingTime(value string, fallback time.Time) time.Time {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02"} {
		if t, err := time.Parse(layout, value); err == nil {
			return t.UTC()
		}
	}
	return fallback
}

func formatBillingTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// GET /api/admin/billing?days=30. Counts only, no learner identity and no
// uploaded content; the admin boundary is the same one every staff route uses.
func (s *Server) handleAdminBilling(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	store, ok := s.repo.(storage.BillingSummaryStore)
	if !ok {
		writeError(w, "billing summary unavailable", http.StatusServiceUnavailable)
		return
	}
	days := 30
	if raw := r.URL.Query().Get("days"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 365 {
			days = n
		}
	}
	summary, err := store.BillingSummary(time.Now().UTC().AddDate(0, 0, -days))
	if err != nil {
		writeError(w, "could not read billing summary", http.StatusInternalServerError)
		return
	}
	writeJSON(w, summary)
}
