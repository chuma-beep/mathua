package storage

import (
	"errors"
	"testing"
)

func contributorStoreFor(t *testing.T, repo Repository) ContributorStore {
	t.Helper()
	store, ok := repo.(ContributorStore)
	if !ok {
		t.Fatalf("%T does not implement ContributorStore", repo)
	}
	return store
}

func TestContributorLifecycleAndIdentityAreServerSide(t *testing.T) {
	repo := newTestStore(t)
	store := contributorStoreFor(t, repo)
	ada, err := repo.CreateStudent("contributor-ada")
	if err != nil {
		t.Fatal(err)
	}
	grace, err := repo.CreateStudent("contributor-grace")
	if err != nil {
		t.Fatal(err)
	}

	rec, err := store.ApproveContributor(ContributorRecord{
		GithubID: "4242", GithubUsername: "ada-gh",
	}, "owner-1", "merged three mathematical corrections")
	if err != nil {
		t.Fatalf("approve: %v", err)
	}
	if rec.Status != "approved" || rec.GithubID != "4242" || rec.ApprovedBy != "owner-1" {
		t.Fatalf("unexpected record: %+v", rec)
	}

	linked, err := store.LinkContributor(ada.ID, "4242", "ada-gh")
	if err != nil || linked == nil || linked.StudentID != ada.ID {
		t.Fatalf("link: %+v %v", linked, err)
	}
	got, err := store.GetApprovedContributorByStudent(ada.ID)
	if err != nil || got == nil || got.ID != rec.ID {
		t.Fatalf("approved lookup: %+v %v", got, err)
	}

	// A username change is display data, not a new identity.
	linked, err = store.LinkContributor(ada.ID, "4242", "ada-renamed")
	if err != nil || linked.GithubUsername != "ada-renamed" {
		t.Fatalf("rename: %+v %v", linked, err)
	}

	// The same GitHub id must never move to another Mathua account.
	if _, err := store.LinkContributor(grace.ID, "4242", "ada-renamed"); !errors.Is(err, ErrContributorLinked) {
		t.Fatalf("cross-account link error = %v, want ErrContributorLinked", err)
	}
	if got, _ := store.GetApprovedContributorByStudent(grace.ID); got != nil {
		t.Fatal("Grace inherited Ada's contributor record")
	}

	// A second GitHub id cannot claim a student who already has a record.
	if _, err := store.ApproveContributor(ContributorRecord{GithubID: "9999", StudentID: ada.ID}, "owner-1", "duplicate"); !errors.Is(err, ErrContributorLinked) {
		t.Fatalf("duplicate student error = %v", err)
	}

	revoked, err := store.RevokeContributor(rec.ID, "owner-1", "policy violation")
	if err != nil || revoked.Status != "revoked" || revoked.RevocationReason != "policy violation" {
		t.Fatalf("revoke: %+v %v", revoked, err)
	}
	if got, _ := store.GetApprovedContributorByStudent(ada.ID); got != nil {
		t.Fatal("revoked contributor still resolves as approved")
	}
	// The record keeps the link so an explicit restore can work.
	if revoked.StudentID != ada.ID {
		t.Fatalf("revoke dropped the link: %+v", revoked)
	}

	restored, err := store.RestoreContributor(rec.ID, "owner-1", "review complete")
	if err != nil || restored.Status != "approved" {
		t.Fatalf("restore: %+v %v", restored, err)
	}

	audit, err := store.ListContributorAudit(rec.ID, 50)
	if err != nil {
		t.Fatal(err)
	}
	actions := map[string]bool{}
	for _, a := range audit {
		actions[a.Action] = true
	}
	for _, want := range []string{"approve", "link", "username_change", "link_conflict", "revoke", "restore"} {
		if !actions[want] {
			t.Errorf("audit is missing %q: %+v", want, audit)
		}
	}
}

func TestContributorAccountDeletionDetachesWithoutTransfer(t *testing.T) {
	repo := newTestStore(t)
	store := contributorStoreFor(t, repo)
	ada, err := repo.CreateStudent("contributor-delete")
	if err != nil {
		t.Fatal(err)
	}
	rec, err := store.ApproveContributor(ContributorRecord{
		GithubID: "7777", GithubUsername: "ada", StudentID: ada.ID,
	}, "owner-1", "qualifying contribution")
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteAccount(ada.ID); err != nil {
		t.Fatalf("delete account: %v", err)
	}
	after, err := store.GetContributor(rec.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after == nil {
		t.Fatal("the contributor record was deleted; it is audit evidence")
	}
	if after.Status != "revoked" || after.StudentID != "" || after.RevokedBy != "account_deletion" {
		t.Fatalf("account deletion did not detach and revoke: %+v", after)
	}
	if got, _ := store.GetApprovedContributorByStudent(ada.ID); got != nil {
		t.Fatal("deleted account still resolves as an approved contributor")
	}

	// A future login with the same GitHub id must not silently inherit it.
	other, err := repo.CreateStudent("contributor-other")
	if err != nil {
		t.Fatal(err)
	}
	linked, err := store.LinkContributor(other.ID, "7777", "ada")
	if err != nil {
		t.Fatalf("link after deletion: %v", err)
	}
	if linked != nil && linked.StudentID == other.ID {
		t.Fatal("a revoked record was re-linked automatically")
	}
}

func TestContributorRejectsNonNumericGitHubID(t *testing.T) {
	repo := newTestStore(t)
	store := contributorStoreFor(t, repo)
	if _, err := store.ApproveContributor(ContributorRecord{GithubID: "ada"}, "owner-1", "x"); err == nil {
		t.Fatal("accepted a username as a GitHub identity key")
	}
}
