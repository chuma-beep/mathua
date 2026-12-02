package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/chuma-beep/mathua/internal/documents"
)

// documentAccess is the SQL half of documents.Store. It stores the source
// identity, digest and extraction version; the bytes themselves live in a
// blobs.Store and never enter a column here.
type documentAccess struct {
	db       *sql.DB
	rebind   func(string) string
	postgres bool
}

// Documents exposes the imported-document store for the concrete stores.
func (s *SQLiteStore) Documents() documents.Store {
	return documentAccess{db: s.db, rebind: rebindQuestion}
}

// Documents exposes the imported-document store for the concrete stores.
func (s *PostgresStore) Documents() documents.Store {
	return documentAccess{db: s.db, rebind: rebindDollars, postgres: true}
}

const documentColumns = `id, student_id, provider, external_id, name, content_type,
	size_bytes, sha256, state, source_modified_at, extraction_version,
	revision, previous_id, superseded_by, created_at, updated_at`

// Create inserts a document, or returns the existing row when the same source
// bytes were already imported. When the same source has different bytes, the
// new row becomes the next revision and the previous row points at it, so a
// later sync leaves one current file and keeps the old bytes and their
// extraction versions as evidence. The work runs in one transaction with the
// current head held, so two imports of one source cannot both claim a revision.
func (a documentAccess) Create(ctx context.Context, document documents.Document) (documents.Document, bool, error) {
	if document.ID == "" || document.StudentID == "" || document.Provider == "" ||
		document.ExternalID == "" || document.SHA256 == "" {
		return documents.Document{}, false, fmt.Errorf("document: id, student, provider, source and digest are required")
	}
	now := time.Now().UTC()
	if document.CreatedAt.IsZero() {
		document.CreatedAt = now
	}
	if document.UpdatedAt.IsZero() {
		document.UpdatedAt = document.CreatedAt
	}
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return documents.Document{}, false, fmt.Errorf("document: begin: %w", err)
	}
	defer tx.Rollback()

	head, err := a.currentHead(ctx, tx, document.StudentID, document.Provider, document.ExternalID)
	if err != nil {
		return documents.Document{}, false, err
	}
	if head != nil && head.SHA256 == document.SHA256 {
		return *head, false, nil
	}
	document.Revision = 1
	document.PreviousID = ""
	if head != nil {
		document.Revision = head.Revision + 1
		document.PreviousID = head.ID
	}
	document.SupersededBy = ""

	res, err := tx.ExecContext(ctx, a.rebind(`
		INSERT INTO integration_documents
			(id, student_id, provider, external_id, name, content_type, size_bytes, sha256,
			 state, source_modified_at, extraction_version, revision, previous_id, superseded_by,
			 created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT DO NOTHING
	`), document.ID, document.StudentID, document.Provider, document.ExternalID, document.Name,
		document.ContentType, document.Size, document.SHA256, document.State,
		documentUnixOrZero(document.SourceModifiedAt), document.ExtractionVersion,
		document.Revision, document.PreviousID, document.SupersededBy,
		document.CreatedAt.UnixNano(), document.UpdatedAt.UnixNano())
	if err != nil {
		return documents.Document{}, false, fmt.Errorf("document: create: %w", err)
	}
	inserted, err := res.RowsAffected()
	if err != nil {
		return documents.Document{}, false, fmt.Errorf("document: create rows: %w", err)
	}
	if inserted != 1 {
		// The insert conflicted, either on the digest (a concurrent import of
		// the same bytes) or on the revision (a concurrent import of different
		// bytes). Re-read the head and report what actually exists.
		current, readErr := a.currentHead(ctx, tx, document.StudentID, document.Provider, document.ExternalID)
		if readErr != nil {
			return documents.Document{}, false, readErr
		}
		if current != nil && current.SHA256 == document.SHA256 {
			return *current, false, nil
		}
		return documents.Document{}, false, fmt.Errorf("document: another revision was written at the same time")
	}
	if head != nil {
		if _, err := tx.ExecContext(ctx, a.rebind(`
			UPDATE integration_documents SET superseded_by = ?
			WHERE student_id = ? AND id = ?
		`), document.ID, document.StudentID, head.ID); err != nil {
			return documents.Document{}, false, fmt.Errorf("document: supersede previous: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return documents.Document{}, false, fmt.Errorf("document: commit: %w", err)
	}
	return document, true, nil
}

// currentHead reads the newest revision of one source. On Postgres it locks the
// row for the rest of the transaction, which serialises two imports of the same
// source; SQLite serialises writers with the transaction's write lock.
func (a documentAccess) currentHead(ctx context.Context, tx *sql.Tx, studentID, provider, externalID string) (*documents.Document, error) {
	query := `
		SELECT ` + documentColumns + `
		FROM integration_documents
		WHERE student_id = ? AND provider = ? AND external_id = ?
		ORDER BY revision DESC
		LIMIT 1`
	if a.postgres {
		query += ` FOR UPDATE`
	}
	row := tx.QueryRowContext(ctx, a.rebind(query), studentID, provider, externalID)
	document, err := scanDocument(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("document: read head: %w", err)
	}
	return document, nil
}

// Get returns one document scoped to its owner. A foreign id reports not found,
// exactly like a missing one.
func (a documentAccess) Get(ctx context.Context, studentID, id string) (*documents.Document, error) {
	if studentID == "" || id == "" {
		return nil, documents.ErrInvalid
	}
	return a.getWhere(ctx, `student_id = ? AND id = ?`, studentID, id)
}

func (a documentAccess) getWhere(ctx context.Context, where string, args ...any) (*documents.Document, error) {
	row := a.db.QueryRowContext(ctx, a.rebind(`
		SELECT `+documentColumns+`
		FROM integration_documents
		WHERE `+where+`
	`), args...)
	document, err := scanDocument(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("document: read: %w", err)
	}
	return document, nil
}

// List returns the learner's current documents, newest first. Superseded
// revisions are history: they stay readable by id for the map that cites them,
// but the library shows one row per source file. The state filter belongs to the
// service.
func (a documentAccess) List(ctx context.Context, studentID string, limit int) ([]documents.Document, error) {
	if studentID == "" {
		return nil, documents.ErrInvalid
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := a.db.QueryContext(ctx, a.rebind(`
		SELECT `+documentColumns+`
		FROM integration_documents
		WHERE student_id = ? AND superseded_by = ''
		ORDER BY created_at DESC, id DESC
		LIMIT ?
	`), studentID, limit)
	if err != nil {
		return nil, fmt.Errorf("document: list: %w", err)
	}
	defer rows.Close()
	var out []documents.Document
	for rows.Next() {
		document, err := scanDocument(rows)
		if err != nil {
			return nil, fmt.Errorf("document: list scan: %w", err)
		}
		out = append(out, *document)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("document: list rows: %w", err)
	}
	return out, nil
}

// Update writes the mutable fields. Identity and digest are fixed at import:
// changing the digest would break the link between a record and its bytes.
func (a documentAccess) Update(ctx context.Context, document documents.Document) error {
	if document.ID == "" || document.StudentID == "" {
		return documents.ErrInvalid
	}
	if document.UpdatedAt.IsZero() {
		document.UpdatedAt = time.Now().UTC()
	}
	res, err := a.db.ExecContext(ctx, a.rebind(`
		UPDATE integration_documents
		SET name = ?, content_type = ?, state = ?, source_modified_at = ?,
		    extraction_version = ?, updated_at = ?
		WHERE student_id = ? AND id = ?
	`), document.Name, document.ContentType, document.State,
		documentUnixOrZero(document.SourceModifiedAt), document.ExtractionVersion,
		document.UpdatedAt.UnixNano(), document.StudentID, document.ID)
	if err != nil {
		return fmt.Errorf("document: update: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("document: update rows: %w", err)
	}
	if n == 0 {
		return documents.ErrNotFound
	}
	return nil
}

// Delete removes one row for its owner. The bytes are the caller's business:
// the service deletes both blob states after this returns.
func (a documentAccess) Delete(ctx context.Context, studentID, id string) error {
	if studentID == "" || id == "" {
		return documents.ErrInvalid
	}
	if _, err := a.db.ExecContext(ctx, a.rebind(`
		DELETE FROM integration_documents WHERE student_id = ? AND id = ?
	`), studentID, id); err != nil {
		return fmt.Errorf("document: delete: %w", err)
	}
	return nil
}

// DeleteSource removes every revision of one source file for its owner and
// returns the removed ids. A learner who deletes a file expects its bytes gone,
// not hidden behind a superseded row.
func (a documentAccess) DeleteSource(ctx context.Context, studentID, provider, externalID string) ([]string, error) {
	if studentID == "" || provider == "" || externalID == "" {
		return nil, documents.ErrInvalid
	}
	rows, err := a.db.QueryContext(ctx, a.rebind(`
		SELECT id FROM integration_documents
		WHERE student_id = ? AND provider = ? AND external_id = ?
	`), studentID, provider, externalID)
	if err != nil {
		return nil, fmt.Errorf("document: list source: %w", err)
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, fmt.Errorf("document: list source scan: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("document: list source rows: %w", err)
	}
	rows.Close()
	if len(ids) == 0 {
		return nil, documents.ErrNotFound
	}
	if _, err := a.db.ExecContext(ctx, a.rebind(`
		DELETE FROM integration_documents
		WHERE student_id = ? AND provider = ? AND external_id = ?
	`), studentID, provider, externalID); err != nil {
		return nil, fmt.Errorf("document: delete source: %w", err)
	}
	return ids, nil
}

type documentRowScanner interface {
	Scan(dest ...any) error
}

func scanDocument(row documentRowScanner) (*documents.Document, error) {
	var document documents.Document
	var sourceModified, created, updated int64
	if err := row.Scan(&document.ID, &document.StudentID, &document.Provider, &document.ExternalID,
		&document.Name, &document.ContentType, &document.Size, &document.SHA256, &document.State,
		&sourceModified, &document.ExtractionVersion, &document.Revision, &document.PreviousID,
		&document.SupersededBy, &created, &updated); err != nil {
		return nil, err
	}
	document.SourceModifiedAt = timeFromNano(sourceModified)
	document.CreatedAt = timeFromNano(created)
	document.UpdatedAt = timeFromNano(updated)
	return &document, nil
}

func documentUnixOrZero(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixNano()
}
