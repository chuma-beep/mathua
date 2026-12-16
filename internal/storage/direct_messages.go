package storage

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	DirectThreadStatusOpen   = "open"
	DirectThreadStatusClosed = "closed"

	DirectSenderAdmin   = "admin"
	DirectSenderStudent = "student"
)

var (
	ErrDirectThreadNotFound = errors.New("direct message thread not found")
	ErrDirectThreadClosed   = errors.New("direct message thread is closed")
)

// DirectThreadSummary is one conversation between Mathua staff and one learner,
// enriched with the learner's display fields and the latest message preview.
type DirectThreadSummary struct {
	ID              string
	StudentID       string
	StudentName     string
	StudentUsername string
	StudentEmail    string
	Subject         string
	Status          string
	CreatedBy       string
	AdminUnread     int
	StudentUnread   int
	LastMessageAt   time.Time
	LastSenderRole  string
	LastPreview     string
	MessageCount    int
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// DirectMessage is one message inside a direct thread.
type DirectMessage struct {
	ID         string
	ThreadID   string
	SenderID   string
	SenderRole string
	SenderName string
	Body       string
	CreatedAt  time.Time
}

// DirectMessageStore persists two-way conversations between administrators and
// individual learners. Kept as a separate interface so mock repositories that do
// not implement it degrade safely without failing to compile.
type DirectMessageStore interface {
	CreateDirectThread(studentID, subject, senderID, body string, now time.Time) (DirectThreadSummary, DirectMessage, error)
	AppendDirectMessage(threadID, senderID, senderRole, body string, now time.Time) (DirectThreadSummary, DirectMessage, error)
	ListDirectThreadsForAdmin(status, studentID, query string, limit, offset int) ([]DirectThreadSummary, int, error)
	ListDirectThreadsForStudent(studentID string, limit int) ([]DirectThreadSummary, error)
	GetDirectThread(threadID string) (*DirectThreadSummary, []DirectMessage, error)
	MarkDirectThreadRead(threadID, viewerRole string) error
	SetDirectThreadStatus(threadID, status string, now time.Time) (DirectThreadSummary, error)
	DirectMessageUnreadCount(studentID string) (int, error)
	AdminDirectMessageUnreadCount() (int, error)
}

var _ DirectMessageStore = (*SQLiteStore)(nil)
var _ DirectMessageStore = (*PostgresStore)(nil)

type directMessageAccess struct {
	db     *sql.DB
	rebind func(string) string
}

func (s *SQLiteStore) directMessages() directMessageAccess {
	return directMessageAccess{db: s.db, rebind: func(q string) string { return q }}
}

func (s *PostgresStore) directMessages() directMessageAccess {
	return directMessageAccess{db: s.db, rebind: rebindDollars}
}

func randomDirectID(prefix string) (string, error) {
	var buf [12]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	return prefix + hex.EncodeToString(buf[:]), nil
}

func (a directMessageAccess) createThread(studentID, subject, senderID, body string, now time.Time) (DirectThreadSummary, DirectMessage, error) {
	studentID = strings.TrimSpace(studentID)
	subject = strings.TrimSpace(subject)
	senderID = strings.TrimSpace(senderID)
	body = strings.TrimSpace(body)
	if studentID == "" || subject == "" || senderID == "" || body == "" {
		return DirectThreadSummary{}, DirectMessage{}, fmt.Errorf("direct message: student_id, subject, sender_id and body are required")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	ts := now.UTC().UnixNano()
	threadID, err := randomDirectID("thr_")
	if err != nil {
		return DirectThreadSummary{}, DirectMessage{}, fmt.Errorf("direct message: thread id: %w", err)
	}
	msgID, err := randomDirectID("msg_")
	if err != nil {
		return DirectThreadSummary{}, DirectMessage{}, fmt.Errorf("direct message: message id: %w", err)
	}

	tx, err := a.db.BeginTx(context.Background(), nil)
	if err != nil {
		return DirectThreadSummary{}, DirectMessage{}, fmt.Errorf("direct message: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(context.Background(), a.rebind(`
		INSERT INTO direct_threads (
			id, student_id, subject, status, created_by,
			admin_unread, student_unread, last_message_at, last_sender_role,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, 0, 1, ?, ?, ?, ?)
	`), threadID, studentID, subject, DirectThreadStatusOpen, senderID, ts, DirectSenderAdmin, ts, ts); err != nil {
		return DirectThreadSummary{}, DirectMessage{}, fmt.Errorf("direct message: insert thread: %w", err)
	}
	if _, err := tx.ExecContext(context.Background(), a.rebind(`
		INSERT INTO direct_messages (id, thread_id, sender_id, sender_role, body, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`), msgID, threadID, senderID, DirectSenderAdmin, body, ts); err != nil {
		return DirectThreadSummary{}, DirectMessage{}, fmt.Errorf("direct message: insert message: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return DirectThreadSummary{}, DirectMessage{}, fmt.Errorf("direct message: commit: %w", err)
	}

	summary, _, err := a.getThread(threadID)
	if err != nil {
		return DirectThreadSummary{}, DirectMessage{}, err
	}
	if summary == nil {
		return DirectThreadSummary{}, DirectMessage{}, ErrDirectThreadNotFound
	}
	return *summary, DirectMessage{
		ID:         msgID,
		ThreadID:   threadID,
		SenderID:   senderID,
		SenderRole: DirectSenderAdmin,
		Body:       body,
		CreatedAt:  time.Unix(0, ts).UTC(),
	}, nil
}

func (a directMessageAccess) appendMessage(threadID, senderID, senderRole, body string, now time.Time) (DirectThreadSummary, DirectMessage, error) {
	threadID = strings.TrimSpace(threadID)
	senderID = strings.TrimSpace(senderID)
	senderRole = strings.TrimSpace(senderRole)
	body = strings.TrimSpace(body)
	if threadID == "" || senderID == "" || body == "" {
		return DirectThreadSummary{}, DirectMessage{}, fmt.Errorf("direct message: thread_id, sender_id and body are required")
	}
	if senderRole != DirectSenderAdmin && senderRole != DirectSenderStudent {
		return DirectThreadSummary{}, DirectMessage{}, fmt.Errorf("direct message: invalid sender role")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	ts := now.UTC().UnixNano()
	msgID, err := randomDirectID("msg_")
	if err != nil {
		return DirectThreadSummary{}, DirectMessage{}, fmt.Errorf("direct message: message id: %w", err)
	}

	tx, err := a.db.BeginTx(context.Background(), nil)
	if err != nil {
		return DirectThreadSummary{}, DirectMessage{}, fmt.Errorf("direct message: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var status string
	err = tx.QueryRowContext(context.Background(), a.rebind(`
		SELECT status FROM direct_threads WHERE id = ?
	`), threadID).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return DirectThreadSummary{}, DirectMessage{}, ErrDirectThreadNotFound
	}
	if err != nil {
		return DirectThreadSummary{}, DirectMessage{}, fmt.Errorf("direct message: read thread: %w", err)
	}
	if senderRole == DirectSenderStudent && status == DirectThreadStatusClosed {
		return DirectThreadSummary{}, DirectMessage{}, ErrDirectThreadClosed
	}

	if _, err := tx.ExecContext(context.Background(), a.rebind(`
		INSERT INTO direct_messages (id, thread_id, sender_id, sender_role, body, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`), msgID, threadID, senderID, senderRole, body, ts); err != nil {
		return DirectThreadSummary{}, DirectMessage{}, fmt.Errorf("direct message: insert reply: %w", err)
	}

	if senderRole == DirectSenderAdmin {
		_, err = tx.ExecContext(context.Background(), a.rebind(`
			UPDATE direct_threads
			SET status = 'open',
				admin_unread = 0,
				student_unread = student_unread + 1,
				last_message_at = ?,
				last_sender_role = 'admin',
				updated_at = ?
			WHERE id = ?
		`), ts, ts, threadID)
	} else {
		_, err = tx.ExecContext(context.Background(), a.rebind(`
			UPDATE direct_threads
			SET student_unread = 0,
				admin_unread = admin_unread + 1,
				last_message_at = ?,
				last_sender_role = 'student',
				updated_at = ?
			WHERE id = ?
		`), ts, ts, threadID)
	}
	if err != nil {
		return DirectThreadSummary{}, DirectMessage{}, fmt.Errorf("direct message: update thread: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return DirectThreadSummary{}, DirectMessage{}, fmt.Errorf("direct message: commit reply: %w", err)
	}

	summary, _, err := a.getThread(threadID)
	if err != nil {
		return DirectThreadSummary{}, DirectMessage{}, err
	}
	if summary == nil {
		return DirectThreadSummary{}, DirectMessage{}, ErrDirectThreadNotFound
	}
	return *summary, DirectMessage{
		ID:         msgID,
		ThreadID:   threadID,
		SenderID:   senderID,
		SenderRole: senderRole,
		Body:       body,
		CreatedAt:  time.Unix(0, ts).UTC(),
	}, nil
}

const directThreadSelectCols = `
	t.id, t.student_id,
	COALESCE(s.name, ''), COALESCE(s.username, ''), COALESCE(s.email, ''),
	t.subject, t.status, t.created_by,
	t.admin_unread, t.student_unread,
	t.last_message_at, t.last_sender_role,
	COALESCE((
		SELECT m.body FROM direct_messages m
		WHERE m.thread_id = t.id
		ORDER BY m.created_at DESC, m.id DESC
		LIMIT 1
	), ''),
	(SELECT COUNT(*) FROM direct_messages m WHERE m.thread_id = t.id),
	t.created_at, t.updated_at
`

func scanDirectThreadSummary(scan func(dest ...interface{}) error) (DirectThreadSummary, error) {
	var (
		out         DirectThreadSummary
		lastAt      int64
		createdAt   int64
		updatedAt   int64
		lastPreview string
	)
	if err := scan(
		&out.ID, &out.StudentID,
		&out.StudentName, &out.StudentUsername, &out.StudentEmail,
		&out.Subject, &out.Status, &out.CreatedBy,
		&out.AdminUnread, &out.StudentUnread,
		&lastAt, &out.LastSenderRole,
		&lastPreview, &out.MessageCount,
		&createdAt, &updatedAt,
	); err != nil {
		return DirectThreadSummary{}, err
	}
	if lastAt != 0 {
		out.LastMessageAt = time.Unix(0, lastAt).UTC()
	}
	if createdAt != 0 {
		out.CreatedAt = time.Unix(0, createdAt).UTC()
	}
	if updatedAt != 0 {
		out.UpdatedAt = time.Unix(0, updatedAt).UTC()
	}
	out.LastPreview = truncatePreview(lastPreview, 160)
	return out, nil
}

func truncatePreview(body string, max int) string {
	body = strings.Join(strings.Fields(strings.TrimSpace(body)), " ")
	runes := []rune(body)
	if len(runes) <= max {
		return body
	}
	return string(runes[:max-1]) + "…"
}

func (a directMessageAccess) listForAdmin(status, studentID, query string, limit, offset int) ([]DirectThreadSummary, int, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	var conds []string
	var args []interface{}

	switch strings.ToLower(strings.TrimSpace(status)) {
	case DirectThreadStatusOpen, DirectThreadStatusClosed:
		conds = append(conds, "t.status = ?")
		args = append(args, strings.ToLower(strings.TrimSpace(status)))
	}
	if studentID = strings.TrimSpace(studentID); studentID != "" {
		conds = append(conds, "t.student_id = ?")
		args = append(args, studentID)
	}
	if query = strings.ToLower(strings.TrimSpace(query)); query != "" {
		like := "%" + escapeLike(query) + "%"
		conds = append(conds, `(
			LOWER(t.subject) LIKE ? ESCAPE '\'
			OR LOWER(COALESCE(s.name, '')) LIKE ? ESCAPE '\'
			OR LOWER(COALESCE(s.username, '')) LIKE ? ESCAPE '\'
			OR LOWER(COALESCE(s.email, '')) LIKE ? ESCAPE '\'
			OR LOWER(t.student_id) LIKE ? ESCAPE '\'
		)`)
		args = append(args, like, like, like, like, like)
	}

	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	countSQL := `SELECT COUNT(*) FROM direct_threads t LEFT JOIN students s ON s.id = t.student_id` + where
	if err := a.db.QueryRowContext(context.Background(), a.rebind(countSQL), args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("direct message: count admin threads: %w", err)
	}

	pageArgs := append(append([]interface{}{}, args...), limit, offset)
	listSQL := `SELECT ` + directThreadSelectCols + `
		FROM direct_threads t
		LEFT JOIN students s ON s.id = t.student_id` + where + `
		ORDER BY (CASE WHEN t.admin_unread > 0 THEN 0 ELSE 1 END) ASC, t.last_message_at DESC, t.id DESC
		LIMIT ? OFFSET ?`
	rows, err := a.db.QueryContext(context.Background(), a.rebind(listSQL), pageArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("direct message: list admin threads: %w", err)
	}
	defer rows.Close()

	out := make([]DirectThreadSummary, 0)
	for rows.Next() {
		item, err := scanDirectThreadSummary(rows.Scan)
		if err != nil {
			return nil, 0, fmt.Errorf("direct message: scan admin thread: %w", err)
		}
		out = append(out, item)
	}
	return out, total, rows.Err()
}

func (a directMessageAccess) listForStudent(studentID string, limit int) ([]DirectThreadSummary, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := a.db.QueryContext(context.Background(), a.rebind(`
		SELECT `+directThreadSelectCols+`
		FROM direct_threads t
		LEFT JOIN students s ON s.id = t.student_id
		WHERE t.student_id = ?
		ORDER BY t.last_message_at DESC, t.id DESC
		LIMIT ?
	`), studentID, limit)
	if err != nil {
		return nil, fmt.Errorf("direct message: list student threads: %w", err)
	}
	defer rows.Close()

	out := make([]DirectThreadSummary, 0)
	for rows.Next() {
		item, err := scanDirectThreadSummary(rows.Scan)
		if err != nil {
			return nil, fmt.Errorf("direct message: scan student thread: %w", err)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (a directMessageAccess) getThread(threadID string) (*DirectThreadSummary, []DirectMessage, error) {
	row := a.db.QueryRowContext(context.Background(), a.rebind(`
		SELECT `+directThreadSelectCols+`
		FROM direct_threads t
		LEFT JOIN students s ON s.id = t.student_id
		WHERE t.id = ?
	`), threadID)
	summary, err := scanDirectThreadSummary(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("direct message: get thread: %w", err)
	}

	rows, err := a.db.QueryContext(context.Background(), a.rebind(`
		SELECT m.id, m.thread_id, m.sender_id, m.sender_role, COALESCE(s.name, ''), m.body, m.created_at
		FROM direct_messages m
		LEFT JOIN students s ON s.id = m.sender_id
		WHERE m.thread_id = ?
		ORDER BY m.created_at ASC, m.id ASC
	`), threadID)
	if err != nil {
		return nil, nil, fmt.Errorf("direct message: list messages: %w", err)
	}
	defer rows.Close()

	msgs := make([]DirectMessage, 0)
	for rows.Next() {
		var (
			m         DirectMessage
			createdAt int64
		)
		if err := rows.Scan(&m.ID, &m.ThreadID, &m.SenderID, &m.SenderRole, &m.SenderName, &m.Body, &createdAt); err != nil {
			return nil, nil, fmt.Errorf("direct message: scan message: %w", err)
		}
		if createdAt != 0 {
			m.CreatedAt = time.Unix(0, createdAt).UTC()
		}
		msgs = append(msgs, m)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	return &summary, msgs, nil
}

func (a directMessageAccess) markRead(threadID, viewerRole string) error {
	var q string
	switch viewerRole {
	case DirectSenderAdmin:
		q = `UPDATE direct_threads SET admin_unread = 0 WHERE id = ?`
	case DirectSenderStudent:
		q = `UPDATE direct_threads SET student_unread = 0 WHERE id = ?`
	default:
		return fmt.Errorf("direct message: invalid viewer role")
	}
	_, err := a.db.ExecContext(context.Background(), a.rebind(q), threadID)
	return err
}

func (a directMessageAccess) setStatus(threadID, status string, now time.Time) (DirectThreadSummary, error) {
	status = strings.ToLower(strings.TrimSpace(status))
	if status != DirectThreadStatusOpen && status != DirectThreadStatusClosed {
		return DirectThreadSummary{}, fmt.Errorf("direct message: status must be open or closed")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	res, err := a.db.ExecContext(context.Background(), a.rebind(`
		UPDATE direct_threads SET status = ?, updated_at = ? WHERE id = ?
	`), status, now.UTC().UnixNano(), threadID)
	if err != nil {
		return DirectThreadSummary{}, fmt.Errorf("direct message: set status: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return DirectThreadSummary{}, ErrDirectThreadNotFound
	}
	summary, _, err := a.getThread(threadID)
	if err != nil {
		return DirectThreadSummary{}, err
	}
	if summary == nil {
		return DirectThreadSummary{}, ErrDirectThreadNotFound
	}
	return *summary, nil
}

func (a directMessageAccess) unreadForStudent(studentID string) (int, error) {
	var count int
	err := a.db.QueryRowContext(context.Background(), a.rebind(`
		SELECT COALESCE(SUM(student_unread), 0) FROM direct_threads WHERE student_id = ?
	`), studentID).Scan(&count)
	return count, err
}

func (a directMessageAccess) unreadForAdmin() (int, error) {
	var count int
	err := a.db.QueryRowContext(context.Background(), `
		SELECT COUNT(*) FROM direct_threads WHERE admin_unread > 0
	`).Scan(&count)
	return count, err
}

// SQLiteStore bindings

func (s *SQLiteStore) CreateDirectThread(studentID, subject, senderID, body string, now time.Time) (DirectThreadSummary, DirectMessage, error) {
	return s.directMessages().createThread(studentID, subject, senderID, body, now)
}

func (s *SQLiteStore) AppendDirectMessage(threadID, senderID, senderRole, body string, now time.Time) (DirectThreadSummary, DirectMessage, error) {
	return s.directMessages().appendMessage(threadID, senderID, senderRole, body, now)
}

func (s *SQLiteStore) ListDirectThreadsForAdmin(status, studentID, query string, limit, offset int) ([]DirectThreadSummary, int, error) {
	return s.directMessages().listForAdmin(status, studentID, query, limit, offset)
}

func (s *SQLiteStore) ListDirectThreadsForStudent(studentID string, limit int) ([]DirectThreadSummary, error) {
	return s.directMessages().listForStudent(studentID, limit)
}

func (s *SQLiteStore) GetDirectThread(threadID string) (*DirectThreadSummary, []DirectMessage, error) {
	return s.directMessages().getThread(threadID)
}

func (s *SQLiteStore) MarkDirectThreadRead(threadID, viewerRole string) error {
	return s.directMessages().markRead(threadID, viewerRole)
}

func (s *SQLiteStore) SetDirectThreadStatus(threadID, status string, now time.Time) (DirectThreadSummary, error) {
	return s.directMessages().setStatus(threadID, status, now)
}

func (s *SQLiteStore) DirectMessageUnreadCount(studentID string) (int, error) {
	return s.directMessages().unreadForStudent(studentID)
}

func (s *SQLiteStore) AdminDirectMessageUnreadCount() (int, error) {
	return s.directMessages().unreadForAdmin()
}

// PostgresStore bindings

func (s *PostgresStore) CreateDirectThread(studentID, subject, senderID, body string, now time.Time) (DirectThreadSummary, DirectMessage, error) {
	return s.directMessages().createThread(studentID, subject, senderID, body, now)
}

func (s *PostgresStore) AppendDirectMessage(threadID, senderID, senderRole, body string, now time.Time) (DirectThreadSummary, DirectMessage, error) {
	return s.directMessages().appendMessage(threadID, senderID, senderRole, body, now)
}

func (s *PostgresStore) ListDirectThreadsForAdmin(status, studentID, query string, limit, offset int) ([]DirectThreadSummary, int, error) {
	return s.directMessages().listForAdmin(status, studentID, query, limit, offset)
}

func (s *PostgresStore) ListDirectThreadsForStudent(studentID string, limit int) ([]DirectThreadSummary, error) {
	return s.directMessages().listForStudent(studentID, limit)
}

func (s *PostgresStore) GetDirectThread(threadID string) (*DirectThreadSummary, []DirectMessage, error) {
	return s.directMessages().getThread(threadID)
}

func (s *PostgresStore) MarkDirectThreadRead(threadID, viewerRole string) error {
	return s.directMessages().markRead(threadID, viewerRole)
}

func (s *PostgresStore) SetDirectThreadStatus(threadID, status string, now time.Time) (DirectThreadSummary, error) {
	return s.directMessages().setStatus(threadID, status, now)
}

func (s *PostgresStore) DirectMessageUnreadCount(studentID string) (int, error) {
	return s.directMessages().unreadForStudent(studentID)
}

func (s *PostgresStore) AdminDirectMessageUnreadCount() (int, error) {
	return s.directMessages().unreadForAdmin()
}
