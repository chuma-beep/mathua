package storage

import (
	"os"
	"testing"
	"time"
)

func TestContributorPostgresParity(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set; skipping Postgres contributor check")
	}
	store, err := NewPostgresStore(dsn)
	if err != nil {
		t.Fatalf("open postgres: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	student, err := store.CreateStudent("Contributor Postgres")
	if err != nil {
		t.Fatal(err)
	}
	rec, err := store.ApproveContributor(ContributorRecord{
		GithubID: "987654321", GithubUsername: "pg-contributor",
	}, "owner-pg", "postgres parity")
	if err != nil {
		t.Fatalf("approve: %v", err)
	}
	if _, err := store.LinkContributor(student.ID, "987654321", "pg-contributor"); err != nil {
		t.Fatalf("link: %v", err)
	}
	if got, err := store.GetApprovedContributorByStudent(student.ID); err != nil || got == nil {
		t.Fatalf("approved lookup: %+v %v", got, err)
	}
	audit, err := store.ListContributorAudit(rec.ID, 20)
	if err != nil || len(audit) < 2 {
		t.Fatalf("audit: %+v %v", audit, err)
	}
	if _, err := store.RevokeContributor(rec.ID, "owner-pg", "parity revoke"); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if got, _ := store.GetApprovedContributorByStudent(student.ID); got != nil {
		t.Fatal("revoked contributor still approved")
	}
	if _, err := store.RestoreContributor(rec.ID, "owner-pg", "parity restore"); err != nil {
		t.Fatalf("restore: %v", err)
	}
	if _, err := store.BillingSummary(time.Now().UTC()); err != nil {
		t.Fatalf("billing summary: %v", err)
	}
	if err := store.DeleteAccount(student.ID); err != nil {
		t.Fatalf("delete account: %v", err)
	}
	after, err := store.GetContributor(rec.ID)
	if err != nil || after == nil || after.Status != "revoked" || after.StudentID != "" {
		t.Fatalf("account deletion detach: %+v %v", after, err)
	}
}
