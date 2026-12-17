package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ContributorRecord is one approved Mathua contributor or supporter.
//
// A record is keyed by immutable numeric GitHub account id, verified email or
// both. The username is display data and may change; it is never an identity
// key. StudentID is a link, not a foreign key, because deleting a Mathua
// account must detach the record for audit instead of deleting the evidence
// that the person contributed.
type ContributorRecord struct {
	ID               string
	GithubID         string
	GithubUsername   string
	Email            string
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
	// ApproveContributor creates or re-approves the record for a GitHub id,
	// verified email or both. It never links a record to a different account
	// automatically.
	ApproveContributor(record ContributorRecord, actor, reason string) (ContributorRecord, error)
	GetContributor(id string) (*ContributorRecord, error)
	GetContributorByGithubID(githubID string) (*ContributorRecord, error)
	GetContributorByEmail(email string) (*ContributorRecord, error)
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
	// LinkContributorByEmail is called after a verified OAuth or verified email
	// check. It links only an empty approved slot and never transfers a record
	// linked to another learner.
	LinkContributorByEmail(studentID, email, source string) (*ContributorRecord, error)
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

func normaliseContributorEmail(email string) string {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || strings.ContainsAny(email, " \t\r\n") {
		return ""
	}
	at := strings.IndexByte(email, '@')
	if at <= 0 || at != strings.LastIndexByte(email, '@') {
		return ""
	}
	domain := email[at+1:]
	dot := strings.IndexByte(domain, '.')
	if dot <= 0 || dot == len(domain)-1 || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return ""
	}
	return email
}

func migrateContributorsEmailSQLite(db *sql.DB) error {
	var ddl string
	err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'contributors'`).Scan(&ddl)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	lowerDDL := strings.ToLower(ddl)
	hasInlineGithubUnique := false
	for _, line := range strings.Split(lowerDDL, "\n") {
		if strings.Contains(line, "github_id") && strings.Contains(line, "unique") {
			hasInlineGithubUnique = true
			break
		}
	}
	if !hasInlineGithubUnique {
		return nil
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmts := []string{
		`CREATE TABLE contributors_new (
			id                TEXT PRIMARY KEY,
			github_id         TEXT NOT NULL DEFAULT '',
			github_username   TEXT NOT NULL DEFAULT '',
			email             TEXT NOT NULL DEFAULT '',
			student_id        TEXT NOT NULL DEFAULT '',
			status            TEXT NOT NULL DEFAULT 'approved',
			approved_at       INTEGER NOT NULL DEFAULT 0,
			approved_by       TEXT NOT NULL DEFAULT '',
			approval_source   TEXT NOT NULL DEFAULT '',
			approval_reason   TEXT NOT NULL DEFAULT '',
			revoked_at        INTEGER NOT NULL DEFAULT 0,
			revoked_by        TEXT NOT NULL DEFAULT '',
			revocation_reason TEXT NOT NULL DEFAULT '',
			created_at        INTEGER NOT NULL,
			updated_at        INTEGER NOT NULL
		)`,
		`INSERT INTO contributors_new
			(id, github_id, github_username, email, student_id, status,
			 approved_at, approved_by, approval_source, approval_reason,
			 revoked_at, revoked_by, revocation_reason, created_at, updated_at)
		 SELECT id, github_id, github_username, email, student_id, status,
			 approved_at, approved_by, approval_source, approval_reason,
			 revoked_at, revoked_by, revocation_reason, created_at, updated_at
		 FROM contributors`,
		`DROP TABLE contributors`,
		`ALTER TABLE contributors_new RENAME TO contributors`,
		`CREATE INDEX IF NOT EXISTS idx_contributors_student ON contributors(student_id)`,
		`CREATE INDEX IF NOT EXISTS idx_contributors_status ON contributors(status)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_contributors_github_id_unique ON contributors(github_id) WHERE github_id != ''`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_contributors_email_unique ON contributors(email) WHERE email != ''`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_contributors_student_unique ON contributors(student_id) WHERE student_id != ''`,
	}
	for _, stmt := range stmts {
		if _, err := tx.Exec(stmt); err != nil {
			return fmt.Errorf("contributor: migrate sqlite table: %w", err)
		}
	}
	return tx.Commit()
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
		SELECT id, github_id, github_username, email, student_id, status,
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
		&out.ID, &out.GithubID, &out.GithubUsername, &out.Email, &out.StudentID, &out.Status,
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

// ApproveContributor creates or re-approves a record. The caller supplies a
// verified GitHub numeric id, a verified email address or both; this method
// never trusts a username as identity.
func (a contributorAccess) approve(record ContributorRecord, actor, reason string) (ContributorRecord, error) {
	rawGithub := strings.TrimSpace(record.GithubID)
	githubID := ""
	if rawGithub != "" {
		githubID = normaliseGithubID(rawGithub)
		if githubID == "" {
			return ContributorRecord{}, fmt.Errorf("contributor: github_id must be numeric")
		}
	}
	rawEmail := strings.TrimSpace(record.Email)
	email := ""
	if rawEmail != "" {
		email = normaliseContributorEmail(rawEmail)
		if email == "" {
			return ContributorRecord{}, fmt.Errorf("contributor: email is invalid")
		}
	}
	studentID := strings.TrimSpace(record.StudentID)
	if githubID == "" && email == "" && studentID == "" {
		return ContributorRecord{}, fmt.Errorf("contributor: github_id, email or student_id is required")
	}
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ContributorRecord{}, fmt.Errorf("contributor: actor is required")
	}
	reason = strings.TrimSpace(reason)
	now := time.Now().UTC()
	username := strings.TrimSpace(record.GithubUsername)

	var byGithub, byEmail, byStudent *ContributorRecord
	var err error
	if githubID != "" {
		byGithub, err = a.getBy("github_id", githubID)
		if err != nil {
			return ContributorRecord{}, err
		}
	}
	if email != "" {
		byEmail, err = a.getBy("email", email)
		if err != nil {
			return ContributorRecord{}, err
		}
	}
	if studentID != "" {
		byStudent, err = a.getBy("student_id", studentID)
		if err != nil {
			return ContributorRecord{}, err
		}
	}
	if byGithub != nil && byEmail != nil && byGithub.ID != byEmail.ID {
		return ContributorRecord{}, ErrContributorLinked
	}
	if byGithub != nil && byStudent != nil && byGithub.ID != byStudent.ID {
		return ContributorRecord{}, ErrContributorLinked
	}
	if byEmail != nil && byStudent != nil && byEmail.ID != byStudent.ID {
		return ContributorRecord{}, ErrContributorLinked
	}
	existing := byGithub
	if existing == nil {
		existing = byEmail
	}
	if existing == nil {
		existing = byStudent
	}
	if existing != nil {
		if existing.GithubID != "" && githubID != "" && existing.GithubID != githubID {
			return ContributorRecord{}, ErrContributorLinked
		}
		if githubID == "" {
			githubID = existing.GithubID
		}
		if username == "" {
			username = existing.GithubUsername
		}
		if email == "" {
			email = existing.Email
		}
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
			SET github_id = ?, github_username = ?, email = ?, student_id = ?, status = 'approved',
			    approved_at = ?, approved_by = ?, approval_source = ?, approval_reason = ?,
			    revoked_at = 0, revoked_by = '', revocation_reason = '', updated_at = ?
			WHERE id = ?
		`), githubID, username, email, studentID, now.UnixNano(), actor, "admin", reason, now.UnixNano(), existing.ID); err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "unique") {
				return ContributorRecord{}, ErrContributorLinked
			}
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
			(id, github_id, github_username, email, student_id, status, approved_at, approved_by,
			 approval_source, approval_reason, revoked_at, revoked_by, revocation_reason,
			 created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, 'approved', ?, ?, 'admin', ?, 0, '', '', ?, ?)
	`), id, githubID, username, email, studentID, now.UnixNano(), actor, reason, now.UnixNano(), now.UnixNano()); err != nil {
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

func (a contributorAccess) linkByEmail(studentID, email, source string) (*ContributorRecord, error) {
	studentID = strings.TrimSpace(studentID)
	email = normaliseContributorEmail(email)
	source = strings.TrimSpace(source)
	if source == "" {
		source = "verified_email"
	}
	if studentID == "" || email == "" {
		return nil, nil
	}
	rec, err := a.getBy("email", email)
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
			if err := a.audit(rec.ID, "link_conflict", source, "student already has a contributor record", "conflict", now); err != nil {
				return nil, err
			}
			return rec, ErrContributorLinked
		}
		if _, err := a.db.ExecContext(context.Background(), a.rebind(`
			UPDATE contributors SET student_id = ?, updated_at = ? WHERE id = ?
		`), studentID, now.UnixNano(), rec.ID); err != nil {
			return nil, fmt.Errorf("contributor: link email: %w", err)
		}
		if err := a.audit(rec.ID, "link", source, "verified email login", "linked", now); err != nil {
			return nil, err
		}
	case rec.StudentID != studentID:
		if err := a.audit(rec.ID, "link_conflict", source, "record already linked to another account", "refused", now); err != nil {
			return nil, err
		}
		return rec, ErrContributorLinked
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
		where = append(where, "(github_id LIKE ? OR github_username LIKE ? OR email LIKE ? OR student_id LIKE ? OR id LIKE ?)")
		like := "%" + query + "%"
		args = append(args, like, like, like, like, like)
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
		SELECT id, github_id, github_username, email, student_id, status,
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
		if err := rows.Scan(&rec.ID, &rec.GithubID, &rec.GithubUsername, &rec.Email, &rec.StudentID, &rec.Status,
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
func (s *SQLiteStore) GetContributorByEmail(email string) (*ContributorRecord, error) {
	norm := normaliseContributorEmail(email)
	if norm == "" {
		return nil, nil
	}
	return s.contributors().getBy("email", norm)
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
func (s *SQLiteStore) LinkContributorByEmail(studentID, email, source string) (*ContributorRecord, error) {
	return s.contributors().linkByEmail(studentID, email, source)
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
func (s *PostgresStore) GetContributorByEmail(email string) (*ContributorRecord, error) {
	norm := normaliseContributorEmail(email)
	if norm == "" {
		return nil, nil
	}
	return s.contributors().getBy("email", norm)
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
func (s *PostgresStore) LinkContributorByEmail(studentID, email, source string) (*ContributorRecord, error) {
	return s.contributors().linkByEmail(studentID, email, source)
}
func (s *PostgresStore) ListContributorAudit(contributorID string, limit int) ([]ContributorAuditRecord, error) {
	return s.contributors().auditList(contributorID, limit)
}
