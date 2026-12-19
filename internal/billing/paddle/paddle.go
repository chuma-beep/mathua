// Package paddle is the Paddle Billing adapter. It owns only the provider
// details: creating a hosted checkout, verifying a webhook signature and
// translating a Paddle event into the provider-neutral billing.Event. The
// subscription state machine and all entitlement decisions stay in
// internal/billing.
package paddle

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/billing"
)

const (
	// SandboxBaseURL is the Paddle Sandbox API host.
	SandboxBaseURL = "https://sandbox-api.paddle.com"
	// ProductionBaseURL is the Paddle live production API host.
	ProductionBaseURL = "https://api.paddle.com"
	// SignatureTolerance bounds replay. Paddle signs the delivery time, and a
	// busy queue or a clock behind by a few seconds must not reject a real
	// event; five seconds was tighter than the delivery path.
	SignatureTolerance = 60 * time.Second
	// CheckoutTimeout bounds one provider request. Checkout creation is a user
	// action, not a background job, and a slow provider must not hold a request
	// open indefinitely.
	CheckoutTimeout = 10 * time.Second
)

// Config is the environment-supplied adapter configuration. No secret has a
// default and no price id is invented.
type Config struct {
	APIKey        string
	WebhookSecret string
	Environment   string
	MonthlyPrice  string
	AnnualPrice   string
	BaseURL       string
	HTTPClient    *http.Client
}

// Client is a configured Paddle adapter. A nil or incomplete Client is closed:
// checkout and webhook verification both fail rather than guessing.
type Client struct {
	apiKey        string
	webhookSecret string
	environment   string
	monthlyPrice  string
	annualPrice   string
	baseURL       string
	http          *http.Client
}

// New returns a client. Environment must be "sandbox" or "production" ("live"
// is accepted as an alias for "production"); any other non-empty value is
// treated as closed. An empty BaseURL selects the matching Paddle API host,
// which tests override with an httptest server.
func New(cfg Config) *Client {
	env := strings.ToLower(strings.TrimSpace(cfg.Environment))
	switch env {
	case "":
		env = "sandbox"
	case "live":
		env = "production"
	}
	base := strings.TrimSpace(cfg.BaseURL)
	if base == "" {
		if env == "production" {
			base = ProductionBaseURL
		} else {
			base = SandboxBaseURL
		}
	}
	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: CheckoutTimeout}
	}
	return &Client{
		apiKey:        strings.TrimSpace(cfg.APIKey),
		webhookSecret: strings.TrimSpace(cfg.WebhookSecret),
		environment:   env,
		monthlyPrice:  strings.TrimSpace(cfg.MonthlyPrice),
		annualPrice:   strings.TrimSpace(cfg.AnnualPrice),
		baseURL:       strings.TrimRight(base, "/"),
		http:          httpClient,
	}
}

// Environment returns the normalized environment name ("sandbox" or "production").
func (c *Client) Environment() string {
	if c == nil {
		return ""
	}
	return c.environment
}

func (c *Client) validEnvironment() bool {
	return c != nil && (c.environment == "sandbox" || c.environment == "production")
}

// keyMatchesEnvironment prevents accidental cross-environment calls such as a
// sandbox API key pointed at production or a live API key pointed at sandbox.
func (c *Client) keyMatchesEnvironment() bool {
	if !c.validEnvironment() || c.apiKey == "" {
		return false
	}
	if c.environment == "sandbox" && strings.HasPrefix(c.apiKey, "pdl_live_") {
		return false
	}
	if c.environment == "production" && strings.HasPrefix(c.apiKey, "pdl_sdbx_") {
		return false
	}
	return true
}

// Configured reports whether the adapter can create a Paddle checkout. It does
// not mean checkout is enabled for learners; that is a separate owner gate.
func (c *Client) Configured() bool {
	return c.keyMatchesEnvironment() && c.webhookSecret != "" &&
		strings.HasPrefix(c.monthlyPrice, "pri_") && strings.HasPrefix(c.annualPrice, "pri_")
}

// WebhookReady reports whether this client may verify a Paddle webhook. It is
// separate from Configured so webhooks can be verified even when checkout is
// closed.
func (c *Client) WebhookReady() bool {
	return c.validEnvironment() && c.webhookSecret != ""
}

// PriceID maps the plan name the browser chose to the configured Paddle price.
// An unknown plan is refused; the browser cannot send a price.
func (c *Client) PriceID(plan string) string {
	switch strings.ToLower(strings.TrimSpace(plan)) {
	case "monthly", "month", "monthly_usd":
		return c.monthlyPrice
	case "annual", "year", "annual_usd":
		return c.annualPrice
	default:
		return ""
	}
}

// Checkout is the minimal result a browser needs. The URL is Paddle-hosted; no
// card data reaches Mathua.
type Checkout struct {
	TransactionID string
	URL           string
}

type checkoutRequest struct {
	Items      []checkoutItem    `json:"items"`
	CustomData map[string]string `json:"custom_data,omitempty"`
}

type checkoutItem struct {
	PriceID  string `json:"price_id"`
	Quantity int    `json:"quantity"`
}

type checkoutResponse struct {
	Data struct {
		ID       string `json:"id"`
		Checkout struct {
			URL string `json:"url"`
		} `json:"checkout"`
	} `json:"data"`
}

type portalSessionRequest struct {
	SubscriptionIDs []string `json:"subscription_ids,omitempty"`
}

type portalSessionResponse struct {
	Data struct {
		URLs struct {
			General struct {
				Overview string `json:"overview"`
			} `json:"general"`
		} `json:"urls"`
	} `json:"data"`
}

// CreateCheckout creates a Paddle transaction and returns its hosted checkout
// URL. The student id is carried in custom_data so the webhook can bind the
// subscription to the Mathua account. A client-supplied price, amount or
// entitlement is never accepted.
func (c *Client) CreateCheckout(ctx context.Context, studentID, plan string) (Checkout, error) {
	if !c.Configured() {
		return Checkout{}, errors.New("paddle: checkout is not configured")
	}
	studentID = strings.TrimSpace(studentID)
	if studentID == "" {
		return Checkout{}, errors.New("paddle: student id is required")
	}
	priceID := c.PriceID(plan)
	if priceID == "" {
		return Checkout{}, errors.New("paddle: unknown plan")
	}
	// One id for two plans would sell the annual price for a monthly click, or
	// the reverse. It is a configuration mistake, so refuse rather than guess.
	if c.monthlyPrice == c.annualPrice {
		return Checkout{}, errors.New("paddle: monthly and annual prices are the same id")
	}
	body, err := json.Marshal(checkoutRequest{
		Items:      []checkoutItem{{PriceID: priceID, Quantity: 1}},
		CustomData: map[string]string{"student_id": studentID},
	})
	if err != nil {
		return Checkout{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/transactions", bytes.NewReader(body))
	if err != nil {
		return Checkout{}, err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Paddle-Version", "1")
	res, err := c.http.Do(req)
	if err != nil {
		return Checkout{}, fmt.Errorf("paddle: create transaction: %w", err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Checkout{}, fmt.Errorf("paddle: create transaction: status %d", res.StatusCode)
	}
	var out checkoutResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return Checkout{}, fmt.Errorf("paddle: decode transaction: %w", err)
	}
	if out.Data.ID == "" || out.Data.Checkout.URL == "" {
		return Checkout{}, errors.New("paddle: transaction has no checkout url")
	}
	if !strings.HasPrefix(out.Data.Checkout.URL, "https://") {
		return Checkout{}, errors.New("paddle: checkout url is not https")
	}
	return Checkout{TransactionID: out.Data.ID, URL: out.Data.Checkout.URL}, nil
}

// apiReady reports whether this client may make a provider API call that is not
// checkout. A learner must be able to cancel when checkout is closed, so the
// price ids and webhook secret that Configured requires are not required here.
func (c *Client) apiReady() bool {
	return c.keyMatchesEnvironment()
}

// CancelSubscription schedules the subscription to end at the close of the paid
// period. It never cancels immediately: the learner has paid through the period
// and access must not end early.
//
// The returned state is not trusted as the record. Paddle confirms the change in
// a subscription.updated webhook carrying the scheduled change, and that event
// is what sets CancelAt.
func (c *Client) CancelSubscription(ctx context.Context, subscriptionID string) error {
	if !c.apiReady() {
		return errors.New("paddle: billing is not configured")
	}
	subscriptionID = strings.TrimSpace(subscriptionID)
	if subscriptionID == "" {
		return errors.New("paddle: subscription id is required")
	}
	body := []byte(`{"effective_from":"next_billing_period"}`)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/subscriptions/"+url.PathEscape(subscriptionID)+"/cancel", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Paddle-Version", "1")
	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("paddle: cancel subscription: %w", err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("paddle: cancel subscription: status %d", res.StatusCode)
	}
	if len(raw) == 0 {
		return errors.New("paddle: cancel subscription: empty response")
	}
	return nil
}

// CreatePortalSession mints a customer portal session and returns its overview
// URL. Paddle hosts card updates, invoices and receipts there, so Mathua stores
// no payment details and needs no support step for them.
//
// Only the overview URL is returned. The session also carries per-subscription
// deep links, but callers have no use for them and each one is another URL to
// leak into a referrer header.
func (c *Client) CreatePortalSession(ctx context.Context, customerID string, subscriptionIDs []string) (string, error) {
	if !c.apiReady() {
		return "", errors.New("paddle: billing is not configured")
	}
	customerID = strings.TrimSpace(customerID)
	if customerID == "" {
		return "", errors.New("paddle: customer id is required")
	}
	for _, id := range subscriptionIDs {
		if strings.TrimSpace(id) == "" {
			return "", errors.New("paddle: subscription id is required")
		}
	}
	payload, err := json.Marshal(portalSessionRequest{SubscriptionIDs: subscriptionIDs})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/customers/"+url.PathEscape(customerID)+"/portal-sessions", bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Paddle-Version", "1")
	res, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("paddle: create portal session: %w", err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", fmt.Errorf("paddle: create portal session: status %d", res.StatusCode)
	}
	var out portalSessionResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", fmt.Errorf("paddle: decode portal session: %w", err)
	}
	link := strings.TrimSpace(out.Data.URLs.General.Overview)
	if !strings.HasPrefix(link, "https://") {
		return "", errors.New("paddle: portal session has no https overview url")
	}
	return link, nil
}

// CompletedTransactions lists completed provider transactions for read-only
// reconciliation. It follows Paddle's cursor links only when they stay on the
// configured API host, so an unexpected link cannot send the API key elsewhere.
func (c *Client) CompletedTransactions(ctx context.Context) ([]TransactionRecord, error) {
	if !c.apiReady() {
		return nil, errors.New("paddle: billing is not configured")
	}
	next := c.baseURL + "/transactions?status=completed&per_page=100"
	var out []TransactionRecord
	for page := 0; next != "" && page < 1000; page++ {
		parsed, err := url.Parse(next)
		base, baseErr := url.Parse(c.baseURL)
		if err != nil || baseErr != nil || parsed.Scheme != base.Scheme ||
			parsed.Host != base.Host || parsed.Path != base.Path+"/transactions" {
			return nil, errors.New("paddle: unexpected transaction pagination url")
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, next, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
		req.Header.Set("Paddle-Version", "1")
		res, err := c.http.Do(req)
		if err != nil {
			return nil, fmt.Errorf("paddle: list transactions: %w", err)
		}
		raw, readErr := io.ReadAll(io.LimitReader(res.Body, 4<<20))
		res.Body.Close()
		if readErr != nil {
			return nil, fmt.Errorf("paddle: read transactions: %w", readErr)
		}
		if res.StatusCode < 200 || res.StatusCode >= 300 {
			return nil, fmt.Errorf("paddle: list transactions: status %d", res.StatusCode)
		}
		var body struct {
			Data []json.RawMessage `json:"data"`
			Meta struct {
				Pagination struct {
					Next    string `json:"next"`
					HasMore bool   `json:"has_more"`
				} `json:"pagination"`
			} `json:"meta"`
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			return nil, fmt.Errorf("paddle: decode transactions: %w", err)
		}
		for _, rawTx := range body.Data {
			rec, ok, err := ParseTransactionEntity(rawTx)
			if err != nil {
				return nil, err
			}
			if ok {
				out = append(out, rec)
			}
		}
		// Paddle returns a next link even when has_more is false; following it
		// immediately repeats the last page and can hit the provider's rate limit.
		next = ""
		if body.Meta.Pagination.HasMore {
			next = strings.TrimSpace(body.Meta.Pagination.Next)
		}
	}
	return out, nil
}

// VerifyWebhook checks the Paddle-Signature header against the exact body. The
// header may carry several h1 values during secret rotation, so one match is
// enough. The timestamp is bounded to reject a replay.
func (c *Client) VerifyWebhook(raw []byte, header string, now time.Time) error {
	if c == nil || c.webhookSecret == "" {
		return errors.New("paddle: webhook secret is not configured")
	}
	ts, signatures, err := parseSignatureHeader(header)
	if err != nil {
		return err
	}
	if now.IsZero() {
		now = time.Now()
	}
	signedAt := time.Unix(ts, 0)
	if now.Sub(signedAt) > SignatureTolerance || signedAt.Sub(now) > SignatureTolerance {
		return errors.New("paddle: webhook timestamp is outside tolerance")
	}
	mac := hmac.New(sha256.New, []byte(c.webhookSecret))
	mac.Write([]byte(strconv.FormatInt(ts, 10)))
	mac.Write([]byte(":"))
	mac.Write(raw)
	want := mac.Sum(nil)
	for _, sig := range signatures {
		got, err := hex.DecodeString(strings.TrimSpace(sig))
		if err == nil && hmac.Equal(got, want) {
			return nil
		}
	}
	return errors.New("paddle: invalid webhook signature")
}

func parseSignatureHeader(header string) (int64, []string, error) {
	header = strings.TrimSpace(header)
	if header == "" {
		return 0, nil, errors.New("paddle: missing signature header")
	}
	var ts int64
	var signatures []string
	for _, part := range strings.Split(header, ";") {
		key, value, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			continue
		}
		switch strings.TrimSpace(key) {
		case "ts":
			n, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
			if err != nil || n <= 0 {
				return 0, nil, errors.New("paddle: invalid signature timestamp")
			}
			ts = n
		case "h1":
			// Paddle may put several candidate signatures in one header during
			// secret rotation, either as repeated h1 fields or comma-separated.
			for _, candidate := range strings.Split(value, ",") {
				if v := strings.TrimSpace(candidate); v != "" {
					signatures = append(signatures, v)
				}
			}
		}
	}
	if ts == 0 || len(signatures) == 0 {
		return 0, nil, errors.New("paddle: malformed signature header")
	}
	return ts, signatures, nil
}

type paddleEvent struct {
	EventID    string          `json:"event_id"`
	EventType  string          `json:"event_type"`
	OccurredAt string          `json:"occurred_at"`
	Data       json.RawMessage `json:"data"`
}

type paddleSubscription struct {
	ID                   string            `json:"id"`
	Status               string            `json:"status"`
	CustomerID           string            `json:"customer_id"`
	CurrencyCode         string            `json:"currency_code"`
	CreatedAt            string            `json:"created_at"`
	UpdatedAt            string            `json:"updated_at"`
	StartedAt            string            `json:"started_at"`
	NextBilledAt         string            `json:"next_billed_at"`
	CanceledAt           string            `json:"canceled_at"`
	CustomData           map[string]string `json:"custom_data"`
	CurrentBillingPeriod struct {
		StartsAt string `json:"starts_at"`
		EndsAt   string `json:"ends_at"`
	} `json:"current_billing_period"`
	ScheduledChange *struct {
		Action      string `json:"action"`
		EffectiveAt string `json:"effective_at"`
		ResumeAt    string `json:"resume_at"`
	} `json:"scheduled_change"`
	Items []struct {
		Price struct {
			ID        string `json:"id"`
			ProductID string `json:"product_id"`
		} `json:"price"`
		TrialDates *struct {
			StartsAt string `json:"starts_at"`
			EndsAt   string `json:"ends_at"`
		} `json:"trial_dates"`
	} `json:"items"`
}

type paddleTransaction struct {
	ID             string            `json:"id"`
	Status         string            `json:"status"`
	CustomerID     string            `json:"customer_id"`
	SubscriptionID string            `json:"subscription_id"`
	CurrencyCode   string            `json:"currency_code"`
	CustomData     map[string]string `json:"custom_data"`
	CreatedAt      string            `json:"created_at"`
	UpdatedAt      string            `json:"updated_at"`
	BilledAt       string            `json:"billed_at"`
	Details        struct {
		Totals struct {
			Subtotal   json.RawMessage `json:"subtotal"`
			Discount   json.RawMessage `json:"discount"`
			Tax        json.RawMessage `json:"tax"`
			Total      json.RawMessage `json:"total"`
			GrandTotal json.RawMessage `json:"grand_total"`
			Fee        json.RawMessage `json:"fee"`
			Earnings   json.RawMessage `json:"earnings"`
		} `json:"totals"`
	} `json:"details"`
	Items []struct {
		Price struct {
			ID string `json:"id"`
		} `json:"price"`
	} `json:"items"`
}

// TransactionRecord is a provider-reported payment, refund or adjustment for
// the admin revenue report. It is deliberately separate from billing.Event so
// the entitlement state machine never depends on money amounts.
type TransactionRecord struct {
	ProviderTransactionID string
	EventID               string
	StudentID             string
	CustomerID            string
	SubscriptionID        string
	Kind                  string
	Status                string
	Currency              string
	GrossMinor            int64
	FeeMinor              int64
	NetMinor              int64
	OccurredAt            time.Time
}

func parseMinor(raw json.RawMessage) int64 {
	value, ok := parseMinorOptional(raw)
	if !ok {
		return 0
	}
	return value
}

// parseMinorOptional parses Paddle's lowest-unit integer strings ("1150" for
// $11.50) and retains a decimal major-unit fallback ("11.50") for older
// payloads and tests. The returned bool distinguishes a missing value from a
// legitimate zero so fee/earnings defaults do not overwrite a zero.
func parseMinorOptional(raw json.RawMessage) (int64, bool) {
	text := strings.TrimSpace(string(raw))
	if text == "" || text == "null" {
		return 0, false
	}
	text = strings.Trim(text, "\"")
	if text == "" {
		return 0, false
	}
	negative := strings.HasPrefix(text, "-")
	text = strings.TrimPrefix(text, "-")
	if !strings.Contains(text, ".") {
		if text == "" {
			return 0, false
		}
		value, err := strconv.ParseInt(text, 10, 64)
		if err != nil {
			return 0, false
		}
		if negative {
			value = -value
		}
		return value, true
	}
	whole, frac, _ := strings.Cut(text, ".")
	switch len(frac) {
	case 0:
		frac = "00"
	case 1:
		frac += "0"
	default:
		frac = frac[:2]
	}
	if whole == "" {
		whole = "0"
	}
	wholePart, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return 0, false
	}
	var fracPart int64
	for i := 0; i < 2; i++ {
		r := frac[i]
		if r < '0' || r > '9' {
			return 0, false
		}
		fracPart = fracPart*10 + int64(r-'0')
	}
	value := wholePart*100 + fracPart
	if negative {
		value = -value
	}
	return value, true
}

func transactionRecordFromEntity(tx paddleTransaction, eventID, eventType string, occurred time.Time) (TransactionRecord, bool) {
	if strings.TrimSpace(tx.ID) == "" {
		return TransactionRecord{}, false
	}
	grossRaw := tx.Details.Totals.GrandTotal
	if _, present := parseMinorOptional(grossRaw); !present {
		grossRaw = tx.Details.Totals.Total
	}
	gross := parseMinor(grossRaw)
	var fee, net int64
	var feePresent, earningsPresent bool
	fee, feePresent = parseMinorOptional(tx.Details.Totals.Fee)
	net, earningsPresent = parseMinorOptional(tx.Details.Totals.Earnings)
	if !feePresent {
		fee = 0
	}
	if !earningsPresent {
		net = gross - fee
	}
	status := strings.ToLower(strings.TrimSpace(tx.Status))
	if strings.Contains(eventType, "payment_failed") || strings.Contains(status, "past_due") || strings.Contains(status, "failed") {
		status = "failed"
	}
	rec := TransactionRecord{
		ProviderTransactionID: tx.ID,
		EventID:               eventID,
		StudentID:             tx.CustomData["student_id"],
		CustomerID:            tx.CustomerID,
		SubscriptionID:        tx.SubscriptionID,
		Kind:                  "payment",
		Status:                status,
		Currency:              strings.ToUpper(strings.TrimSpace(tx.CurrencyCode)),
		GrossMinor:            gross,
		FeeMinor:              fee,
		NetMinor:              net,
		OccurredAt:            parseTime(tx.BilledAt, parseTime(tx.CreatedAt, occurred)),
	}
	if rec.Currency == "" {
		rec.Currency = "USD"
	}
	return rec, true
}

// ParseTransactionEntity extracts one Paddle transaction object as returned by
// the API list/detail endpoints (not wrapped in an event envelope).
func ParseTransactionEntity(raw []byte) (TransactionRecord, bool, error) {
	var tx paddleTransaction
	if err := json.Unmarshal(raw, &tx); err != nil {
		return TransactionRecord{}, false, fmt.Errorf("paddle: decode transaction: %w", err)
	}
	fallback := parseTime(tx.BilledAt, parseTime(tx.CreatedAt, time.Now().UTC()))
	rec, ok := transactionRecordFromEntity(tx, "", "", fallback)
	return rec, ok, nil
}

// ParseTransactionRecord extracts the money movement from a verified Paddle
// transaction or adjustment payload. It returns ok=false for subscription
// events and for adjustments that are not approved.
func ParseTransactionRecord(raw []byte) (TransactionRecord, bool, error) {
	var payload paddleEvent
	if err := json.Unmarshal(raw, &payload); err != nil {
		return TransactionRecord{}, false, fmt.Errorf("paddle: decode event: %w", err)
	}
	occurred := parseTime(payload.OccurredAt, time.Now().UTC())
	switch {
	case strings.HasPrefix(payload.EventType, "transaction."):
		var tx paddleTransaction
		if err := json.Unmarshal(payload.Data, &tx); err != nil {
			return TransactionRecord{}, false, fmt.Errorf("paddle: decode transaction: %w", err)
		}
		rec, ok := transactionRecordFromEntity(tx, payload.EventID, payload.EventType, occurred)
		return rec, ok, nil
	case strings.HasPrefix(payload.EventType, "adjustment."):
		var adj struct {
			ID             string            `json:"id"`
			Action         string            `json:"action"`
			Status         string            `json:"status"`
			CustomerID     string            `json:"customer_id"`
			SubscriptionID string            `json:"subscription_id"`
			TransactionID  string            `json:"transaction_id"`
			CurrencyCode   string            `json:"currency_code"`
			CustomData     map[string]string `json:"custom_data"`
			CreatedAt      string            `json:"created_at"`
			Totals         struct {
				Total json.RawMessage `json:"total"`
			} `json:"totals"`
		}
		if err := json.Unmarshal(payload.Data, &adj); err != nil {
			return TransactionRecord{}, false, fmt.Errorf("paddle: decode adjustment: %w", err)
		}
		if strings.ToLower(strings.TrimSpace(adj.Status)) != "approved" {
			return TransactionRecord{}, false, nil
		}
		kind := "adjustment"
		switch {
		case strings.Contains(strings.ToLower(adj.Action), "chargeback"):
			kind = "chargeback"
		case strings.Contains(strings.ToLower(adj.Action), "refund"):
			kind = "refund"
		}
		gross := parseMinor(adj.Totals.Total)
		if gross < 0 {
			gross = -gross
		}
		rec := TransactionRecord{
			ProviderTransactionID: firstNonEmpty(adj.TransactionID, adj.ID),
			EventID:               payload.EventID,
			StudentID:             adj.CustomData["student_id"],
			CustomerID:            adj.CustomerID,
			SubscriptionID:        adj.SubscriptionID,
			Kind:                  kind,
			Status:                "approved",
			Currency:              strings.ToUpper(strings.TrimSpace(adj.CurrencyCode)),
			GrossMinor:            gross,
			NetMinor:              gross,
			OccurredAt:            parseTime(adj.CreatedAt, occurred),
		}
		if rec.Currency == "" {
			rec.Currency = "USD"
		}
		return rec, true, nil
	default:
		return TransactionRecord{}, false, nil
	}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// ParseEvent translates one verified Paddle payload. It deliberately does not
// accept a full provider payload into billing.Event: only the fields the state
// machine needs are copied.
func ParseEvent(raw []byte) (billing.Event, error) {
	var payload paddleEvent
	if err := json.Unmarshal(raw, &payload); err != nil {
		return billing.Event{}, fmt.Errorf("paddle: decode event: %w", err)
	}
	if strings.TrimSpace(payload.EventID) == "" || strings.TrimSpace(payload.EventType) == "" {
		return billing.Event{}, errors.New("paddle: event id and type are required")
	}
	occurred := parseTime(payload.OccurredAt, time.Now().UTC())
	event := billing.Event{
		ID:         payload.EventID,
		Provider:   "paddle",
		Type:       billing.EventType(payload.EventType),
		OccurredAt: occurred,
	}
	switch {
	case strings.HasPrefix(payload.EventType, "subscription."):
		var sub paddleSubscription
		if err := json.Unmarshal(payload.Data, &sub); err != nil {
			return billing.Event{}, fmt.Errorf("paddle: decode subscription: %w", err)
		}
		event.SubscriptionID = sub.ID
		event.CustomerID = sub.CustomerID
		event.StudentID = sub.CustomData["student_id"]
		event.CurrentPeriodEnd = parseTime(sub.CurrentBillingPeriod.EndsAt, time.Time{})
		if payload.EventType == "subscription.canceled" && event.CurrentPeriodEnd.IsZero() {
			// Paddle clears current_billing_period once a cancellation actually takes
			// effect (both on immediate cancel and at the end of a scheduled cancel).
			// Use canceled_at so billing.Apply ends access instead of carrying forward
			// the previous future billing period end.
			event.CurrentPeriodEnd = parseTime(sub.CanceledAt, occurred)
		}
		// NextBilledAt is the next charge, not the end of a trial. Using it as a
		// fallback stamped a paying subscriber's trial end into the future.
		if len(sub.Items) > 0 {
			event.PriceID = sub.Items[0].Price.ID
			if sub.Items[0].TrialDates != nil {
				event.TrialEndsAt = parseTime(sub.Items[0].TrialDates.EndsAt, time.Time{})
			}
		}
		if sub.ScheduledChange != nil && sub.ScheduledChange.Action == "cancel" {
			event.CancelAt = parseTime(sub.ScheduledChange.EffectiveAt, time.Time{})
		}
		scheduledCancel := sub.ScheduledChange != nil && strings.EqualFold(sub.ScheduledChange.Action, "cancel")
		event.Type = subscriptionEventType(payload.EventType, sub.Status, scheduledCancel)
	case strings.HasPrefix(payload.EventType, "transaction."):
		var tx paddleTransaction
		if err := json.Unmarshal(payload.Data, &tx); err != nil {
			return billing.Event{}, fmt.Errorf("paddle: decode transaction: %w", err)
		}
		event.SubscriptionID = tx.SubscriptionID
		event.CustomerID = tx.CustomerID
		event.StudentID = tx.CustomData["student_id"]
		if len(tx.Items) > 0 {
			event.PriceID = tx.Items[0].Price.ID
		}
		event.Type = transactionEventType(payload.EventType)
	case strings.HasPrefix(payload.EventType, "adjustment."):
		var adj struct {
			Action         string            `json:"action"`
			Status         string            `json:"status"`
			CustomerID     string            `json:"customer_id"`
			SubscriptionID string            `json:"subscription_id"`
			CustomData     map[string]string `json:"custom_data"`
		}
		if err := json.Unmarshal(payload.Data, &adj); err != nil {
			return billing.Event{}, fmt.Errorf("paddle: decode adjustment: %w", err)
		}
		event.CustomerID = adj.CustomerID
		event.SubscriptionID = adj.SubscriptionID
		event.StudentID = adj.CustomData["student_id"]
		event.Type = adjustmentEventType(payload.EventType, adj.Action, adj.Status)
	}
	return event, nil
}

func subscriptionEventType(name, status string, scheduledCancel bool) billing.EventType {
	switch name {
	case "subscription.trialing":
		return billing.EventTrialStarted
	case "subscription.canceled":
		return billing.EventSubscriptionCancel
	case "subscription.past_due":
		return billing.EventPaymentFailed
	case "subscription.paused":
		return billing.EventSubscriptionExpired
	case "subscription.resumed":
		return billing.EventSubscriptionReact
	case "subscription.activated":
		return billing.EventSubscriptionActive
	case "subscription.created":
		// A created subscription carries whatever status the provider says.
		// Forcing every non-trial state to "active" granted access to paused
		// and canceled subscriptions.
		switch strings.ToLower(status) {
		case "trialing":
			return billing.EventTrialStarted
		case "active":
			return billing.EventSubscriptionActive
		case "canceled":
			return billing.EventSubscriptionCancel
		case "past_due":
			return billing.EventPaymentFailed
		case "paused":
			return billing.EventSubscriptionExpired
		}
		return billing.EventType(name)
	case "subscription.updated":
		switch strings.ToLower(status) {
		case "trialing":
			return billing.EventTrialStarted
		case "active":
			if scheduledCancel {
				return billing.EventSubscriptionCancelScheduled
			}
			return billing.EventSubscriptionRenewed
		case "canceled":
			return billing.EventSubscriptionCancel
		case "past_due":
			return billing.EventPaymentFailed
		case "paused":
			return billing.EventSubscriptionExpired
		}
	}
	return billing.EventType(name)
}

func transactionEventType(name string) billing.EventType {
	switch name {
	case "transaction.completed", "transaction.paid":
		return billing.EventInvoicePaid
	case "transaction.payment_failed", "transaction.past_due":
		return billing.EventPaymentFailed
	}
	return billing.EventType(name)
}

func adjustmentEventType(name, action, status string) billing.EventType {
	action = strings.ToLower(strings.TrimSpace(action))
	status = strings.ToLower(strings.TrimSpace(status))
	// A pending or rejected adjustment is not money that moved. Only an
	// approved one may revoke access.
	if status != "approved" {
		return billing.EventType(name)
	}
	// "chargeback_reverse" is the merchant winning the dispute; substring
	// matching on "chargeback" read it as a new chargeback and revoked access.
	switch {
	case strings.Contains(action, "chargeback_reverse"):
		return billing.EventChargebackReversed
	case strings.Contains(action, "chargeback"):
		return billing.EventChargebackOpened
	case strings.Contains(action, "refund"):
		return billing.EventRefundIssued
	}
	// A credit or other adjustment is recorded as a provider event and ignored
	// by the state machine rather than guessed into a refund.
	return billing.EventType(name)
}

func parseTime(value string, fallback time.Time) time.Time {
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
