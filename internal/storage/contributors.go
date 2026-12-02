package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ContributorRecord is one approved Mathua contributor.
//
// GitHubID is the immutable numeric account id returned by GitHub. The username
// is display data and may change; it is never the identity key. StudentID is a
// link, not a foreign key, because deleting a Mathua account must detach the
// record for audit instead of deleting the evidence that the person contributed.
type ContributorRecord struct {
	ID               string
	GithubID         string
	GithubUsername   string
	StudentID        string
	Status           string
	ApprovedAt       time.Time
	ApprovedBy       string
	ApprovalSource   string
	ApprovalReason   string
	RevokedAt        time.Time
	RevokedBy        string
	RevocationReason string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// ContributorAuditRecord is one administrative action on a contributor. Detail
// is a short machine-readable note, never a token or a private profile dump.
type ContributorAuditRecord struct {
	ID            int64
	ContributorID string
	Action        string
	Actor         string
	Reason        string
	Detail        string
	CreatedAt     time.Time
}

// ContributorStore is the contributor registry and its audit trail. It is a
// separate interface, like EntitlementStore, so a repository that cannot answer
// contributor questions degrades to "not a contributor" rather than failing to
// compile or accidentally granting access.
type ContributorStore interface {
	// ApproveContributor creates or re-approves the record for a GitHub id.
	// It never links a record to a different account automatically.
	ApproveContributor(record ContributorRecord, actor, reason string) (ContributorRecord, error)
	GetContributor(id string) (*ContributorRecord, error)
	GetContributorByGithubID(githubID string) (*ContributorRecord, error)
	// GetApprovedContributorByStudent returns nil unless the learner is linked
	// to an approved record. Revoked records do not grant access.
	GetApprovedContributorByStudent(studentID string) (*ContributorRecord, error)
	ListContributors(query, status string, limit, offset int) ([]ContributorRecord, int, error)
	RevokeContributor(id, actor, reason string) (ContributorRecord, error)
	RestoreContributor(id, actor, reason string) (ContributorRecord, error)
	// LinkContributor is called after a verified GitHub login. It links only an
	// empty slot or refreshes the username of the same learner. A record linked
	// to another learner is never transferred.
	LinkContributor(studentID, githubID, username string) (*ContributorRecord, error)
	ListContributorAudit(contributorID string, limit int) ([]ContributorAuditRecord, error)
}

var _ ContributorStore = (*SQLiteStore)(nil)
var _ ContributorStore = (*PostgresStore)(nil)

var (
	ErrContributorNotFound = errors.New("contributor not found")
	ErrContributorLinked   = errors.New("contributor is linked to another account")
	ErrContributorSelf     = errors.New("a contributor cannot approve or revoke their own record")
)

func (s *SQLiteStore) contributors() contributorAccess {
	return contributorAccess{db: s.db, rebind: func(q string) string { return q }}
}

func (s *PostgresStore) contributors() contributorAccess {
	return contributorAccess{db: s.db, rebind: rebindDollars}
}

type contributorAccess struct {
	db     *sql.DB
	rebind func(string) string
}

func normaliseGithubID(id string) string {
	id = strings.TrimSpace(id)
	for _, r := range id {
		if r < '0' || r > '9' {
			return ""
		}
	}
	return id
}

func normaliseContributorStatus(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "approved", "revoked":
		return strings.ToLower(strings.TrimSpace(s))
	default:
		return ""
	}
}

func (a contributorAccess) getBy(column, value string) (*ContributorRecord, error) {
	row := a.db.QueryRowContext(context.Background(), a.rebind(`
		SELECT id, github_id, github_username, student_id, status,
		       approved_at, approved_by, approval_source, approval_reason,
		       revoked_at, revoked_by, revocation_reason, created_at, updated_at
		FROM contributors WHERE `+column+` = ?
	`), value)
	return scanContributor(row)
}

func scanContributor(row *sql.Row) (*ContributorRecord, error) {
	var (
		out                                     ContributorRecord
		approvedAt, revokedAt, created, updated int64
	)
	err := row.Scan(
		&out.ID, &out.GithubID, &out.GithubUsername, &out.StudentID, &out.Status,
		&approvedAt, &out.ApprovedBy, &out.ApprovalSource, &out.ApprovalReason,
		&revokedAt, &out.RevokedBy, &out.RevocationReason, &created, &updated,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("contributor: read: %w", err)
	}
	out.ApprovedAt = timeFromNanos(approvedAt)
	out.RevokedAt = timeFromNanos(revokedAt)
	out.CreatedAt = timeFromNanos(created)
	out.UpdatedAt = timeFromNanos(updated)
	return &out, nil
}

func timeFromNanos(n int64) time.Time {
	if n == 0 {
		return time.Time{}
	}
	return time.Unix(0, n).UTC()
}

func (a contributorAccess) audit(id, action, actor, reason, detail string, at time.Time) error {
	if id == "" || action == "" {
		return nil
	}
	_, err := a.db.ExecContext(context.Background(), a.rebind(`
		INSERT INTO contributor_audit (contributor_id, action, actor, reason, detail, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`), id, action, actor, reason, detail, at.UnixNano())
	return err
}

// ApproveContributor creates or re-approves a record. The caller supplies the
// verified GitHub id; this method never trusts a username as identity.
func (a contributorAccess) approve(record ContributorRecord, actor, reason string) (ContributorRecord, error) {
	githubID := normaliseGithubID(record.GithubID)
	if githubID == "" {
		return ContributorRecord{}, fmt.Errorf("contributor: github_id must be numeric")
	}
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ContributorRecord{}, fmt.Errorf("contributor: actor is required")
	}
	reason = strings.TrimSpace(reason)
	now := time.Now().UTC()
	studentID := strings.TrimSpace(record.StudentID)
	username := strings.TrimSpace(record.GithubUsername)

	existing, err := a.getBy("github_id", githubID)
	if err != nil {
		return ContributorRecord{}, err
	}
	if existing != nil {
		if existing.StudentID != "" && studentID != "" && existing.StudentID != studentID {
			return ContributorRecord{}, ErrContributorLinked
		}
		if existing.StudentID != "" {
			studentID = existing.StudentID
		}
		if studentID != "" && studentID != existing.StudentID {
			other, err := a.getBy("student_id", studentID)
			if err != nil {
				return ContributorRecord{}, err
			}
			if other != nil && other.ID != existing.ID {
				return ContributorRecord{}, ErrContributorLinked
			}
		}
		if _, err := a.db.ExecContext(context.Background(), a.rebind(`
			UPDATE contributors
			SET github_username = ?, student_id = ?, status = 'approved',
			    approved_at = ?, approved_by = ?, approval_source = ?, approval_reason = ?,
			    revoked_at = 0, revoked_by = '', revocation_reason = '', updated_at = ?
			WHERE id = ?
		`), username, studentID, now.UnixNano(), actor, "admin", reason, now.UnixNano(), existing.ID); err != nil {
			return ContributorRecord{}, fmt.Errorf("contributor: approve: %w", err)
		}
		if err := a.audit(existing.ID, "approve", actor, reason, "restored or re-approved", now); err != nil {
			return ContributorRecord{}, err
		}
		return *a.mustGet(existing.ID), nil
	}
	if studentID != "" {
		other, err := a.getBy("student_id", studentID)
		if err != nil {
			return ContributorRecord{}, err
		}
		if other != nil {
			return ContributorRecord{}, ErrContributorLinked
		}
	}
	id := newUUID()
	if _, err := a.db.ExecContext(context.Background(), a.rebind(`
		INSERT INTO contributors
			(id, github_id, github_username, student_id, status, approved_at, approved_by,
			 approval_source, approval_reason, revoked_at, revoked_by, revocation_reason,
			 created_at, updated_at)
		VALUES (?, ?, ?, ?, 'approved', ?, ?, 'admin', ?, 0, '', '', ?, ?)
	`), id, githubID, username, studentID, now.UnixNano(), actor, reason, now.UnixNano(), now.UnixNano()); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return ContributorRecord{}, ErrContributorLinked
		}
		return ContributorRecord{}, fmt.Errorf("contributor: create: %w", err)
	}
	if err := a.audit(id, "approve", actor, reason, "created", now); err != nil {
		return ContributorRecord{}, err
	}
	return *a.mustGet(id), nil
}

func (a contributorAccess) mustGet(id string) *ContributorRecord {
	rec, err := a.getBy("id", id)
	if err != nil || rec == nil {
		return &ContributorRecord{ID: id}
	}
	return rec
}

func (a contributorAccess) setStatus(id, status, actor, reason string) (ContributorRecord, error) {
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ContributorRecord{}, fmt.Errorf("contributor: actor is required")
	}
	now := time.Now().UTC()
	rec, err := a.getBy("id", id)
	if err != nil {
		return ContributorRecord{}, err
	}
	if rec == nil {
		return ContributorRecord{}, ErrContributorNotFound
	}
	if status == "revoked" {
		if _, err := a.db.ExecContext(context.Background(), a.rebind(`
			UPDATE contributors
			SET status = 'revoked', revoked_at = ?, revoked_by = ?, revocation_reason = ?, updated_at = ?
			WHERE id = ?
		`), now.UnixNano(), actor, reason, now.UnixNano(), id); err != nil {
			return ContributorRecord{}, fmt.Errorf("contributor: revoke: %w", err)
		}
		if err := a.audit(id, "revoke", actor, reason, "", now); err != nil {
			return ContributorRecord{}, err
		}
	} else {
		if _, err := a.db.ExecContext(context.Background(), a.rebind(`
			UPDATE contributors
			SET status = 'approved', revoked_at = 0, revoked_by = '', revocation_reason = '',
			    approved_at = ?, approved_by = ?, approval_source = 'admin', updated_at = ?
			WHERE id = ?
		`), now.UnixNano(), actor, now.UnixNano(), id); err != nil {
			return ContributorRecord{}, fmt.Errorf("contributor: restore: %w", err)
		}
		if err := a.audit(id, "restore", actor, reason, "", now); err != nil {
			return ContributorRecord{}, err
		}
	}
	return *a.mustGet(id), nil
}

func (a contributorAccess) link(studentID, githubID, username string) (*ContributorRecord, error) {
	studentID = strings.TrimSpace(studentID)
	githubID = normaliseGithubID(githubID)
	username = strings.TrimSpace(username)
	if studentID == "" || githubID == "" {
		return nil, nil
	}
	rec, err := a.getBy("github_id", githubID)
	if err != nil || rec == nil {
		return rec, err
	}
	if rec.Status != "approved" {
		return rec, nil
	}
	now := time.Now().UTC()
	switch {
	case rec.StudentID == "":
		if other, err := a.getBy("student_id", studentID); err != nil {
			return nil, err
		} else if other != nil && other.ID != rec.ID {
			if err := a.audit(rec.ID, "link_conflict", "github_oauth", "student already has a contributor record", "conflict", now); err != nil {
				return nil, err
			}
			return rec, ErrContributorLinked
		}
		if _, err := a.db.ExecContext(context.Background(), a.rebind(`
			UPDATE contributors SET student_id = ?, github_username = ?, updated_at = ? WHERE id = ?
		`), studentID, username, now.UnixNano(), rec.ID); err != nil {
			return nil, fmt.Errorf("contributor: link: %w", err)
		}
		if err := a.audit(rec.ID, "link", "github_oauth", "verified GitHub login", "linked", now); err != nil {
			return nil, err
		}
	case rec.StudentID != studentID:
		if err := a.audit(rec.ID, "link_conflict", "github_oauth", "record already linked to another account", "refused", now); err != nil {
			return nil, err
		}
		return rec, ErrContributorLinked
	default:
		if rec.GithubUsername != username {
			if _, err := a.db.ExecContext(context.Background(), a.rebind(`
				UPDATE contributors SET github_username = ?, updated_at = ? WHERE id = ?
			`), username, now.UnixNano(), rec.ID); err != nil {
				return nil, fmt.Errorf("contributor: username: %w", err)
			}
			if err := a.audit(rec.ID, "username_change", "github_oauth", "GitHub username changed", username, now); err != nil {
				return nil, err
			}
		}
	}
	return a.getBy("id", rec.ID)
}

func (a contributorAccess) list(query, status string, limit, offset int) ([]ContributorRecord, int, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	where := []string{"1=1"}
	args := []any{}
	query = strings.TrimSpace(query)
	if query != "" {
		where = append(where, "(github_id LIKE ? OR github_username LIKE ? OR student_id LIKE ? OR id LIKE ?)")
		like := "%" + query + "%"
		args = append(args, like, like, like, like)
	}
	status = strings.ToLower(strings.TrimSpace(status))
	if status == "approved" || status == "revoked" {
		where = append(where, "status = ?")
		args = append(args, status)
	}
	clause := strings.Join(where, " AND ")
	var total int
	if err := a.db.QueryRowContext(context.Background(), a.rebind(`SELECT COUNT(*) FROM contributors WHERE `+clause), args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("contributor: count: %w", err)
	}
	args = append(args, limit, offset)
	rows, err := a.db.QueryContext(context.Background(), a.rebind(`
		SELECT id, github_id, github_username, student_id, status,
		       approved_at, approved_by, approval_source, approval_reason,
		       revoked_at, revoked_by, revocation_reason, created_at, updated_at
		FROM contributors WHERE `+clause+` ORDER BY updated_at DESC, id LIMIT ? OFFSET ?
	`), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("contributor: list: %w", err)
	}
	defer rows.Close()
	var out []ContributorRecord
	for rows.Next() {
		var (
			rec                                     ContributorRecord
			approvedAt, revokedAt, created, updated int64
		)
		if err := rows.Scan(&rec.ID, &rec.GithubID, &rec.GithubUsername, &rec.StudentID, &rec.Status,
			&approvedAt, &rec.ApprovedBy, &rec.ApprovalSource, &rec.ApprovalReason,
			&revokedAt, &rec.RevokedBy, &rec.RevocationReason, &created, &updated); err != nil {
			return nil, 0, fmt.Errorf("contributor: scan: %w", err)
		}
		rec.ApprovedAt = timeFromNanos(approvedAt)
		rec.RevokedAt = timeFromNanos(revokedAt)
		rec.CreatedAt = timeFromNanos(created)
		rec.UpdatedAt = timeFromNanos(updated)
		out = append(out, rec)
	}
	return out, total, rows.Err()
}

func (a contributorAccess) auditList(contributorID string, limit int) ([]ContributorAuditRecord, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := a.db.QueryContext(context.Background(), a.rebind(`
		SELECT id, contributor_id, action, actor, reason, detail, created_at
		FROM contributor_audit WHERE contributor_id = ? ORDER BY created_at DESC, id DESC LIMIT ?
	`), contributorID, limit)
	if err != nil {
		return nil, fmt.Errorf("contributor audit: list: %w", err)
	}
	defer rows.Close()
	var out []ContributorAuditRecord
	for rows.Next() {
		var (
			rec       ContributorAuditRecord
			createdAt int64
		)
		if err := rows.Scan(&rec.ID, &rec.ContributorID, &rec.Action, &rec.Actor, &rec.Reason, &rec.Detail, &createdAt); err != nil {
			return nil, fmt.Errorf("contributor audit: scan: %w", err)
		}
		rec.CreatedAt = timeFromNanos(createdAt)
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) ApproveContributor(record ContributorRecord, actor, reason string) (ContributorRecord, error) {
	return s.contributors().approve(record, actor, reason)
}
func (s *SQLiteStore) GetContributor(id string) (*ContributorRecord, error) {
	return s.contributors().getBy("id", id)
}
func (s *SQLiteStore) GetContributorByGithubID(githubID string) (*ContributorRecord, error) {
	return s.contributors().getBy("github_id", normaliseGithubID(githubID))
}
func (s *SQLiteStore) GetApprovedContributorByStudent(studentID string) (*ContributorRecord, error) {
	rec, err := s.contributors().getBy("student_id", studentID)
	if err != nil || rec == nil || rec.Status != "approved" {
		return nil, err
	}
	return rec, nil
}
func (s *SQLiteStore) ListContributors(query, status string, limit, offset int) ([]ContributorRecord, int, error) {
	return s.contributors().list(query, status, limit, offset)
}
func (s *SQLiteStore) RevokeContributor(id, actor, reason string) (ContributorRecord, error) {
	return s.contributors().setStatus(id, "revoked", actor, reason)
}
func (s *SQLiteStore) RestoreContributor(id, actor, reason string) (ContributorRecord, error) {
	return s.contributors().setStatus(id, "approved", actor, reason)
}
func (s *SQLiteStore) LinkContributor(studentID, githubID, username string) (*ContributorRecord, error) {
	return s.contributors().link(studentID, githubID, username)
}
func (s *SQLiteStore) ListContributorAudit(contributorID string, limit int) ([]ContributorAuditRecord, error) {
	return s.contributors().auditList(contributorID, limit)
}

func (s *PostgresStore) ApproveContributor(record ContributorRecord, actor, reason string) (ContributorRecord, error) {
	return s.contributors().approve(record, actor, reason)
}
func (s *PostgresStore) GetContributor(id string) (*ContributorRecord, error) {
	return s.contributors().getBy("id", id)
}
func (s *PostgresStore) GetContributorByGithubID(githubID string) (*ContributorRecord, error) {
	return s.contributors().getBy("github_id", normaliseGithubID(githubID))
}
func (s *PostgresStore) GetApprovedContributorByStudent(studentID string) (*ContributorRecord, error) {
	rec, err := s.contributors().getBy("student_id", studentID)
	if err != nil || rec == nil || rec.Status != "approved" {
		return nil, err
	}
	return rec, nil
}
func (s *PostgresStore) ListContributors(query, status string, limit, offset int) ([]ContributorRecord, int, error) {
	return s.contributors().list(query, status, limit, offset)
}
func (s *PostgresStore) RevokeContributor(id, actor, reason string) (ContributorRecord, error) {
	return s.contributors().setStatus(id, "revoked", actor, reason)
}
func (s *PostgresStore) RestoreContributor(id, actor, reason string) (ContributorRecord, error) {
	return s.contributors().setStatus(id, "approved", actor, reason)
}
func (s *PostgresStore) LinkContributor(studentID, githubID, username string) (*ContributorRecord, error) {
	return s.contributors().link(studentID, githubID, username)
}
func (s *PostgresStore) ListContributorAudit(contributorID string, limit int) ([]ContributorAuditRecord, error) {
	return s.contributors().auditList(contributorID, limit)
}
