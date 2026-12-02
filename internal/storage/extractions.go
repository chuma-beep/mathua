package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/chuma-beep/mathua/internal/extract"
	"github.com/chuma-beep/mathua/internal/extractions"
)

// extractionAccess is the SQL half of extractions.Store. Insert is the only
// write path, and it never updates an existing version.
type extractionAccess struct {
	db     *sql.DB
	rebind func(string) string
}

// Extractions exposes the versioned extraction store for the concrete stores.
func (s *SQLiteStore) Extractions() extractions.Store {
	return extractionAccess{db: s.db, rebind: rebindQuestion}
}

// Extractions exposes the versioned extraction store for the concrete stores.
func (s *PostgresStore) Extractions() extractions.Store {
	return extractionAccess{db: s.db, rebind: rebindDollars}
}

const extractionColumns = `id, student_id, document_id, version, algorithm, content_type,
	page_count, sha256, created_at`

func (a extractionAccess) Insert(ctx context.Context, extraction extractions.Extraction, pages []extract.Page) (extractions.Extraction, bool, error) {
	if err := extractions.Validate(extraction, pages); err != nil {
		return extractions.Extraction{}, false, err
	}
	if extraction.CreatedAt.IsZero() {
		extraction.CreatedAt = time.Now().UTC()
	}
	extraction.PageCount = len(pages)

	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return extractions.Extraction{}, false, fmt.Errorf("extraction: begin: %w", err)
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, a.rebind(`
		INSERT INTO integration_extractions
			(id, student_id, document_id, version, algorithm, content_type, page_count, sha256, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT DO NOTHING
	`), extraction.ID, extraction.StudentID, extraction.DocumentID, extraction.Version,
		extraction.Algorithm, extraction.ContentType, extraction.PageCount, extraction.SHA256,
		extraction.CreatedAt.UnixNano())
	if err != nil {
		return extractions.Extraction{}, false, fmt.Errorf("extraction: insert: %w", err)
	}
	inserted, err := res.RowsAffected()
	if err != nil {
		return extractions.Extraction{}, false, fmt.Errorf("extraction: insert rows: %w", err)
	}
	if inserted == 0 {
		// The version already exists. Return it rather than writing a second
		// row or overwriting the first: a version is immutable once recorded.
		existing, err := extractionByVersion(ctx, tx, a.rebind, extraction.StudentID, extraction.DocumentID, extraction.Version)
		if err != nil {
			return extractions.Extraction{}, false, err
		}
		if existing == nil {
			return extractions.Extraction{}, false, fmt.Errorf("extraction: version %d conflicted without a row", extraction.Version)
		}
		if err := tx.Commit(); err != nil {
			return extractions.Extraction{}, false, fmt.Errorf("extraction: commit: %w", err)
		}
		return *existing, false, nil
	}
	for _, page := range pages {
		if page.Ordinal <= 0 || page.SHA256 == "" {
			return extractions.Extraction{}, false, fmt.Errorf("%w: page %d is missing its ordinal or digest", extractions.ErrInvalid, page.Ordinal)
		}
		if _, err := tx.ExecContext(ctx, a.rebind(`
			INSERT INTO integration_extraction_pages
				(extraction_id, student_id, ordinal, page_number, heading, text, sha256)
			VALUES (?, ?, ?, ?, ?, ?, ?)
		`), extraction.ID, extraction.StudentID, page.Ordinal, page.Number, page.Heading,
			page.Text, page.SHA256); err != nil {
			return extractions.Extraction{}, false, fmt.Errorf("extraction: insert page %d: %w", page.Ordinal, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return extractions.Extraction{}, false, fmt.Errorf("extraction: commit: %w", err)
	}
	return extraction, true, nil
}

// Latest returns the highest version for one document, scoped to its owner.
func (a extractionAccess) Latest(ctx context.Context, studentID, documentID string) (*extractions.Result, error) {
	if studentID == "" || documentID == "" {
		return nil, extractions.ErrInvalid
	}
	row := a.db.QueryRowContext(ctx, a.rebind(`
		SELECT `+extractionColumns+`
		FROM integration_extractions
		WHERE student_id = ? AND document_id = ?
		ORDER BY version DESC
		LIMIT 1
	`), studentID, documentID)
	extraction, err := scanExtraction(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("extraction: latest: %w", err)
	}
	pages, err := a.pages(ctx, studentID, extraction.ID)
	if err != nil {
		return nil, err
	}
	return &extractions.Result{Extraction: *extraction, Pages: pages}, nil
}

// Get returns one version for one owner.
func (a extractionAccess) Get(ctx context.Context, studentID, documentID string, version int) (*extractions.Result, error) {
	if studentID == "" || documentID == "" || version <= 0 {
		return nil, extractions.ErrInvalid
	}
	row := a.db.QueryRowContext(ctx, a.rebind(`
		SELECT `+extractionColumns+`
		FROM integration_extractions
		WHERE student_id = ? AND document_id = ? AND version = ?
	`), studentID, documentID, version)
	extraction, err := scanExtraction(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("extraction: get: %w", err)
	}
	pages, err := a.pages(ctx, studentID, extraction.ID)
	if err != nil {
		return nil, err
	}
	return &extractions.Result{Extraction: *extraction, Pages: pages}, nil
}

// List returns the versions for one document, newest first, without pages.
func (a extractionAccess) List(ctx context.Context, studentID, documentID string) ([]extractions.Extraction, error) {
	if studentID == "" || documentID == "" {
		return nil, extractions.ErrInvalid
	}
	rows, err := a.db.QueryContext(ctx, a.rebind(`
		SELECT `+extractionColumns+`
		FROM integration_extractions
		WHERE student_id = ? AND document_id = ?
		ORDER BY version DESC
	`), studentID, documentID)
	if err != nil {
		return nil, fmt.Errorf("extraction: list: %w", err)
	}
	defer rows.Close()
	var out []extractions.Extraction
	for rows.Next() {
		extraction, err := scanExtraction(rows)
		if err != nil {
			return nil, fmt.Errorf("extraction: list scan: %w", err)
		}
		out = append(out, *extraction)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("extraction: list rows: %w", err)
	}
	return out, nil
}

func (a extractionAccess) pages(ctx context.Context, studentID, extractionID string) ([]extract.Page, error) {
	rows, err := a.db.QueryContext(ctx, a.rebind(`
		SELECT ordinal, page_number, heading, text, sha256
		FROM integration_extraction_pages
		WHERE student_id = ? AND extraction_id = ?
		ORDER BY ordinal
	`), studentID, extractionID)
	if err != nil {
		return nil, fmt.Errorf("extraction: pages: %w", err)
	}
	defer rows.Close()
	var out []extract.Page
	for rows.Next() {
		var page extract.Page
		if err := rows.Scan(&page.Ordinal, &page.Number, &page.Heading, &page.Text, &page.SHA256); err != nil {
			return nil, fmt.Errorf("extraction: page scan: %w", err)
		}
		out = append(out, page)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("extraction: page rows: %w", err)
	}
	return out, nil
}

func extractionByVersion(ctx context.Context, tx *sql.Tx, rebind func(string) string, studentID, documentID string, version int) (*extractions.Extraction, error) {
	row := tx.QueryRowContext(ctx, rebind(`
		SELECT `+extractionColumns+`
		FROM integration_extractions
		WHERE student_id = ? AND document_id = ? AND version = ?
	`), studentID, documentID, version)
	extraction, err := scanExtraction(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("extraction: read version: %w", err)
	}
	return extraction, nil
}

type extractionRowScanner interface {
	Scan(dest ...any) error
}

func scanExtraction(row extractionRowScanner) (*extractions.Extraction, error) {
	var extraction extractions.Extraction
	var created int64
	if err := row.Scan(&extraction.ID, &extraction.StudentID, &extraction.DocumentID,
		&extraction.Version, &extraction.Algorithm, &extraction.ContentType,
		&extraction.PageCount, &extraction.SHA256, &created); err != nil {
		return nil, err
	}
	extraction.CreatedAt = timeFromNano(created)
	return &extraction, nil
}
