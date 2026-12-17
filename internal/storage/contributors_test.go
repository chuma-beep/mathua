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
	if _, err := store.ApproveContributor(ContributorRecord{Email: "not-an-email"}, "owner-1", "x"); err == nil {
		t.Fatal("accepted an invalid email")
	}
	if _, err := store.ApproveContributor(ContributorRecord{}, "owner-1", "x"); err == nil {
		t.Fatal("accepted a record with neither github_id nor email")
	}
}

func TestContributorStudentOnlyApprovalReusesRecord(t *testing.T) {
	repo := newTestStore(t)
	store := contributorStoreFor(t, repo)
	ada, err := repo.CreateStudent("student-only-ada")
	if err != nil {
		t.Fatal(err)
	}
	grace, err := repo.CreateStudent("student-only-grace")
	if err != nil {
		t.Fatal(err)
	}

	rec, err := store.ApproveContributor(ContributorRecord{StudentID: ada.ID}, "owner-1", "donor")
	if err != nil {
		t.Fatalf("student-only approve: %v", err)
	}
	if rec.Status != "approved" || rec.StudentID != ada.ID || rec.GithubID != "" || rec.Email != "" {
		t.Fatalf("unexpected student-only record: %+v", rec)
	}
	got, err := store.GetApprovedContributorByStudent(ada.ID)
	if err != nil || got == nil || got.ID != rec.ID {
		t.Fatalf("student-only lookup: %+v %v", got, err)
	}

	// Adding a verified identity later updates the same record rather than
	// creating a second one for the same account.
	updated, err := store.ApproveContributor(ContributorRecord{
		GithubID: "8181", GithubUsername: "ada-gh", StudentID: ada.ID,
	}, "owner-1", "linked identity")
	if err != nil {
		t.Fatalf("identity update: %v", err)
	}
	if updated.ID != rec.ID || updated.GithubID != "8181" || updated.GithubUsername != "ada-gh" {
		t.Fatalf("unexpected updated record: %+v", updated)
	}

	if _, err := store.ApproveContributor(ContributorRecord{
		GithubID: "8181", StudentID: grace.ID,
	}, "owner-1", "conflict"); !errors.Is(err, ErrContributorLinked) {
		t.Fatalf("cross-account identity error = %v, want ErrContributorLinked", err)
	}
}

func TestContributorApprovalAndLinkByEmail(t *testing.T) {
	repo := newTestStore(t)
	store := contributorStoreFor(t, repo)
	donor1, err := repo.CreateStudent("donor-one")
	if err != nil {
		t.Fatal(err)
	}
	donor2, err := repo.CreateStudent("donor-two")
	if err != nil {
		t.Fatal(err)
	}

	// Two separate email-only donor records must coexist without colliding on empty github_id.
	r1, err := store.ApproveContributor(ContributorRecord{Email: "DonorOne@Example.COM"}, "owner-1", "donation")
	if err != nil {
		t.Fatalf("approve donor 1: %v", err)
	}
	if r1.Email != "donorone@example.com" || r1.GithubID != "" {
		t.Fatalf("unexpected donor 1 record: %+v", r1)
	}
	r2, err := store.ApproveContributor(ContributorRecord{Email: "donor2@example.com"}, "owner-1", "donation")
	if err != nil {
		t.Fatalf("approve donor 2: %v", err)
	}
	if r2.ID == r1.ID {
		t.Fatalf("expected distinct contributor records for distinct emails")
	}

	// Attaching an email to an existing GitHub record updates that record in place.
	gh, err := store.ApproveContributor(ContributorRecord{GithubID: "5409503", GithubUsername: "phillipbess"}, "owner-1", "PR")
	if err != nil {
		t.Fatalf("approve github: %v", err)
	}
	ghWithEmail, err := store.ApproveContributor(ContributorRecord{GithubID: "5409503", Email: "BessPhillip@gmail.com"}, "owner-1", "PR and donation")
	if err != nil {
		t.Fatalf("attach email to github record: %v", err)
	}
	if ghWithEmail.ID != gh.ID || ghWithEmail.Email != "bessphillip@gmail.com" || ghWithEmail.GithubUsername != "phillipbess" {
		t.Fatalf("unexpected updated record: %+v", ghWithEmail)
	}

	// Verified email login links the empty approved slot and refuses cross-account takeover.
	linked, err := store.LinkContributorByEmail(donor1.ID, "donorone@example.com", "google_oauth")
	if err != nil || linked == nil || linked.StudentID != donor1.ID {
		t.Fatalf("link by email: %+v %v", linked, err)
	}
	if got, err := store.GetApprovedContributorByStudent(donor1.ID); err != nil || got == nil || got.ID != r1.ID {
		t.Fatalf("approved lookup by student: %+v %v", got, err)
	}
	if _, err := store.LinkContributorByEmail(donor2.ID, "donorone@example.com", "google_oauth"); !errors.Is(err, ErrContributorLinked) {
		t.Fatalf("cross-account email link = %v, want ErrContributorLinked", err)
	}

	// List search finds records by email.
	matches, total, err := store.ListContributors("bessphillip@gmail.com", "approved", 20, 0)
	if err != nil || total != 1 || len(matches) != 1 || matches[0].ID != gh.ID {
		t.Fatalf("list by email: total=%d matches=%+v err=%v", total, matches, err)
	}
}
