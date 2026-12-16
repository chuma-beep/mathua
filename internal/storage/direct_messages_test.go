package storage

import (
	"errors"
	"testing"
	"time"
)

func TestDirectMessageLifecycle(t *testing.T) {
	store, err := NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("sqlite: %v", err)
	}
	defer store.Close()

	adminUser, err := store.CreateStudent("Owner")
	if err != nil {
		t.Fatalf("create admin: %v", err)
	}
	learner, err := store.CreateStudent("Ada")
	if err != nil {
		t.Fatalf("create learner: %v", err)
	}

	t0 := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	thread, msg, err := store.CreateDirectThread(learner.ID, "Welcome to Mathua Plus", adminUser.ID, "Thanks for supporting Mathua.", t0)
	if err != nil {
		t.Fatalf("create thread: %v", err)
	}
	if thread.StudentUnread != 1 || thread.AdminUnread != 0 || thread.Status != DirectThreadStatusOpen {
		t.Fatalf("unexpected initial thread: %+v", thread)
	}
	if msg.SenderRole != DirectSenderAdmin || msg.Body != "Thanks for supporting Mathua." {
		t.Fatalf("unexpected initial msg: %+v", msg)
	}

	// Learner reads and replies.
	if err := store.MarkDirectThreadRead(thread.ID, DirectSenderStudent); err != nil {
		t.Fatalf("mark student read: %v", err)
	}
	unreadStudent, err := store.DirectMessageUnreadCount(learner.ID)
	if err != nil || unreadStudent != 0 {
		t.Fatalf("expected 0 student unread, got %d (%v)", unreadStudent, err)
	}

	updated, reply, err := store.AppendDirectMessage(thread.ID, learner.ID, DirectSenderStudent, "Thank you so much!", t0.Add(time.Minute))
	if err != nil {
		t.Fatalf("student reply: %v", err)
	}
	if updated.AdminUnread != 1 || updated.StudentUnread != 0 || updated.MessageCount != 2 || reply.SenderRole != DirectSenderStudent {
		t.Fatalf("unexpected state after student reply: %+v %+v", updated, reply)
	}
	adminUnread, err := store.AdminDirectMessageUnreadCount()
	if err != nil || adminUnread != 1 {
		t.Fatalf("expected 1 admin unread thread, got %d (%v)", adminUnread, err)
	}

	// Admin lists, searches and closes thread; learner cannot reply once closed.
	list, total, err := store.ListDirectThreadsForAdmin("open", "", "ada", 20, 0)
	if err != nil || total != 1 || len(list) != 1 || list[0].ID != thread.ID {
		t.Fatalf("unexpected admin list: len=%d total=%d err=%v", len(list), total, err)
	}

	closed, err := store.SetDirectThreadStatus(thread.ID, DirectThreadStatusClosed, t0.Add(2*time.Minute))
	if err != nil || closed.Status != DirectThreadStatusClosed {
		t.Fatalf("close thread: %+v err=%v", closed, err)
	}
	if _, _, err := store.AppendDirectMessage(thread.ID, learner.ID, DirectSenderStudent, "Still open?", t0.Add(3*time.Minute)); !errors.Is(err, ErrDirectThreadClosed) {
		t.Fatalf("expected ErrDirectThreadClosed, got %v", err)
	}

	// Admin reply reopens thread automatically and increments student_unread.
	reopened, _, err := store.AppendDirectMessage(thread.ID, adminUser.ID, DirectSenderAdmin, "Reopening with an update.", t0.Add(4*time.Minute))
	if err != nil || reopened.Status != DirectThreadStatusOpen || reopened.StudentUnread != 1 || reopened.AdminUnread != 0 {
		t.Fatalf("unexpected reopened state: %+v err=%v", reopened, err)
	}

	// Deleting learner account cleans up threads and messages cleanly.
	if err := store.DeleteAccount(learner.ID); err != nil {
		t.Fatalf("delete account: %v", err)
	}
	got, _, err := store.GetDirectThread(thread.ID)
	if err != nil || got != nil {
		t.Fatalf("expected thread deleted with account, got %+v (%v)", got, err)
	}
}
