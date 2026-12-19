package paddle

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/billing"
)

func testClient() *Client {
	return New(Config{
		APIKey:        "pdl_sdbx_test",
		WebhookSecret: "secret",
		Environment:   "sandbox",
		MonthlyPrice:  "pri_monthly",
		AnnualPrice:   "pri_annual",
	})
}

func TestConfiguredSupportsSandboxAndProductionWithKeyGuard(t *testing.T) {
	c := testClient()
	if !c.Configured() || !c.WebhookReady() || c.Environment() != "sandbox" || c.baseURL != SandboxBaseURL {
		t.Fatalf("complete sandbox config failed: env=%q base=%q", c.Environment(), c.baseURL)
	}
	if c.PriceID("monthly") != "pri_monthly" || c.PriceID("annual") != "pri_annual" {
		t.Fatalf("price mapping: %q %q", c.PriceID("monthly"), c.PriceID("annual"))
	}
	if c.PriceID("lifetime") != "" {
		t.Fatal("unknown plan returned a price")
	}

	prod := New(Config{
		APIKey: "pdl_live_apikey_test", WebhookSecret: "y", Environment: "production",
		MonthlyPrice: "pri_m", AnnualPrice: "pri_a",
	})
	if !prod.Configured() || !prod.WebhookReady() || prod.Environment() != "production" || prod.baseURL != ProductionBaseURL {
		t.Fatalf("complete production config failed: env=%q base=%q", prod.Environment(), prod.baseURL)
	}

	liveAlias := New(Config{
		APIKey: "pdl_live_apikey_test", WebhookSecret: "y", Environment: "live",
		MonthlyPrice: "pri_m", AnnualPrice: "pri_a",
	})
	if !liveAlias.Configured() || liveAlias.Environment() != "production" || liveAlias.baseURL != ProductionBaseURL {
		t.Fatalf("live alias did not normalize to production: env=%q base=%q", liveAlias.Environment(), liveAlias.baseURL)
	}

	unknown := New(Config{
		APIKey: "pdl_live_apikey_test", WebhookSecret: "y", Environment: "staging",
		MonthlyPrice: "pri_m", AnnualPrice: "pri_a",
	})
	if unknown.Configured() || unknown.WebhookReady() {
		t.Fatal("unknown environment was treated as configured")
	}

	wrongKeyInProd := New(Config{
		APIKey: "pdl_sdbx_apikey_test", WebhookSecret: "y", Environment: "production",
		MonthlyPrice: "pri_m", AnnualPrice: "pri_a",
	})
	if wrongKeyInProd.Configured() || wrongKeyInProd.apiReady() {
		t.Fatal("sandbox key was accepted in production environment")
	}

	wrongKeyInSandbox := New(Config{
		APIKey: "pdl_live_apikey_test", WebhookSecret: "y", Environment: "sandbox",
		MonthlyPrice: "pri_m", AnnualPrice: "pri_a",
	})
	if wrongKeyInSandbox.Configured() || wrongKeyInSandbox.apiReady() {
		t.Fatal("live key was accepted in sandbox environment")
	}
}

func TestCreateCheckoutUsesServerPriceNotClientPrice(t *testing.T) {
	var got map[string]any
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/transactions" {
			t.Errorf("path = %s", r.URL.Path)
		}
		_ = json.NewDecoder(r.Body).Decode(&got)
		_, _ = w.Write([]byte(`{"data":{"id":"txn_01","checkout":{"url":"https://sandbox-checkout.paddle.com/txn_01"}}}`))
	}))
	defer ts.Close()
	c := New(Config{
		APIKey: "pdl_sdbx_test", WebhookSecret: "secret", Environment: "sandbox",
		MonthlyPrice: "pri_monthly", AnnualPrice: "pri_annual", BaseURL: ts.URL,
	})
	session, err := c.CreateCheckout(t.Context(), "stu_1", "monthly")
	if err != nil {
		t.Fatal(err)
	}
	if session.TransactionID != "txn_01" || !strings.HasPrefix(session.URL, "https://") {
		t.Fatalf("session = %+v", session)
	}
	items, _ := got["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["price_id"] != "pri_monthly" {
		t.Fatalf("items = %+v", got["items"])
	}
	custom, _ := got["custom_data"].(map[string]any)
	if custom["student_id"] != "stu_1" {
		t.Fatalf("custom_data = %+v", got["custom_data"])
	}
}

// The annual plan is its own price id and carries no trial field. A trial added
// to the price in the dashboard must not be reproducible from this client.
func TestCreateCheckoutAnnualUsesItsOwnPriceAndNoTrial(t *testing.T) {
	var got map[string]any
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
		_, _ = w.Write([]byte(`{"data":{"id":"txn_02","checkout":{"url":"https://sandbox-checkout.paddle.com/txn_02"}}}`))
	}))
	defer ts.Close()
	c := New(Config{
		APIKey: "pdl_sdbx_test", WebhookSecret: "secret", Environment: "sandbox",
		MonthlyPrice: "pri_monthly", AnnualPrice: "pri_annual", BaseURL: ts.URL,
	})
	if _, err := c.CreateCheckout(t.Context(), "stu_1", "annual"); err != nil {
		t.Fatal(err)
	}
	items, _ := got["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["price_id"] != "pri_annual" {
		t.Fatalf("items = %+v", items)
	}
	if _, present := got["trial_period"]; present {
		t.Fatalf("checkout body carried a trial period: %+v", got)
	}
	for _, item := range items {
		entry := item.(map[string]any)
		for key := range entry {
			if key != "price_id" && key != "quantity" {
				t.Errorf("unexpected checkout item field %q", key)
			}
		}
	}
	if _, present := got["amount"]; present {
		t.Fatalf("checkout body carried a client amount: %+v", got)
	}
}

// One id for both plans would charge the wrong amount. It is a configuration
// error, so checkout refuses rather than selling the annual price for a month.
func TestCreateCheckoutRefusesTheSamePriceForBothPlans(t *testing.T) {
	c := New(Config{
		APIKey: "pdl_sdbx_test", WebhookSecret: "secret", Environment: "sandbox",
		MonthlyPrice: "pri_same", AnnualPrice: "pri_same",
	})
	if _, err := c.CreateCheckout(t.Context(), "stu_1", "monthly"); err == nil {
		t.Fatal("checkout accepted one price id for both plans")
	}
}

// Cancelling must not depend on checkout being open. A learner told to cancel
// before deleting the account needs the call to work when prices, checkout
// flag or webhook secret are absent, so the client requires only an API key.
func TestCancelSubscriptionNeedsOnlyAnAPIKey(t *testing.T) {
	var (
		path, auth, body, version string
	)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.EscapedPath()
		auth = r.Header.Get("Authorization")
		version = r.Header.Get("Paddle-Version")
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		_, _ = w.Write([]byte(`{"data":{"id":"sub_1","status":"active"}}`))
	}))
	defer ts.Close()
	c := New(Config{APIKey: "pdl_sdbx_test", Environment: "sandbox", BaseURL: ts.URL})
	if c.Configured() {
		t.Fatal("test client unexpectedly reports a full checkout configuration")
	}
	if err := c.CancelSubscription(t.Context(), "sub_1"); err != nil {
		t.Fatal(err)
	}
	if path != "/subscriptions/sub_1/cancel" {
		t.Errorf("path = %q", path)
	}
	if auth != "Bearer pdl_sdbx_test" || version != "1" {
		t.Errorf("auth = %q version = %q", auth, version)
	}
	if !strings.Contains(body, `"effective_from":"next_billing_period"`) {
		t.Errorf("body = %q", body)
	}
}

func TestCancelSubscriptionRejectsProviderFailure(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"error":{"code":"subscription_update_conflict"}}`))
	}))
	defer ts.Close()
	c := New(Config{APIKey: "pdl_sdbx_test", Environment: "sandbox", BaseURL: ts.URL})
	if err := c.CancelSubscription(t.Context(), "sub_1"); err == nil {
		t.Fatal("provider rejection was reported as success")
	}
	if err := c.CancelSubscription(t.Context(), "  "); err == nil {
		t.Fatal("empty subscription id was accepted")
	}
}

func TestVerifyWebhookRejectsBadSignatureAndStaleTimestamp(t *testing.T) {
	c := testClient()
	body := []byte(`{"event_id":"evt_1","event_type":"subscription.created","data":{}}`)
	now := time.Unix(1700000000, 0).UTC()
	header := signForTest("secret", body, now)
	if err := c.VerifyWebhook(body, header, now); err != nil {
		t.Fatalf("valid signature: %v", err)
	}
	if err := c.VerifyWebhook(body, signForTest("wrong", body, now), now); err == nil {
		t.Fatal("wrong secret accepted")
	}
	if err := c.VerifyWebhook(body, header, now.Add(2*time.Minute)); err == nil {
		t.Fatal("stale timestamp accepted")
	}
	if err := c.VerifyWebhook(body, "ts=1;h1=zz", now); err == nil {
		t.Fatal("malformed header accepted")
	}
}

func TestParseEventMapsSubscriptionTrialAndCancellation(t *testing.T) {
	periodEnd := time.Now().UTC().Add(30 * 24 * time.Hour).Format(time.RFC3339)
	raw := []byte(`{
		"event_id":"evt_1","event_type":"subscription.created","occurred_at":"2026-11-28T10:00:00Z",
		"data":{"id":"sub_1","status":"trialing","customer_id":"ctm_1",
			"custom_data":{"student_id":"stu_1"},
			"current_billing_period":{"starts_at":"2026-11-28T10:00:00Z","ends_at":"` + periodEnd + `"},
			"items":[{"price":{"id":"pri_monthly","product_id":"pro_1"},"trial_dates":{"starts_at":"2026-11-28T10:00:00Z","ends_at":"2026-12-05T10:00:00Z"}}]}
	}`)
	event, err := ParseEvent(raw)
	if err != nil {
		t.Fatal(err)
	}
	if event.Provider != "paddle" || event.StudentID != "stu_1" || event.Type != billing.EventTrialStarted {
		t.Fatalf("event = %+v", event)
	}
	if event.TrialEndsAt.IsZero() || event.CurrentPeriodEnd.IsZero() {
		t.Fatalf("trial or period missing: %+v", event)
	}

	cancel := []byte(`{
		"event_id":"evt_2","event_type":"subscription.canceled","occurred_at":"2026-12-01T10:00:00Z",
		"data":{"id":"sub_1","status":"canceled","customer_id":"ctm_1",
			"scheduled_change":{"action":"cancel","effective_at":"2026-12-28T10:00:00Z"}}
	}`)
	event, err = ParseEvent(cancel)
	if err != nil {
		t.Fatal(err)
	}
	if event.Type != billing.EventSubscriptionCancel || event.CancelAt.IsZero() {
		t.Fatalf("cancel event = %+v", event)
	}
}

func TestParseEventMapsTransactionAndAdjustment(t *testing.T) {
	tx := []byte(`{"event_id":"evt_tx","event_type":"transaction.completed","data":{"id":"txn_1","subscription_id":"sub_1","customer_id":"ctm_1","custom_data":{"student_id":"stu_1"},"items":[{"price":{"id":"pri_monthly"}}]}}`)
	event, err := ParseEvent(tx)
	if err != nil || event.Type != billing.EventInvoicePaid || event.SubscriptionID != "sub_1" {
		t.Fatalf("transaction event = %+v %v", event, err)
	}
	adj := []byte(`{"event_id":"evt_adj","event_type":"adjustment.created","data":{"action":"refund","status":"approved","customer_id":"ctm_1","subscription_id":"sub_1","custom_data":{"student_id":"stu_1"}}}`)
	event, err = ParseEvent(adj)
	if err != nil || event.Type != billing.EventRefundIssued || event.SubscriptionID != "sub_1" {
		t.Fatalf("adjustment event = %+v %v", event, err)
	}
	// A pending or rejected adjustment is not money that moved.
	pending := []byte(`{"event_id":"evt_pending","event_type":"adjustment.created","data":{"action":"refund","status":"pending","customer_id":"ctm_1","subscription_id":"sub_1"}}`)
	event, err = ParseEvent(pending)
	if err != nil || event.Type == billing.EventRefundIssued {
		t.Fatalf("pending adjustment must not revoke access: %+v %v", event, err)
	}
	// A reversed chargeback is the merchant winning, not a new chargeback.
	reversed := []byte(`{"event_id":"evt_rev","event_type":"adjustment.created","data":{"action":"chargeback_reverse","status":"approved","customer_id":"ctm_1","subscription_id":"sub_1"}}`)
	event, err = ParseEvent(reversed)
	if err != nil || event.Type != billing.EventChargebackReversed {
		t.Fatalf("chargeback_reverse = %+v %v", event, err)
	}
}

// A created subscription must carry the status the provider sent. Forcing every
// non-trial state to active granted access to paused and canceled subscriptions.
func TestParseTransactionRecordExtractsPaymentAndRefund(t *testing.T) {
	tx := []byte(`{"event_id":"evt_tx","event_type":"transaction.completed","occurred_at":"2026-12-18T10:00:00Z","data":{"id":"txn_1","status":"completed","customer_id":"ctm_1","subscription_id":"sub_1","currency_code":"USD","custom_data":{"student_id":"stu_1"},"billed_at":"2026-12-18T09:59:00Z","details":{"totals":{"subtotal":"1000","tax":"150","total":"1150","grand_total":"1150","fee":"108","earnings":"892"}}}}`)
	rec, ok, err := ParseTransactionRecord(tx)
	if err != nil || !ok {
		t.Fatalf("payment parse: ok=%v err=%v", ok, err)
	}
	if rec.Kind != "payment" || rec.GrossMinor != 1150 || rec.FeeMinor != 108 || rec.NetMinor != 892 ||
		rec.Currency != "USD" || rec.StudentID != "stu_1" || rec.ProviderTransactionID != "txn_1" {
		t.Fatalf("payment record = %+v", rec)
	}
	zero := []byte(`{"event_id":"evt_zero","event_type":"transaction.completed","occurred_at":"2026-12-18T10:00:00Z","data":{"id":"txn_zero","status":"completed","currency_code":"USD","details":{"totals":{"subtotal":"930","discount":"930","total":"0","grand_total":"0","fee":"0","earnings":"0"}}}}`)
	rec, ok, err = ParseTransactionRecord(zero)
	if err != nil || !ok || rec.GrossMinor != 0 || rec.FeeMinor != 0 || rec.NetMinor != 0 {
		t.Fatalf("zero-value payment record = %+v ok=%v err=%v", rec, ok, err)
	}
	adj := []byte(`{"event_id":"evt_adj","event_type":"adjustment.created","data":{"id":"adj_1","action":"refund","status":"approved","transaction_id":"txn_1","currency_code":"USD","custom_data":{"student_id":"stu_1"},"totals":{"total":"250"}}}`)
	rec, ok, err = ParseTransactionRecord(adj)
	if err != nil || !ok || rec.Kind != "refund" || rec.GrossMinor != 250 || rec.ProviderTransactionID != "txn_1" {
		t.Fatalf("refund record = %+v ok=%v err=%v", rec, ok, err)
	}
	pending := []byte(`{"event_id":"evt_pending","event_type":"adjustment.created","data":{"action":"refund","status":"pending"}}`)
	if _, ok, err := ParseTransactionRecord(pending); err != nil || ok {
		t.Fatalf("pending adjustment should not record: ok=%v err=%v", ok, err)
	}
	sub := []byte(`{"event_id":"evt_sub","event_type":"subscription.activated","data":{"id":"sub_1"}}`)
	if _, ok, err := ParseTransactionRecord(sub); err != nil || ok {
		t.Fatalf("subscription event should not be a payment: ok=%v err=%v", ok, err)
	}
}

func TestCompletedTransactionsPaginatesAndMapsMinorUnits(t *testing.T) {
	var (
		pages int
		ts    *httptest.Server
	)
	ts = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pages++
		if r.Method != http.MethodGet || r.URL.Path != "/transactions" || r.URL.Query().Get("status") != "completed" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.String())
		}
		if r.Header.Get("Authorization") != "Bearer pdl_sdbx_test" {
			t.Errorf("missing auth header")
		}
		if pages == 1 {
			next := ts.URL + "/transactions?status=completed&per_page=100&after=cursor_2"
			_, _ = w.Write([]byte(`{"data":[{"id":"txn_1","status":"completed","customer_id":"ctm_1","subscription_id":"sub_1","currency_code":"USD","custom_data":{"student_id":"stu_1"},"billed_at":"2026-12-15T22:43:21Z","details":{"totals":{"total":"1150","grand_total":"1150","fee":"108","earnings":"892"}}}],"meta":{"pagination":{"next":"` + next + `","has_more":true}}}`))
			return
		}
		// Paddle repeats a next link even when has_more is false; it must not
		// be followed or the client hits the provider's rate limit.
		repeated := ts.URL + "/transactions?status=completed&per_page=100&after=last"
		_, _ = w.Write([]byte(`{"data":[{"id":"txn_2","status":"completed","currency_code":"USD","details":{"totals":{"total":"0","grand_total":"0","fee":"0","earnings":"0"}}}],"meta":{"pagination":{"next":"` + repeated + `","has_more":false}}}`))
	}))
	defer ts.Close()
	c := New(Config{APIKey: "pdl_sdbx_test", Environment: "sandbox", BaseURL: ts.URL})
	records, err := c.CompletedTransactions(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if pages != 2 || len(records) != 2 {
		t.Fatalf("pages=%d records=%+v", pages, records)
	}
	if records[0].ProviderTransactionID != "txn_1" || records[0].GrossMinor != 1150 ||
		records[0].FeeMinor != 108 || records[0].NetMinor != 892 || records[0].Status != "completed" {
		t.Fatalf("first record = %+v", records[0])
	}
	if records[1].ProviderTransactionID != "txn_2" || records[1].GrossMinor != 0 || records[1].NetMinor != 0 {
		t.Fatalf("second record = %+v", records[1])
	}
}

func TestParseTransactionEntityFromAPIRecord(t *testing.T) {
	raw := []byte(`{"id":"txn_api_1","status":"completed","customer_id":"ctm_1","subscription_id":"sub_1","currency_code":"USD","custom_data":{"student_id":"stu_1"},"billed_at":"2026-12-16T17:10:52Z","details":{"totals":{"total":"1000","grand_total":"1000","fee":"100","earnings":"747"}}}`)
	rec, ok, err := ParseTransactionEntity(raw)
	if err != nil || !ok {
		t.Fatalf("parse entity: ok=%v err=%v", ok, err)
	}
	if rec.ProviderTransactionID != "txn_api_1" || rec.GrossMinor != 1000 ||
		rec.FeeMinor != 100 || rec.NetMinor != 747 || rec.StudentID != "stu_1" ||
		rec.SubscriptionID != "sub_1" {
		t.Fatalf("entity record = %+v", rec)
	}
}

func TestCompletedTransactionsRejectsForeignPaginationURL(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":[],"meta":{"pagination":{"next":"https://evil.example/transactions?after=x","has_more":true}}}`))
	}))
	defer ts.Close()
	c := New(Config{APIKey: "pdl_sdbx_test", Environment: "sandbox", BaseURL: ts.URL})
	if _, err := c.CompletedTransactions(t.Context()); err == nil {
		t.Fatal("foreign pagination URL was followed")
	}
}

func TestParseEventMapsCreatedStatus(t *testing.T) {
	cases := map[string]billing.EventType{
		"active":   billing.EventSubscriptionActive,
		"trialing": billing.EventTrialStarted,
		"paused":   billing.EventSubscriptionExpired,
		"canceled": billing.EventSubscriptionCancel,
		"past_due": billing.EventPaymentFailed,
	}
	for status, want := range cases {
		raw := `{"event_id":"evt_` + status + `","event_type":"subscription.created","data":{"id":"sub_1","status":"` + status + `","customer_id":"ctm_1"}}`
		event, err := ParseEvent([]byte(raw))
		if err != nil {
			t.Fatalf("%s: %v", status, err)
		}
		if event.Type != want {
			t.Errorf("status %s mapped to %s, want %s", status, event.Type, want)
		}
	}
}

// An active subscription with a queued cancellation is not a renewal: reading it
// as one wiped the pending cancel date the settings page needs to show.
func TestParseEventMapsScheduledCancellation(t *testing.T) {
	raw := []byte(`{"event_id":"evt_sched","event_type":"subscription.updated","data":{"id":"sub_1","status":"active","customer_id":"ctm_1","current_billing_period":{"ends_at":"2026-12-28T10:00:00Z"},"scheduled_change":{"action":"cancel","effective_at":"2026-12-28T10:00:00Z"}}}`)
	event, err := ParseEvent(raw)
	if err != nil {
		t.Fatal(err)
	}
	if event.Type != billing.EventSubscriptionCancelScheduled {
		t.Fatalf("event type %s, want %s", event.Type, billing.EventSubscriptionCancelScheduled)
	}
	if event.CancelAt.IsZero() {
		t.Fatal("scheduled cancellation lost its effective date")
	}
}

func TestParseEventImmediateCancellationEndsAccess(t *testing.T) {
	canceledAt := "2026-12-15T18:07:53Z"
	raw := []byte(`{"event_id":"evt_cancel_now","event_type":"subscription.canceled","occurred_at":"` + canceledAt + `","data":{"id":"sub_1","status":"canceled","customer_id":"ctm_1","canceled_at":"` + canceledAt + `","current_billing_period":null}}`)
	event, err := ParseEvent(raw)
	if err != nil {
		t.Fatal(err)
	}
	if event.Type != billing.EventSubscriptionCancel {
		t.Fatalf("event type %s, want %s", event.Type, billing.EventSubscriptionCancel)
	}
	want, _ := time.Parse(time.RFC3339, canceledAt)
	if !event.CurrentPeriodEnd.Equal(want) {
		t.Fatalf("CurrentPeriodEnd = %s, want %s", event.CurrentPeriodEnd, want)
	}
}

// NextBilledAt is the next charge, not the end of a trial.
func TestParseEventDoesNotTreatNextBillingAsATrial(t *testing.T) {
	raw := []byte(`{"event_id":"evt_no_trial","event_type":"subscription.updated","data":{"id":"sub_1","status":"active","customer_id":"ctm_1","next_billed_at":"2027-01-28T10:00:00Z","current_billing_period":{"ends_at":"2026-12-28T10:00:00Z"},"items":[{"price":{"id":"pri_monthly"}}]}}`)
	event, err := ParseEvent(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !event.TrialEndsAt.IsZero() {
		t.Fatalf("trial end invented from the next charge: %s", event.TrialEndsAt)
	}
}

// A portal session is minted for one customer and the caller gets only the
// overview link. The per-subscription deep links are dropped on purpose.
func TestCreatePortalSessionSendsTheCustomerAndSubscription(t *testing.T) {
	var gotPath, gotBody string
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		raw := make([]byte, r.ContentLength)
		_, _ = r.Body.Read(raw)
		gotBody = string(raw)
		if r.Header.Get("Authorization") != "Bearer key" {
			t.Errorf("authorization = %q", r.Header.Get("Authorization"))
		}
		_, _ = w.Write([]byte(`{"data":{"urls":{"general":{"overview":"https://sandbox-customer-portal.paddle.com/session/abc"},"subscriptions":[{"id":"sub_1","cancel_subscription":"https://x"}]}}}`))
	}))
	defer fake.Close()

	c := New(Config{APIKey: "key", Environment: "sandbox", BaseURL: fake.URL})
	link, err := c.CreatePortalSession(context.Background(), "ctm_1", []string{"sub_1"})
	if err != nil {
		t.Fatal(err)
	}
	if link != "https://sandbox-customer-portal.paddle.com/session/abc" {
		t.Errorf("link = %q", link)
	}
	if gotPath != "/customers/ctm_1/portal-sessions" {
		t.Errorf("path = %q", gotPath)
	}
	if !strings.Contains(gotBody, `"sub_1"`) {
		t.Errorf("body = %q", gotBody)
	}
}

func TestCreatePortalSessionRejectsAnUnsafeReply(t *testing.T) {
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"urls":{"general":{"overview":"http://insecure.example"}}}}`))
	}))
	defer fake.Close()

	c := New(Config{APIKey: "key", Environment: "sandbox", BaseURL: fake.URL})
	if _, err := c.CreatePortalSession(context.Background(), "ctm_1", nil); err == nil {
		t.Fatal("http overview url accepted")
	}
	if _, err := c.CreatePortalSession(context.Background(), "", nil); err == nil {
		t.Fatal("empty customer id accepted")
	}
}
