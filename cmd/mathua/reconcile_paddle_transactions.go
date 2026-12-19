package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/billing/paddle"
	"github.com/chuma-beep/mathua/internal/storage"
)

// reconcilePaddleTransactions imports completed, non-zero Paddle payments into
// the provider-reported revenue ledger. It is dry-run by default and idempotent:
// rerunning it or receiving a later signed transaction webhook cannot create a
// second payment row for the same provider transaction.
func reconcilePaddleTransactions(apply bool) error {
	client := paddle.New(paddle.Config{
		APIKey:        strings.TrimSpace(os.Getenv("PADDLE_API_KEY")),
		WebhookSecret: strings.TrimSpace(os.Getenv("PADDLE_WEBHOOK_SECRET")),
		Environment:   strings.TrimSpace(os.Getenv("PADDLE_ENVIRONMENT")),
		MonthlyPrice:  strings.TrimSpace(os.Getenv("PADDLE_PRICE_MONTHLY")),
		AnnualPrice:   strings.TrimSpace(os.Getenv("PADDLE_PRICE_ANNUAL")),
	})
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	transactions, err := client.CompletedTransactions(ctx)
	if err != nil {
		return err
	}
	repo, _, err := openRepo()
	if err != nil {
		return err
	}
	defer repo.Close()
	revenue, ok := repo.(storage.BillingRevenueStore)
	if !ok {
		return errors.New("this store cannot record billing transactions")
	}
	subscriptions, _ := repo.(interface {
		GetBillingSubscriptionByProvider(provider, subscriptionID string) (*storage.BillingSubscriptionRecord, error)
	})
	var candidates []storage.BillingTransactionRecord
	zeroValue, skipped, missingStudent := 0, 0, 0
	for _, tx := range transactions {
		if tx.Kind != "payment" || tx.GrossMinor <= 0 {
			if tx.GrossMinor == 0 && tx.Kind == "payment" {
				zeroValue++
			} else {
				skipped++
			}
			continue
		}
		studentID := tx.StudentID
		if studentID == "" && tx.SubscriptionID != "" && subscriptions != nil {
			sub, err := subscriptions.GetBillingSubscriptionByProvider("paddle", tx.SubscriptionID)
			if err != nil {
				return fmt.Errorf("look up subscription for transaction %s: %w", tx.ProviderTransactionID, err)
			}
			if sub != nil {
				studentID = sub.StudentID
			}
		}
		if studentID == "" {
			missingStudent++
		}
		candidates = append(candidates, storage.BillingTransactionRecord{
			Provider:               "paddle",
			ProviderTransactionID:  tx.ProviderTransactionID,
			StudentID:              studentID,
			ProviderCustomerID:     tx.CustomerID,
			ProviderSubscriptionID: tx.SubscriptionID,
			Kind:                   tx.Kind,
			Status:                 tx.Status,
			Currency:               tx.Currency,
			GrossMinor:             tx.GrossMinor,
			FeeMinor:               tx.FeeMinor,
			NetMinor:               tx.NetMinor,
			OccurredAt:             tx.OccurredAt,
			Source:                 "paddle_reconcile",
		})
	}
	fmt.Printf("paddle completed transactions: fetched=%d eligible=%d zero_value_skipped=%d other_skipped=%d missing_student=%d\n",
		len(transactions), len(candidates), zeroValue, skipped, missingStudent)
	for _, rec := range candidates {
		fmt.Printf("  %s %s gross=%d fee=%d net=%d %s\n",
			rec.ProviderTransactionID, rec.Kind, rec.GrossMinor, rec.FeeMinor, rec.NetMinor, rec.Currency)
	}
	if !apply {
		fmt.Println("dry run: no rows changed; pass --apply to import")
		return nil
	}
	inserted, duplicates := 0, 0
	for _, rec := range candidates {
		changed, err := revenue.RecordBillingTransaction(ctx, rec)
		if err != nil {
			return fmt.Errorf("record transaction %s: %w", rec.ProviderTransactionID, err)
		}
		if changed {
			inserted++
		} else {
			duplicates++
		}
	}
	fmt.Printf("applied: inserted=%d already_present=%d\n", inserted, duplicates)
	return nil
}
