package server

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/mailer"
	"github.com/chuma-beep/mathua/internal/storage"
)

const (
	directSubjectMaxLen = 140
	directBodyMaxLen    = 4000
	directNotifKind     = "direct_message"
)

type directThreadJSON struct {
	ID              string `json:"id"`
	StudentID       string `json:"student_id"`
	StudentName     string `json:"student_name,omitempty"`
	StudentUsername string `json:"student_username,omitempty"`
	StudentEmail    string `json:"student_email,omitempty"`
	Subject         string `json:"subject"`
	Status          string `json:"status"`
	AdminUnread     int    `json:"admin_unread"`
	StudentUnread   int    `json:"student_unread"`
	LastMessageAt   string `json:"last_message_at"`
	LastSenderRole  string `json:"last_sender_role"`
	LastPreview     string `json:"last_preview"`
	MessageCount    int    `json:"message_count"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

type directMessageJSON struct {
	ID         string `json:"id"`
	ThreadID   string `json:"thread_id"`
	SenderRole string `json:"sender_role"`
	SenderName string `json:"sender_name"`
	Body       string `json:"body"`
	CreatedAt  string `json:"created_at"`
}

func formatDirectThread(t storage.DirectThreadSummary, includeStudentIdentity bool) directThreadJSON {
	out := directThreadJSON{
		ID:             t.ID,
		StudentID:      t.StudentID,
		Subject:        t.Subject,
		Status:         t.Status,
		AdminUnread:    t.AdminUnread,
		StudentUnread:  t.StudentUnread,
		LastSenderRole: t.LastSenderRole,
		LastPreview:    t.LastPreview,
		MessageCount:   t.MessageCount,
	}
	if includeStudentIdentity {
		out.StudentName = t.StudentName
		out.StudentUsername = t.StudentUsername
		out.StudentEmail = t.StudentEmail
	}
	if !t.LastMessageAt.IsZero() {
		out.LastMessageAt = t.LastMessageAt.UTC().Format(time.RFC3339)
	}
	if !t.CreatedAt.IsZero() {
		out.CreatedAt = t.CreatedAt.UTC().Format(time.RFC3339)
	}
	if !t.UpdatedAt.IsZero() {
		out.UpdatedAt = t.UpdatedAt.UTC().Format(time.RFC3339)
	}
	return out
}

func formatDirectMessages(msgs []storage.DirectMessage, forAdmin bool) []directMessageJSON {
	out := make([]directMessageJSON, 0, len(msgs))
	for _, m := range msgs {
		senderName := "Mathua team"
		if m.SenderRole == storage.DirectSenderStudent {
			if strings.TrimSpace(m.SenderName) != "" {
				senderName = m.SenderName
			} else {
				senderName = "Learner"
			}
		} else if forAdmin && strings.TrimSpace(m.SenderName) != "" {
			senderName = m.SenderName
		}
		created := ""
		if !m.CreatedAt.IsZero() {
			created = m.CreatedAt.UTC().Format(time.RFC3339)
		}
		out = append(out, directMessageJSON{
			ID:         m.ID,
			ThreadID:   m.ThreadID,
			SenderRole: m.SenderRole,
			SenderName: senderName,
			Body:       m.Body,
			CreatedAt:  created,
		})
	}
	return out
}

func directMessageStore(w http.ResponseWriter, repo storage.Repository) (storage.DirectMessageStore, bool) {
	store, ok := repo.(storage.DirectMessageStore)
	if !ok {
		writeError(w, "direct messages are not supported by this store", http.StatusServiceUnavailable)
		return nil, false
	}
	return store, true
}

func randomNotificationID() string {
	var buf [12]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "ntf_dm_" + time.Now().UTC().Format("20060102150405.000000000")
	}
	return "ntf_" + hex.EncodeToString(buf[:])
}

func directMessagePreview(body string) string {
	clean := strings.Join(strings.Fields(strings.TrimSpace(body)), " ")
	runes := []rune(clean)
	if len(runes) <= 180 {
		return clean
	}
	return string(runes[:179]) + "…"
}

// hasVerifiedNotificationEmail reports whether the learner has a verified
// address where direct messages can be emailed. A verified linked identity
// counts even when students.email is empty; the delivery worker resolves the
// same effective address for the actual send.
func (s *Server) hasVerifiedNotificationEmail(studentID string) bool {
	if student, err := s.repo.GetStudent(studentID); err == nil && student != nil &&
		strings.TrimSpace(student.Email) != "" && student.EmailVerified {
		return true
	}
	identities, err := s.repo.ListIdentities(studentID)
	if err != nil {
		return false
	}
	for _, identity := range identities {
		if identity.EmailVerified && strings.TrimSpace(identity.Email) != "" {
			return true
		}
	}
	return false
}

// notifyLearnerDirectMessage publishes an in-app notification for a new admin
// direct message or reply, and optionally queues email and push delivery through
// the existing notification pipeline.
func (s *Server) notifyLearnerDirectMessage(studentID string, thread storage.DirectThreadSummary, msg storage.DirectMessage, sendEmail bool) {
	nStore, ok := s.repo.(storage.NotificationStore)
	if !ok {
		return
	}
	now := time.Now().UTC()
	notifID := randomNotificationID()
	title := strings.TrimSpace(thread.Subject)
	if title == "" {
		title = "Message from Mathua"
	}
	created, err := nStore.CreateNotification(&storage.Notification{
		ID:        notifID,
		StudentID: studentID,
		Kind:      directNotifKind,
		DedupeKey: "dm:" + msg.ID,
		Title:     title,
		Body:      directMessagePreview(msg.Body),
		Href:      "/messages?id=" + thread.ID,
		CreatedAt: now,
	})
	if err != nil || !created {
		if err != nil {
			log.Printf("direct message: notify %s: %v", studentID, err)
		}
		return
	}

	if _, err := nStore.CreateNotificationDelivery(&storage.NotificationDelivery{
		NotificationID: notifID,
		Channel:        storage.NotificationChannelInApp,
		Status:         storage.NotificationDeliverySent,
		SentAt:         now,
		ProviderID:     "app",
	}); err != nil {
		log.Printf("direct message: record in-app delivery %s: %v", studentID, err)
	}

	prefs, prefsErr := nStore.GetNotificationPreferences(studentID)
	if sendEmail && mailer.Configured() && prefsErr == nil && prefs != nil && prefs.EmailEnabled && s.hasVerifiedNotificationEmail(studentID) {
		if _, err := nStore.CreateNotificationDelivery(&storage.NotificationDelivery{
			NotificationID: notifID,
			Channel:        storage.NotificationChannelEmail,
			Status:         storage.NotificationDeliveryPending,
			NextAttemptAt:  now,
		}); err != nil {
			log.Printf("direct message: queue email delivery %s: %v", studentID, err)
		}
	}

	if prefsErr == nil && prefs != nil && prefs.PushEnabled {
		if _, err := nStore.CreateNotificationDelivery(&storage.NotificationDelivery{
			NotificationID: notifID,
			Channel:        storage.NotificationChannelPush,
			Status:         storage.NotificationDeliveryPending,
			NextAttemptAt:  now,
		}); err != nil {
			log.Printf("direct message: queue push delivery %s: %v", studentID, err)
		}
	}
}

// GET /api/admin/messages lists threads across users.
// POST /api/admin/messages creates a new thread with a single learner.
func (s *Server) handleAdminMessages(w http.ResponseWriter, r *http.Request) {
	store, ok := directMessageStore(w, s.repo)
	if !ok {
		return
	}

	switch r.Method {
	case http.MethodGet:
		q := r.URL.Query()
		status := q.Get("status")
		studentID := q.Get("student_id")
		search := q.Get("q")
		limit := adminLimit(q.Get("limit"), 50, 200)
		offset := adminOffset(q.Get("offset"))

		threads, total, err := store.ListDirectThreadsForAdmin(status, studentID, search, limit, offset)
		if err != nil {
			writeError(w, "failed to load messages", http.StatusInternalServerError)
			return
		}
		unreadThreads, err := store.AdminDirectMessageUnreadCount()
		if err != nil {
			log.Printf("admin messages unread count: %v", err)
		}
		out := make([]directThreadJSON, 0, len(threads))
		for _, t := range threads {
			out = append(out, formatDirectThread(t, true))
		}
		writeJSON(w, map[string]interface{}{
			"threads":        out,
			"total":          total,
			"unread_threads": unreadThreads,
		})

	case http.MethodPost:
		var req struct {
			StudentID string `json:"student_id"`
			Subject   string `json:"subject"`
			Body      string `json:"body"`
			SendEmail bool   `json:"send_email"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeError(w, "invalid request", http.StatusBadRequest)
			return
		}
		studentID := strings.TrimSpace(req.StudentID)
		subject := strings.TrimSpace(req.Subject)
		body := strings.TrimSpace(req.Body)
		if studentID == "" {
			writeError(w, "student_id is required", http.StatusBadRequest)
			return
		}
		if subject == "" || len([]rune(subject)) > directSubjectMaxLen {
			writeError(w, "subject must be between 1 and 140 characters", http.StatusBadRequest)
			return
		}
		if body == "" || len([]rune(body)) > directBodyMaxLen {
			writeError(w, "message body must be between 1 and 4000 characters", http.StatusBadRequest)
			return
		}
		target, err := s.repo.GetAdminUser(studentID)
		if err != nil {
			writeError(w, "failed to read user", http.StatusInternalServerError)
			return
		}
		if target == nil {
			writeError(w, "user not found", http.StatusNotFound)
			return
		}
		if !s.registeredAccount(studentID) {
			writeError(w, "cannot message an unclaimed guest account", http.StatusBadRequest)
			return
		}

		actor := actorFrom(r)
		thread, msg, err := store.CreateDirectThread(studentID, subject, actor.ID, body, time.Now().UTC())
		if err != nil {
			log.Printf("admin message create for %s: %v", studentID, err)
			writeError(w, "failed to send message", http.StatusInternalServerError)
			return
		}
		s.notifyLearnerDirectMessage(studentID, thread, msg, req.SendEmail)

		afterJSON, _ := json.Marshal(map[string]interface{}{
			"thread_id":  thread.ID,
			"subject":    thread.Subject,
			"send_email": req.SendEmail,
		})
		if _, err := s.repo.RecordAdminAudit(storage.AdminAuditRecord{
			ActorID:    actor.ID,
			Action:     "user.direct_message",
			EntityType: "user",
			EntityID:   studentID,
			BeforeJSON: "{}",
			AfterJSON:  string(afterJSON),
		}); err != nil {
			log.Printf("admin message audit for %s: %v", studentID, err)
		}

		_, msgs, _ := store.GetDirectThread(thread.ID)
		writeJSON(w, map[string]interface{}{
			"thread":   formatDirectThread(thread, true),
			"messages": formatDirectMessages(msgs, true),
		})

	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// GET /api/admin/messages/{id} reads a thread and clears admin_unread.
// POST /api/admin/messages/{id}/reply appends an admin reply.
// PATCH /api/admin/messages/{id} updates thread status ("open" | "closed").
func (s *Server) handleAdminMessageThread(w http.ResponseWriter, r *http.Request) {
	store, ok := directMessageStore(w, s.repo)
	if !ok {
		return
	}
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/admin/messages/"), "/")
	if rest == "" {
		writeError(w, "invalid thread id", http.StatusBadRequest)
		return
	}

	if threadID, isReply := strings.CutSuffix(rest, "/reply"); isReply {
		threadID = strings.Trim(threadID, "/")
		if threadID == "" || strings.Contains(threadID, "/") {
			writeError(w, "invalid thread id", http.StatusBadRequest)
			return
		}
		if r.Method != http.MethodPost {
			writeError(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Body      string `json:"body"`
			SendEmail bool   `json:"send_email"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeError(w, "invalid request", http.StatusBadRequest)
			return
		}
		body := strings.TrimSpace(req.Body)
		if body == "" || len([]rune(body)) > directBodyMaxLen {
			writeError(w, "message body must be between 1 and 4000 characters", http.StatusBadRequest)
			return
		}
		actor := actorFrom(r)
		thread, msg, err := store.AppendDirectMessage(threadID, actor.ID, storage.DirectSenderAdmin, body, time.Now().UTC())
		if errors.Is(err, storage.ErrDirectThreadNotFound) {
			writeError(w, "thread not found", http.StatusNotFound)
			return
		}
		if err != nil {
			log.Printf("admin reply %s: %v", threadID, err)
			writeError(w, "failed to send reply", http.StatusInternalServerError)
			return
		}
		s.notifyLearnerDirectMessage(thread.StudentID, thread, msg, req.SendEmail)

		afterJSON, _ := json.Marshal(map[string]interface{}{
			"thread_id":  thread.ID,
			"message_id": msg.ID,
			"send_email": req.SendEmail,
		})
		if _, err := s.repo.RecordAdminAudit(storage.AdminAuditRecord{
			ActorID:    actor.ID,
			Action:     "user.direct_message_reply",
			EntityType: "user",
			EntityID:   thread.StudentID,
			BeforeJSON: "{}",
			AfterJSON:  string(afterJSON),
		}); err != nil {
			log.Printf("admin reply audit %s: %v", threadID, err)
		}

		_, msgs, _ := store.GetDirectThread(thread.ID)
		writeJSON(w, map[string]interface{}{
			"thread":   formatDirectThread(thread, true),
			"messages": formatDirectMessages(msgs, true),
		})
		return
	}

	if strings.Contains(rest, "/") {
		writeError(w, "not found", http.StatusNotFound)
		return
	}
	threadID := rest

	switch r.Method {
	case http.MethodGet:
		thread, msgs, err := store.GetDirectThread(threadID)
		if err != nil {
			writeError(w, "failed to load thread", http.StatusInternalServerError)
			return
		}
		if thread == nil {
			writeError(w, "thread not found", http.StatusNotFound)
			return
		}
		if thread.AdminUnread > 0 {
			if err := store.MarkDirectThreadRead(threadID, storage.DirectSenderAdmin); err != nil {
				log.Printf("admin mark thread read %s: %v", threadID, err)
			} else {
				thread.AdminUnread = 0
			}
		}
		writeJSON(w, map[string]interface{}{
			"thread":   formatDirectThread(*thread, true),
			"messages": formatDirectMessages(msgs, true),
		})

	case http.MethodPatch:
		var req struct {
			Status string `json:"status"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeError(w, "invalid request", http.StatusBadRequest)
			return
		}
		status := strings.ToLower(strings.TrimSpace(req.Status))
		if status != storage.DirectThreadStatusOpen && status != storage.DirectThreadStatusClosed {
			writeError(w, "status must be open or closed", http.StatusBadRequest)
			return
		}
		updated, err := store.SetDirectThreadStatus(threadID, status, time.Now().UTC())
		if errors.Is(err, storage.ErrDirectThreadNotFound) {
			writeError(w, "thread not found", http.StatusNotFound)
			return
		}
		if err != nil {
			writeError(w, "failed to update thread status", http.StatusInternalServerError)
			return
		}
		actor := actorFrom(r)
		afterJSON, _ := json.Marshal(map[string]interface{}{
			"thread_id": updated.ID,
			"status":    updated.Status,
		})
		if _, err := s.repo.RecordAdminAudit(storage.AdminAuditRecord{
			ActorID:    actor.ID,
			Action:     "user.direct_message_status",
			EntityType: "user",
			EntityID:   updated.StudentID,
			BeforeJSON: "{}",
			AfterJSON:  string(afterJSON),
		}); err != nil {
			log.Printf("admin thread status audit %s: %v", threadID, err)
		}
		writeJSON(w, map[string]interface{}{
			"thread": formatDirectThread(updated, true),
		})

	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// GET /api/messages lists the signed-in learner's own direct message threads.
func (s *Server) handleDirectMessages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" || !s.registeredAccount(studentID) {
		writeJSON(w, map[string]interface{}{
			"threads": []directThreadJSON{},
			"unread":  0,
		})
		return
	}
	store, ok := directMessageStore(w, s.repo)
	if !ok {
		return
	}
	threads, err := store.ListDirectThreadsForStudent(studentID, 50)
	if err != nil {
		writeError(w, "failed to load messages", http.StatusInternalServerError)
		return
	}
	unread, err := store.DirectMessageUnreadCount(studentID)
	if err != nil {
		log.Printf("learner direct message unread %s: %v", studentID, err)
	}
	out := make([]directThreadJSON, 0, len(threads))
	for _, t := range threads {
		out = append(out, formatDirectThread(t, false))
	}
	writeJSON(w, map[string]interface{}{
		"threads": out,
		"unread":  unread,
	})
}

// GET /api/messages/{id} reads one learner-owned thread and clears student_unread.
// POST /api/messages/{id}/reply appends the learner's reply when the thread is open.
func (s *Server) handleDirectMessageThread(w http.ResponseWriter, r *http.Request) {
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" || !s.registeredAccount(studentID) {
		writeError(w, "sign in with a registered account to read messages", http.StatusForbidden)
		return
	}
	store, ok := directMessageStore(w, s.repo)
	if !ok {
		return
	}
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/messages/"), "/")
	if rest == "" {
		writeError(w, "invalid thread id", http.StatusBadRequest)
		return
	}

	if threadID, isReply := strings.CutSuffix(rest, "/reply"); isReply {
		threadID = strings.Trim(threadID, "/")
		if threadID == "" || strings.Contains(threadID, "/") {
			writeError(w, "invalid thread id", http.StatusBadRequest)
			return
		}
		if r.Method != http.MethodPost {
			writeError(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		existing, _, err := store.GetDirectThread(threadID)
		if err != nil {
			writeError(w, "failed to read thread", http.StatusInternalServerError)
			return
		}
		// Return 404 when the thread belongs to someone else so thread ids are not enumerable.
		if existing == nil || existing.StudentID != studentID {
			writeError(w, "thread not found", http.StatusNotFound)
			return
		}
		var req struct {
			Body string `json:"body"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeError(w, "invalid request", http.StatusBadRequest)
			return
		}
		body := strings.TrimSpace(req.Body)
		if body == "" || len([]rune(body)) > directBodyMaxLen {
			writeError(w, "reply must be between 1 and 4000 characters", http.StatusBadRequest)
			return
		}
		updated, _, err := store.AppendDirectMessage(threadID, studentID, storage.DirectSenderStudent, body, time.Now().UTC())
		if errors.Is(err, storage.ErrDirectThreadClosed) {
			writeError(w, "this conversation is closed", http.StatusConflict)
			return
		}
		if errors.Is(err, storage.ErrDirectThreadNotFound) {
			writeError(w, "thread not found", http.StatusNotFound)
			return
		}
		if err != nil {
			writeError(w, "failed to send reply", http.StatusInternalServerError)
			return
		}
		_, msgs, _ := store.GetDirectThread(threadID)
		writeJSON(w, map[string]interface{}{
			"thread":   formatDirectThread(updated, false),
			"messages": formatDirectMessages(msgs, false),
		})
		return
	}

	if strings.Contains(rest, "/") {
		writeError(w, "not found", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	thread, msgs, err := store.GetDirectThread(rest)
	if err != nil {
		writeError(w, "failed to load thread", http.StatusInternalServerError)
		return
	}
	if thread == nil || thread.StudentID != studentID {
		writeError(w, "thread not found", http.StatusNotFound)
		return
	}
	if thread.StudentUnread > 0 {
		if err := store.MarkDirectThreadRead(rest, storage.DirectSenderStudent); err != nil {
			log.Printf("learner mark thread read %s: %v", rest, err)
		} else {
			thread.StudentUnread = 0
		}
	}
	writeJSON(w, map[string]interface{}{
		"thread":   formatDirectThread(*thread, false),
		"messages": formatDirectMessages(msgs, false),
	})
}
