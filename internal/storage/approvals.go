package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/chuma-beep/mathua/internal/approvals"
)

// approvalAccess is the SQL half of approvals.Store. Every statement filters by
// student id as well as proposal id, so a stale id cannot address another
// learner's proposal.
type approvalAccess struct {
	db     *sql.DB
	rebind func(string) string
}

// Approvals exposes the approved-write store for the concrete stores.
func (s *SQLiteStore) Approvals() approvals.Store {
	return approvalAccess{db: s.db, rebind: rebindQuestion}
}

// Approvals exposes the approved-write store for the concrete stores.
func (s *PostgresStore) Approvals() approvals.Store {
	return approvalAccess{db: s.db, rebind: rebindDollars}
}

func (a approvalAccess) Create(ctx context.Context, proposal approvals.Proposal) error {
	if proposal.ID == "" || proposal.StudentID == "" || proposal.Kind == "" ||
		proposal.TargetType == "" || proposal.TargetID == "" || proposal.Summary == "" ||
		proposal.Status == "" || proposal.ProposedBy == "" {
		return fmt.Errorf("approval: incomplete proposal")
	}
	changes, err := json.Marshal(proposal.Changes)
	if err != nil {
		return fmt.Errorf("approval: encode changes: %w", err)
	}
	payload := proposal.Payload
	if payload == nil {
		payload = []byte{}
	}
	created := proposal.CreatedAt
	if created.IsZero() {
		created = time.Now().UTC()
	}
	expires := proposal.ExpiresAt
	if expires.IsZero() {
		expires = created.Add(approvals.DefaultTTL)
	}
	_, err = a.db.ExecContext(ctx, a.rebind(`
		INSERT INTO integration_approvals
			(id, student_id, kind, target_type, target_id, summary, changes_json,
			 payload, status, proposed_by, created_at, expires_at, decided_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`), proposal.ID, proposal.StudentID, string(proposal.Kind), proposal.TargetType, proposal.TargetID,
		proposal.Summary, string(changes), payload, string(proposal.Status), proposal.ProposedBy,
		created.UnixNano(), expires.UnixNano(), nanoOrZero(proposal.DecidedAt))
	if err != nil {
		return fmt.Errorf("approval: create: %w", err)
	}
	return nil
}

func (a approvalAccess) Get(ctx context.Context, studentID, id string) (*approvals.Proposal, error) {
	if studentID == "" || id == "" {
		return nil, approvals.ErrNotFound
	}
	row := a.db.QueryRowContext(ctx, a.rebind(`
		SELECT id, student_id, kind, target_type, target_id, summary, changes_json,
		       payload, status, proposed_by, created_at, expires_at, decided_at
		FROM integration_approvals
		WHERE id = ? AND student_id = ?
	`), id, studentID)
	proposal, err := scanApproval(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, approvals.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("approval: get: %w", err)
	}
	return proposal, nil
}

// Update rewrites the mutable columns only. The target, summary and payload are
// fixed at propose time, so an approval cannot quietly change what it approves.
func (a approvalAccess) Update(ctx context.Context, proposal approvals.Proposal) error {
	if proposal.ID == "" || proposal.StudentID == "" {
		return fmt.Errorf("approval: update needs an id and an owner")
	}
	res, err := a.db.ExecContext(ctx, a.rebind(`
		UPDATE integration_approvals
		SET status = ?, expires_at = ?, decided_at = ?
		WHERE id = ? AND student_id = ?
	`), string(proposal.Status), proposal.ExpiresAt.UnixNano(), nanoOrZero(proposal.DecidedAt),
		proposal.ID, proposal.StudentID)
	if err != nil {
		return fmt.Errorf("approval: update: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("approval: update rows: %w", err)
	}
	if n == 0 {
		return approvals.ErrNotFound
	}
	return nil
}

func (a approvalAccess) List(ctx context.Context, studentID string, limit int) ([]approvals.Proposal, error) {
	if studentID == "" {
		return nil, fmt.Errorf("approval: student is required")
	}
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	rows, err := a.db.QueryContext(ctx, a.rebind(`
		SELECT id, student_id, kind, target_type, target_id, summary, changes_json,
		       payload, status, proposed_by, created_at, expires_at, decided_at
		FROM integration_approvals
		WHERE student_id = ?
		ORDER BY created_at DESC, id DESC
		LIMIT ?
	`), studentID, limit)
	if err != nil {
		return nil, fmt.Errorf("approval: list: %w", err)
	}
	defer rows.Close()
	var out []approvals.Proposal
	for rows.Next() {
		proposal, err := scanApproval(rows)
		if err != nil {
			return nil, fmt.Errorf("approval: list scan: %w", err)
		}
		out = append(out, *proposal)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("approval: list rows: %w", err)
	}
	return out, nil
}

type approvalRowScanner interface {
	Scan(dest ...any) error
}

func scanApproval(row approvalRowScanner) (*approvals.Proposal, error) {
	var (
		proposal  approvals.Proposal
		kind      string
		status    string
		changes   string
		payload   []byte
		created   int64
		expires   int64
		decidedAt int64
	)
	if err := row.Scan(&proposal.ID, &proposal.StudentID, &kind, &proposal.TargetType, &proposal.TargetID,
		&proposal.Summary, &changes, &payload, &status, &proposal.ProposedBy,
		&created, &expires, &decidedAt); err != nil {
		return nil, err
	}
	proposal.Kind = approvals.Kind(kind)
	proposal.Status = approvals.Status(status)
	if changes != "" {
		if err := json.Unmarshal([]byte(changes), &proposal.Changes); err != nil {
			return nil, fmt.Errorf("approval: decode changes: %w", err)
		}
	}
	proposal.Payload = append([]byte(nil), payload...)
	proposal.CreatedAt = timeFromNano(created)
	proposal.ExpiresAt = timeFromNano(expires)
	proposal.DecidedAt = timeFromNano(decidedAt)
	return &proposal, nil
}

// nanoOrZero keeps a zero time representable in an INTEGER column without
// pretending it is 1970.
func nanoOrZero(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixNano()
}
