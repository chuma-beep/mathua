package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// CourseDocument is one private uploaded course outline. Original bytes stay in
// the owning student's row; there is no public object URL.
type CourseDocument struct {
	ID            string
	StudentID     string
	Filename      string
	ContentType   string
	SizeBytes     int64
	SHA256        string
	PageCount     int
	Status        string
	Error         string
	Original      []byte
	ExtractedJSON string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// CourseMapRecord is the storage shape of a course map. MetaJSON is the
// course-level structure; topics are separate rows.
type CourseMapRecord struct {
	ID           string
	StudentID    string
	DocumentID   string
	MetaJSON     string
	DailyMinutes int
	Status       string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	ConfirmedAt  *time.Time
}

// CourseTopicRecord is one editable topic/mapping row.
type CourseTopicRecord struct {
	ID                string
	MapID             string
	Ordinal           int
	OriginalName      string
	Name              string
	SourceLocation    string
	Parent            string
	Level             int
	ConceptID         string
	ConceptLabel      string
	KPOrdinals        string
	Confidence        string
	Rationale         string
	Status            string
	StudentConfirmed  bool
	DirectPrereqs     string
	TransitivePrereqs string
	Supporting        string
	Mentions          int
	Evidence          string
	SuggestedJSON     string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// CoursePlanRecord is the persisted plan header.
type CoursePlanRecord struct {
	ID                  string
	MapID               string
	StudentID           string
	Revision            int
	IdempotencyKey      string
	DiagnosticSessionID string
	ExamDate            string
	DailyMinutes        int
	SummaryJSON         string
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

// CoursePlanItemRecord is one persisted recommendation.
type CoursePlanItemRecord struct {
	ID                 string
	PlanID             string
	ConceptID          string
	TopicID            string
	Title              string
	Kind               string
	PrerequisiteStatus string
	MasteryStatus      string
	Minutes            int
	TargetDate         string
	Position           int
	Part               int
	Parts              int
	UnscheduledReason  string
	CompletedAt        *time.Time
	Href               string
}

// CourseMapTopicSummary holds lightweight topic and concept counts for one
// course map on the learner's course library.
type CourseMapTopicSummary struct {
	MapID           string
	TopicCount      int
	MappedCount     int
	UnplacedCount   int
	NeedsCheckCount int
	ConceptIDs      []string
}

// CourseMapperStore is implemented by both SQL stores. It is optional from the
// server's point of view so a repository double without it fails closed.
type CourseMapperStore interface {
	CreateCourseDocument(d CourseDocument) error
	GetCourseDocument(studentID, id string, includeOriginal bool) (*CourseDocument, error)
	ListCourseDocuments(studentID string) ([]CourseDocument, error)
	UpdateCourseDocument(d CourseDocument) error
	DeleteCourseDocument(studentID, id string) (bool, error)

	CreateCourseMap(m CourseMapRecord, topics []CourseTopicRecord) error
	GetCourseMap(studentID, id string) (*CourseMapRecord, []CourseTopicRecord, error)
	GetCourseMapByDocument(studentID, documentID string) (*CourseMapRecord, []CourseTopicRecord, error)
	ListCourseMaps(studentID string) ([]CourseMapRecord, error)
	ListCourseMapTopicSummaries(studentID string) (map[string]CourseMapTopicSummary, error)
	UpdateCourseMap(m CourseMapRecord, topics []CourseTopicRecord) error
	DeleteCourseMap(studentID, id string) (bool, error)
	ConfirmCourseMap(studentID, id string, at time.Time) error
	// SetCourseTopicState changes one topic's status and confirmation flag,
	// scoped to the owning learner. It is the narrow write an approval runs, so
	// a single approved change cannot rewrite every topic or clear the map's
	// confirmed timestamp the way a full UpdateCourseMap does.
	SetCourseTopicState(studentID, mapID, topicID, status string, studentConfirmed bool, at time.Time) error

	// SetCourseTopicName changes one topic's display name, scoped to the owning
	// learner. Nothing else on the row moves: the concept match, the status and
	// the confirmation flag are the learner's prior decisions, not part of a
	// rename.
	SetCourseTopicName(studentID, mapID, topicID, name string, at time.Time) error

	// SetCourseTopicsState applies several status changes in one transaction.
	// An approval covers a small set of topics at once, and a half-applied
	// approval would report a decision the learner did not get. If any topic is
	// missing or belongs to another learner, nothing changes.
	SetCourseTopicsState(studentID, mapID string, updates []CourseTopicStateUpdate, at time.Time) error

	// AcceptCourseTopicSuggestion applies a learner-chosen rescue candidate to
	// one topic row owned by studentID without auto-confirming the topic.
	AcceptCourseTopicSuggestion(studentID, mapID, topicID string, patch CourseTopicRecord, at time.Time) error

	SaveCoursePlan(p CoursePlanRecord, items []CoursePlanItemRecord, revision CoursePlanRevisionRecord) (int, error)
	GetCoursePlan(studentID, mapID string) (*CoursePlanRecord, []CoursePlanItemRecord, error)
	GetCoursePlanByIdempotencyKey(studentID, mapID, key string) (*CoursePlanRecord, []CoursePlanItemRecord, error)
	ListCoursePlanRevisions(studentID, planID string) ([]CoursePlanRevisionRecord, error)
	ListCoursePlanRevisionsForMap(studentID, mapID string) ([]CoursePlanRevisionRecord, error)

	SaveCourseDiagnostic(d CourseDiagnosticRecord) error
	GetCourseDiagnostic(studentID, mapID string) (*CourseDiagnosticRecord, error)
	GetCourseDiagnosticBySession(studentID, mapID, sessionID string) (*CourseDiagnosticRecord, error)
	CompleteCourseDiagnostic(studentID, mapID, sessionID, report string, at time.Time) error
}

// CoursePlanRevisionRecord is an immutable plan snapshot.
type CoursePlanRevisionRecord struct {
	ID           string
	PlanID       string
	Revision     int
	Reason       string
	SnapshotJSON string
	CreatedAt    time.Time
}

// CourseDiagnosticRecord links a map to an existing diagnostic session.
type CourseDiagnosticRecord struct {
	ID          string
	MapID       string
	StudentID   string
	SessionID   string
	Status      string
	ReportJSON  string
	CreatedAt   time.Time
	CompletedAt *time.Time
}

// CourseDocumentImported marks a document whose bytes live in the document
// library rather than in this table.
const CourseDocumentImported = "imported"

// ErrCoursePlanExists means a revision number was already allocated. The
// caller may retry; the map row lock makes this rare.
var ErrCoursePlanExists = errors.New("course plan revision already exists")

type courseMapperAccess struct {
	db       *sql.DB
	rebind   func(string) string
	postgres bool
}

func (s *SQLiteStore) CourseMapper() CourseMapperStore {
	return courseMapperAccess{db: s.db, rebind: func(q string) string { return q }}
}

func (s *PostgresStore) CourseMapper() CourseMapperStore {
	return courseMapperAccess{db: s.db, rebind: rebindDollars, postgres: true}
}

func (a courseMapperAccess) CreateCourseDocument(d CourseDocument) error {
	if d.ID == "" || d.StudentID == "" {
		return fmt.Errorf("course document: id and student are required")
	}
	// An imported document keeps its bytes in the blob store, not in this
	// table, and oversized textbook uploads (> 10 MiB) persist ExtractedJSON
	// without raw PDF blobs so SQL rows stay small. Normalize nil Original to
	// an empty slice so NOT NULL BLOB/BYTEA constraints stay satisfied.
	if len(d.Original) == 0 && d.Status != CourseDocumentImported && d.Status != "failed" && strings.TrimSpace(d.ExtractedJSON) == "" {
		return fmt.Errorf("course document: original bytes are required for an upload")
	}
	if d.Original == nil {
		d.Original = []byte{}
	}
	if d.CreatedAt.IsZero() {
		d.CreatedAt = time.Now().UTC()
	}
	if d.UpdatedAt.IsZero() {
		d.UpdatedAt = d.CreatedAt
	}
	_, err := a.db.ExecContext(context.Background(), a.rebind(`
		INSERT INTO course_documents
			(id, student_id, filename, content_type, size_bytes, sha256, page_count, status, error, original, extracted_json, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`), d.ID, d.StudentID, d.Filename, d.ContentType, d.SizeBytes, d.SHA256, d.PageCount, d.Status, d.Error,
		d.Original, d.ExtractedJSON, d.CreatedAt.UnixNano(), d.UpdatedAt.UnixNano())
	if err != nil {
		return fmt.Errorf("course document: create: %w", err)
	}
	return nil
}

func (a courseMapperAccess) GetCourseDocument(studentID, id string, includeOriginal bool) (*CourseDocument, error) {
	cols := "id, student_id, filename, content_type, size_bytes, sha256, page_count, status, error, extracted_json, created_at, updated_at"
	if includeOriginal {
		cols = "id, student_id, filename, content_type, size_bytes, sha256, page_count, status, error, extracted_json, created_at, updated_at, original"
	}
	row := a.db.QueryRowContext(context.Background(), a.rebind(
		"SELECT "+cols+" FROM course_documents WHERE id = ? AND student_id = ?"),
		id, studentID)
	var d CourseDocument
	var created, updated int64
	if includeOriginal {
		err := row.Scan(&d.ID, &d.StudentID, &d.Filename, &d.ContentType, &d.SizeBytes, &d.SHA256,
			&d.PageCount, &d.Status, &d.Error, &d.ExtractedJSON, &created, &updated, &d.Original)
		if err == sql.ErrNoRows {
			return nil, nil
		}
		if err != nil {
			return nil, fmt.Errorf("course document: get: %w", err)
		}
	} else {
		err := row.Scan(&d.ID, &d.StudentID, &d.Filename, &d.ContentType, &d.SizeBytes, &d.SHA256,
			&d.PageCount, &d.Status, &d.Error, &d.ExtractedJSON, &created, &updated)
		if err == sql.ErrNoRows {
			return nil, nil
		}
		if err != nil {
			return nil, fmt.Errorf("course document: get: %w", err)
		}
	}
	d.CreatedAt = time.Unix(0, created).UTC()
	d.UpdatedAt = time.Unix(0, updated).UTC()
	return &d, nil
}

func (a courseMapperAccess) ListCourseDocuments(studentID string) ([]CourseDocument, error) {
	rows, err := a.db.QueryContext(context.Background(), a.rebind(`
		SELECT id, student_id, filename, content_type, size_bytes, sha256, page_count, status, error, created_at, updated_at
		FROM course_documents WHERE student_id = ? ORDER BY created_at DESC, id DESC
	`), studentID)
	if err != nil {
		return nil, fmt.Errorf("course document: list: %w", err)
	}
	defer rows.Close()
	out := make([]CourseDocument, 0)
	for rows.Next() {
		var d CourseDocument
		var created, updated int64
		if err := rows.Scan(&d.ID, &d.StudentID, &d.Filename, &d.ContentType, &d.SizeBytes, &d.SHA256,
			&d.PageCount, &d.Status, &d.Error, &created, &updated); err != nil {
			return nil, fmt.Errorf("course document: scan: %w", err)
		}
		d.CreatedAt = time.Unix(0, created).UTC()
		d.UpdatedAt = time.Unix(0, updated).UTC()
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("course document: list: %w", err)
	}
	return out, nil
}

func (a courseMapperAccess) UpdateCourseDocument(d CourseDocument) error {
	d.UpdatedAt = time.Now().UTC()
	_, err := a.db.ExecContext(context.Background(), a.rebind(`
		UPDATE course_documents SET content_type = ?, page_count = ?, status = ?, error = ?, extracted_json = ?, updated_at = ?
		WHERE id = ? AND student_id = ?
	`), d.ContentType, d.PageCount, d.Status, d.Error, d.ExtractedJSON, d.UpdatedAt.UnixNano(), d.ID, d.StudentID)
	if err != nil {
		return fmt.Errorf("course document: update: %w", err)
	}
	return nil
}

func (a courseMapperAccess) DeleteCourseDocument(studentID, id string) (bool, error) {
	res, err := a.db.ExecContext(context.Background(), a.rebind(
		"DELETE FROM course_documents WHERE id = ? AND student_id = ?"), id, studentID)
	if err != nil {
		return false, fmt.Errorf("course document: delete: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// DeleteCourseMap removes one learner's map and everything derived from it.
// The uploaded document is left alone: a learner may delete a bad map without
// losing the file they uploaded. Foreign keys cascade to topics, plans, plan
// items, revisions and diagnostics.
func (a courseMapperAccess) DeleteCourseMap(studentID, id string) (bool, error) {
	res, err := a.db.ExecContext(context.Background(), a.rebind(
		"DELETE FROM course_maps WHERE id = ? AND student_id = ?"), id, studentID)
	if err != nil {
		return false, fmt.Errorf("course map: delete: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func (a courseMapperAccess) CreateCourseMap(m CourseMapRecord, topics []CourseTopicRecord) error {
	if m.ID == "" || m.StudentID == "" || m.DocumentID == "" {
		return fmt.Errorf("course map: id, student and document are required")
	}
	now := m.CreatedAt
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if m.UpdatedAt.IsZero() {
		m.UpdatedAt = now
	}
	tx, err := a.db.BeginTx(context.Background(), nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(context.Background(), a.rebind(`
		INSERT INTO course_maps (id, student_id, document_id, meta_json, daily_minutes, status, created_at, updated_at, confirmed_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`), m.ID, m.StudentID, m.DocumentID, m.MetaJSON, m.DailyMinutes, m.Status, now.UnixNano(), m.UpdatedAt.UnixNano(), nullableTime(m.ConfirmedAt)); err != nil {
		return fmt.Errorf("course map: create: %w", err)
	}
	if err := insertTopics(tx, a.rebind, topics); err != nil {
		return err
	}
	return tx.Commit()
}

func (a courseMapperAccess) GetCourseMap(studentID, id string) (*CourseMapRecord, []CourseTopicRecord, error) {
	return a.getCourseMapWhere(studentID, "id = ?", id)
}

func (a courseMapperAccess) GetCourseMapByDocument(studentID, documentID string) (*CourseMapRecord, []CourseTopicRecord, error) {
	return a.getCourseMapWhere(studentID, "document_id = ?", documentID)
}

func (a courseMapperAccess) getCourseMapWhere(studentID, where, value string) (*CourseMapRecord, []CourseTopicRecord, error) {
	row := a.db.QueryRowContext(context.Background(), a.rebind(`
		SELECT id, student_id, document_id, meta_json, daily_minutes, status, created_at, updated_at, confirmed_at
		FROM course_maps WHERE student_id = ? AND `+where+` ORDER BY created_at DESC LIMIT 1
	`), studentID, value)
	m := &CourseMapRecord{}
	var created, updated int64
	var confirmed sql.NullInt64
	if err := row.Scan(&m.ID, &m.StudentID, &m.DocumentID, &m.MetaJSON, &m.DailyMinutes, &m.Status, &created, &updated, &confirmed); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil, nil
		}
		return nil, nil, fmt.Errorf("course map: get: %w", err)
	}
	m.CreatedAt = time.Unix(0, created).UTC()
	m.UpdatedAt = time.Unix(0, updated).UTC()
	if confirmed.Valid {
		t := time.Unix(0, confirmed.Int64).UTC()
		m.ConfirmedAt = &t
	}
	topics, err := a.listTopics(m.ID)
	if err != nil {
		return nil, nil, err
	}
	return m, topics, nil
}

func (a courseMapperAccess) ListCourseMaps(studentID string) ([]CourseMapRecord, error) {
	rows, err := a.db.QueryContext(context.Background(), a.rebind(`
		SELECT id, student_id, document_id, meta_json, daily_minutes, status, created_at, updated_at, confirmed_at
		FROM course_maps WHERE student_id = ? ORDER BY created_at DESC, id DESC
	`), studentID)
	if err != nil {
		return nil, fmt.Errorf("course map: list: %w", err)
	}
	defer rows.Close()
	out := make([]CourseMapRecord, 0)
	for rows.Next() {
		var m CourseMapRecord
		var created, updated int64
		var confirmed sql.NullInt64
		if err := rows.Scan(&m.ID, &m.StudentID, &m.DocumentID, &m.MetaJSON, &m.DailyMinutes, &m.Status, &created, &updated, &confirmed); err != nil {
			return nil, err
		}
		m.CreatedAt = time.Unix(0, created).UTC()
		m.UpdatedAt = time.Unix(0, updated).UTC()
		if confirmed.Valid {
			t := time.Unix(0, confirmed.Int64).UTC()
			m.ConfirmedAt = &t
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (a courseMapperAccess) ListCourseMapTopicSummaries(studentID string) (map[string]CourseMapTopicSummary, error) {
	rows, err := a.db.QueryContext(context.Background(), a.rebind(`
		SELECT ct.map_id, ct.concept_id, ct.status
		FROM course_topics ct
		INNER JOIN course_maps cm ON cm.id = ct.map_id
		WHERE cm.student_id = ?
	`), studentID)
	if err != nil {
		return nil, fmt.Errorf("course map: list topic summaries: %w", err)
	}
	defer rows.Close()
	out := make(map[string]CourseMapTopicSummary)
	seenConcepts := make(map[string]map[string]bool)
	for rows.Next() {
		var mapID, conceptID, status string
		if err := rows.Scan(&mapID, &conceptID, &status); err != nil {
			return nil, err
		}
		if status == "rejected" {
			continue
		}
		s := out[mapID]
		s.MapID = mapID
		s.TopicCount++
		if conceptID == "" {
			s.UnplacedCount++
		} else {
			s.MappedCount++
			if status != "confirmed" {
				s.NeedsCheckCount++
			}
			if seenConcepts[mapID] == nil {
				seenConcepts[mapID] = map[string]bool{}
			}
			if !seenConcepts[mapID][conceptID] {
				seenConcepts[mapID][conceptID] = true
				s.ConceptIDs = append(s.ConceptIDs, conceptID)
			}
		}
		out[mapID] = s
	}
	return out, rows.Err()
}

func (a courseMapperAccess) UpdateCourseMap(m CourseMapRecord, topics []CourseTopicRecord) error {
	m.UpdatedAt = time.Now().UTC()
	tx, err := a.db.BeginTx(context.Background(), nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(context.Background(), a.rebind(`
		UPDATE course_maps SET meta_json = ?, daily_minutes = ?, status = ?, updated_at = ?, confirmed_at = NULL
		WHERE id = ? AND student_id = ?
	`), m.MetaJSON, m.DailyMinutes, m.Status, m.UpdatedAt.UnixNano(), m.ID, m.StudentID)
	if err != nil {
		return fmt.Errorf("course map: update: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("course map: not found")
	}
	if _, err := tx.ExecContext(context.Background(), a.rebind("DELETE FROM course_topics WHERE map_id = ?"), m.ID); err != nil {
		return err
	}
	if err := insertTopics(tx, a.rebind, topics); err != nil {
		return err
	}
	return tx.Commit()
}

func (a courseMapperAccess) ConfirmCourseMap(studentID, id string, at time.Time) error {
	tx, err := a.db.BeginTx(context.Background(), nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(context.Background(), a.rebind(`
		UPDATE course_maps SET status = 'confirmed', confirmed_at = ?, updated_at = ? WHERE id = ? AND student_id = ?
	`), at.UnixNano(), at.UnixNano(), id, studentID)
	if err != nil {
		return fmt.Errorf("course map: confirm: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("course map: not found")
	}
	if _, err := tx.ExecContext(context.Background(), a.rebind(`
		UPDATE course_topics SET status = 'confirmed', student_confirmed = 1, updated_at = ?
		WHERE map_id = ? AND concept_id != '' AND status != 'rejected'
		  AND (confidence != 'low' OR status = 'confirmed')
	`), at.UnixNano(), id); err != nil {
		return fmt.Errorf("course map: confirm topics: %w", err)
	}
	if _, err := tx.ExecContext(context.Background(), a.rebind(`
		UPDATE course_topics SET status = 'unmatched', student_confirmed = 0, updated_at = ?
		WHERE map_id = ? AND concept_id = '' AND status != 'rejected'
	`), at.UnixNano(), id); err != nil {
		return fmt.Errorf("course map: confirm unmatched topics: %w", err)
	}
	return tx.Commit()
}

// CourseTopicStateUpdate is one row of a multi-topic decision. The update
// carries no map id: the caller names the map once, so a proposal cannot mix
// topics from two course maps.
type CourseTopicStateUpdate struct {
	TopicID          string
	Status           string
	StudentConfirmed bool
}

// maxTopicStateUpdates bounds one atomic decision. The approval spine caps a
// proposal at eight changes, so the store refuses anything larger rather than
// letting a caller bypass that cap.
const maxTopicStateUpdates = 8

// SetCourseTopicsState applies up to eight status changes in one transaction. A
// missing topic or a topic owned by another learner rolls the whole set back:
// an approval is one decision, and a partial write would tell the learner they
// decided something they did not.
func (a courseMapperAccess) SetCourseTopicsState(studentID, mapID string, updates []CourseTopicStateUpdate, at time.Time) error {
	if studentID == "" || mapID == "" {
		return fmt.Errorf("course topic: student and map are required")
	}
	if len(updates) == 0 {
		return fmt.Errorf("course topic: at least one update is required")
	}
	if len(updates) > maxTopicStateUpdates {
		return fmt.Errorf("course topic: at most %d updates are allowed", maxTopicStateUpdates)
	}
	seen := make(map[string]struct{}, len(updates))
	for _, update := range updates {
		if update.TopicID == "" {
			return fmt.Errorf("course topic: every update needs a topic")
		}
		if _, ok := seen[update.TopicID]; ok {
			return fmt.Errorf("course topic: duplicate topic in one update")
		}
		seen[update.TopicID] = struct{}{}
	}
	if at.IsZero() {
		at = time.Now().UTC()
	}
	tx, err := a.db.BeginTx(context.Background(), nil)
	if err != nil {
		return fmt.Errorf("course topic: begin: %w", err)
	}
	defer tx.Rollback()
	for _, update := range updates {
		res, err := tx.ExecContext(context.Background(), a.rebind(`
			UPDATE course_topics
			SET status = ?, student_confirmed = ?, updated_at = ?
			WHERE id = ? AND map_id = ?
			  AND EXISTS (SELECT 1 FROM course_maps WHERE id = ? AND student_id = ?)
		`), update.Status, boolInt(update.StudentConfirmed), at.UnixNano(), update.TopicID, mapID, mapID, studentID)
		if err != nil {
			return fmt.Errorf("course topic: update state: %w", err)
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("course topic: not found")
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("course topic: commit: %w", err)
	}
	return nil
}

// SetCourseTopicState updates exactly one topic row. The owner predicate lives
// in the same statement as the write, so a proposal for another learner's map
// changes nothing and reports not found rather than succeeding silently.
func (a courseMapperAccess) SetCourseTopicState(studentID, mapID, topicID, status string, studentConfirmed bool, at time.Time) error {
	if studentID == "" || mapID == "" || topicID == "" {
		return fmt.Errorf("course topic: student, map and topic are required")
	}
	if at.IsZero() {
		at = time.Now().UTC()
	}
	res, err := a.db.ExecContext(context.Background(), a.rebind(`
		UPDATE course_topics
		SET status = ?, student_confirmed = ?, updated_at = ?
		WHERE id = ? AND map_id = ?
		  AND EXISTS (SELECT 1 FROM course_maps WHERE id = ? AND student_id = ?)
	`), status, boolInt(studentConfirmed), at.UnixNano(), topicID, mapID, mapID, studentID)
	if err != nil {
		return fmt.Errorf("course topic: update state: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("course topic: not found")
	}
	return nil
}

// SetCourseTopicName renames exactly one topic row for its owner. It is the
// narrow write a rename approval runs, so a rename cannot rewrite a concept
// match, a status or the map itself.
func (a courseMapperAccess) SetCourseTopicName(studentID, mapID, topicID, name string, at time.Time) error {
	if studentID == "" || mapID == "" || topicID == "" {
		return fmt.Errorf("course topic: student, map and topic are required")
	}
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 200 {
		return fmt.Errorf("course topic: name is empty or too long")
	}
	if at.IsZero() {
		at = time.Now().UTC()
	}
	res, err := a.db.ExecContext(context.Background(), a.rebind(`
		UPDATE course_topics
		SET name = ?, updated_at = ?
		WHERE id = ? AND map_id = ?
		  AND EXISTS (SELECT 1 FROM course_maps WHERE id = ? AND student_id = ?)
	`), name, at.UnixNano(), topicID, mapID, mapID, studentID)
	if err != nil {
		return fmt.Errorf("course topic: rename: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("course topic: not found")
	}
	return nil
}

func (a courseMapperAccess) AcceptCourseTopicSuggestion(studentID, mapID, topicID string, patch CourseTopicRecord, at time.Time) error {
	if studentID == "" || mapID == "" || topicID == "" || patch.ConceptID == "" {
		return fmt.Errorf("course topic: student, map, topic and concept are required")
	}
	if at.IsZero() {
		at = time.Now().UTC()
	}
	res, err := a.db.ExecContext(context.Background(), a.rebind(`
		UPDATE course_topics
		SET concept_id = ?, concept_label = ?, kp_ordinals = ?, confidence = ?, rationale = ?,
		    status = ?, student_confirmed = ?, direct_prereqs = ?, transitive_prereqs = ?,
		    suggested_json = '[]', updated_at = ?
		WHERE id = ? AND map_id = ?
		  AND EXISTS (SELECT 1 FROM course_maps WHERE id = ? AND student_id = ?)
	`), patch.ConceptID, patch.ConceptLabel, patch.KPOrdinals, patch.Confidence, patch.Rationale,
		patch.Status, boolInt(patch.StudentConfirmed), patch.DirectPrereqs, patch.TransitivePrereqs,
		at.UnixNano(), topicID, mapID, mapID, studentID)
	if err != nil {
		return fmt.Errorf("course topic: accept suggestion: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("course topic: not found")
	}
	return nil
}

func insertTopics(tx *sql.Tx, rebind func(string) string, topics []CourseTopicRecord) error {
	now := time.Now().UTC()
	for i, t := range topics {
		if t.ID == "" {
			return fmt.Errorf("course topic: id is required")
		}
		if t.CreatedAt.IsZero() {
			t.CreatedAt = now
		}
		if t.UpdatedAt.IsZero() {
			t.UpdatedAt = now
		}
		if t.SuggestedJSON == "" {
			t.SuggestedJSON = "[]"
		}
		if _, err := tx.ExecContext(context.Background(), rebind(`
			INSERT INTO course_topics
				(id, map_id, ordinal, original_name, name, source_location, parent, level, concept_id, concept_label, kp_ordinals,
				 confidence, rationale, status, student_confirmed, direct_prereqs, transitive_prereqs, supporting,
				 mentions, evidence, suggested_json, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`), t.ID, t.MapID, i, t.OriginalName, t.Name, t.SourceLocation, t.Parent, t.Level, t.ConceptID, t.ConceptLabel, t.KPOrdinals,
			t.Confidence, t.Rationale, t.Status, boolInt(t.StudentConfirmed), t.DirectPrereqs, t.TransitivePrereqs,
			t.Supporting, t.Mentions, t.Evidence, t.SuggestedJSON, t.CreatedAt.UnixNano(), t.UpdatedAt.UnixNano()); err != nil {
			return fmt.Errorf("course topic: insert: %w", err)
		}
	}
	return nil
}

func (a courseMapperAccess) listTopics(mapID string) ([]CourseTopicRecord, error) {
	rows, err := a.db.QueryContext(context.Background(), a.rebind(`
		SELECT id, map_id, ordinal, original_name, name, source_location, parent, level, concept_id, concept_label, kp_ordinals,
		       confidence, rationale, status, student_confirmed, direct_prereqs, transitive_prereqs, supporting,
		       mentions, evidence, suggested_json, created_at, updated_at
		FROM course_topics WHERE map_id = ? ORDER BY ordinal, id
	`), mapID)
	if err != nil {
		return nil, fmt.Errorf("course topic: list: %w", err)
	}
	defer rows.Close()
	out := make([]CourseTopicRecord, 0)
	for rows.Next() {
		var t CourseTopicRecord
		var confirmed int
		var created, updated int64
		if err := rows.Scan(&t.ID, &t.MapID, &t.Ordinal, &t.OriginalName, &t.Name, &t.SourceLocation, &t.Parent, &t.Level, &t.ConceptID,
			&t.ConceptLabel, &t.KPOrdinals, &t.Confidence, &t.Rationale, &t.Status, &confirmed, &t.DirectPrereqs,
			&t.TransitivePrereqs, &t.Supporting, &t.Mentions, &t.Evidence, &t.SuggestedJSON, &created, &updated); err != nil {
			return nil, err
		}
		t.StudentConfirmed = confirmed != 0
		t.CreatedAt = time.Unix(0, created).UTC()
		t.UpdatedAt = time.Unix(0, updated).UTC()
		out = append(out, t)
	}
	return out, rows.Err()
}

func (a courseMapperAccess) SaveCoursePlan(p CoursePlanRecord, items []CoursePlanItemRecord, revision CoursePlanRevisionRecord) (int, error) {
	p.IdempotencyKey = strings.TrimSpace(p.IdempotencyKey)
	if p.IdempotencyKey == "" {
		return 0, fmt.Errorf("course plan: idempotency key is required")
	}
	if len(p.IdempotencyKey) > 128 {
		return 0, fmt.Errorf("course plan: idempotency key is too long")
	}
	now := p.CreatedAt
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if p.UpdatedAt.IsZero() {
		p.UpdatedAt = now
	}
	tx, err := a.db.BeginTx(context.Background(), nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	// Take a write lock on the owning map before reading or allocating a
	// revision. This is a database lock, not a process mutex: two server
	// processes must serialise on the same row. SQLite starts its write
	// transaction with the no-op update; Postgres uses SELECT ... FOR UPDATE.
	if a.postgres {
		var locked string
		if err := tx.QueryRowContext(context.Background(), a.rebind(
			"SELECT id FROM course_maps WHERE id = ? AND student_id = ? FOR UPDATE"),
			p.MapID, p.StudentID).Scan(&locked); err != nil {
			if err == sql.ErrNoRows {
				return 0, fmt.Errorf("course map: not found")
			}
			return 0, err
		}
	} else {
		res, err := tx.ExecContext(context.Background(), a.rebind(
			"UPDATE course_maps SET updated_at = updated_at WHERE id = ? AND student_id = ?"),
			p.MapID, p.StudentID)
		if err != nil {
			return 0, err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return 0, fmt.Errorf("course map: not found")
		}
	}

	if p.IdempotencyKey != "" {
		existing, _, err := a.getCoursePlanTx(tx, `
			SELECT id, map_id, student_id, revision, idempotency_key, diagnostic_session_id, exam_date, daily_minutes, summary_json, created_at, updated_at
			FROM course_plans WHERE student_id = ? AND map_id = ? AND idempotency_key = ? LIMIT 1
		`, p.StudentID, p.MapID, p.IdempotencyKey)
		if err != nil {
			return 0, err
		}
		if existing != nil {
			return existing.Revision, nil
		}
	}

	var maxRevision sql.NullInt64
	if err := tx.QueryRowContext(context.Background(), a.rebind(
		"SELECT MAX(revision) FROM course_plans WHERE map_id = ? AND student_id = ?"),
		p.MapID, p.StudentID).Scan(&maxRevision); err != nil {
		return 0, err
	}
	allocated := 1
	if maxRevision.Valid {
		allocated = int(maxRevision.Int64) + 1
	}

	if _, err := tx.ExecContext(context.Background(), a.rebind(`
		INSERT INTO course_plans (id, map_id, student_id, revision, idempotency_key, diagnostic_session_id, exam_date, daily_minutes, summary_json, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`), p.ID, p.MapID, p.StudentID, allocated, p.IdempotencyKey, p.DiagnosticSessionID, p.ExamDate, p.DailyMinutes, p.SummaryJSON, now.UnixNano(), p.UpdatedAt.UnixNano()); err != nil {
		if isUniqueViolation(err) {
			return 0, ErrCoursePlanExists
		}
		return 0, fmt.Errorf("course plan: save: %w", err)
	}
	for _, it := range items {
		if it.ID == "" {
			return 0, fmt.Errorf("course plan item: id is required")
		}
		part := it.Part
		if part <= 0 {
			part = 1
		}
		parts := it.Parts
		if parts <= 0 {
			parts = 1
		}
		if _, err := tx.ExecContext(context.Background(), a.rebind(`
			INSERT INTO course_plan_items
				(id, plan_id, concept_id, topic_id, title, kind, prerequisite_status, mastery_status, minutes, target_date,
				 position, part, parts, unscheduled_reason, completed_at, href)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`), it.ID, p.ID, it.ConceptID, it.TopicID, it.Title, it.Kind, it.PrerequisiteStatus, it.MasteryStatus,
			it.Minutes, it.TargetDate, it.Position, part, parts, it.UnscheduledReason, nullableTime(it.CompletedAt), it.Href); err != nil {
			return 0, fmt.Errorf("course plan item: save: %w", err)
		}
	}
	if revision.ID == "" {
		revision.ID = p.ID + "-r" + fmt.Sprint(allocated)
	}
	if revision.CreatedAt.IsZero() {
		revision.CreatedAt = now
	}
	// The server marshals the plan before the transaction knows the allocated
	// revision, so the snapshot carries revision 0 as a placeholder. Replace
	// exactly that field; the revision row also carries the number.
	revision.SnapshotJSON = strings.Replace(revision.SnapshotJSON, `"revision":0`, fmt.Sprintf(`"revision":%d`, allocated), 1)
	if _, err := tx.ExecContext(context.Background(), a.rebind(`
		INSERT INTO course_plan_revisions (id, plan_id, revision, reason, snapshot_json, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`), revision.ID, p.ID, allocated, revision.Reason, revision.SnapshotJSON, revision.CreatedAt.UnixNano()); err != nil {
		return 0, fmt.Errorf("course plan revision: save: %w", err)
	}
	if err := tx.Commit(); err != nil {
		if isUniqueViolation(err) {
			return 0, ErrCoursePlanExists
		}
		return 0, err
	}
	return allocated, nil
}

func (a courseMapperAccess) GetCoursePlan(studentID, mapID string) (*CoursePlanRecord, []CoursePlanItemRecord, error) {
	return a.getCoursePlanWithItems(`
		SELECT id, map_id, student_id, revision, idempotency_key, diagnostic_session_id, exam_date, daily_minutes, summary_json, created_at, updated_at
		FROM course_plans WHERE student_id = ? AND map_id = ? ORDER BY revision DESC LIMIT 1
	`, studentID, mapID)
}

func (a courseMapperAccess) GetCoursePlanByIdempotencyKey(studentID, mapID, key string) (*CoursePlanRecord, []CoursePlanItemRecord, error) {
	if strings.TrimSpace(key) == "" {
		return nil, nil, nil
	}
	return a.getCoursePlanWithItems(`
		SELECT id, map_id, student_id, revision, idempotency_key, diagnostic_session_id, exam_date, daily_minutes, summary_json, created_at, updated_at
		FROM course_plans WHERE student_id = ? AND map_id = ? AND idempotency_key = ? LIMIT 1
	`, studentID, mapID, key)
}

func (a courseMapperAccess) getCoursePlanWithItems(query string, args ...any) (*CoursePlanRecord, []CoursePlanItemRecord, error) {
	p, err := a.getCoursePlanRecord(a.db.QueryRowContext(context.Background(), a.rebind(query), args...))
	if err != nil || p == nil {
		return p, nil, err
	}
	items, err := a.loadCoursePlanItems(p.ID)
	if err != nil {
		return nil, nil, err
	}
	return p, items, nil
}

func (a courseMapperAccess) getCoursePlanTx(tx *sql.Tx, query string, args ...any) (*CoursePlanRecord, []CoursePlanItemRecord, error) {
	p, err := a.getCoursePlanRecord(tx.QueryRowContext(context.Background(), a.rebind(query), args...))
	if err != nil || p == nil {
		return p, nil, err
	}
	items, err := a.loadCoursePlanItemsTx(tx, p.ID)
	if err != nil {
		return nil, nil, err
	}
	return p, items, nil
}

func (a courseMapperAccess) getCoursePlanRecord(row *sql.Row) (*CoursePlanRecord, error) {
	var p CoursePlanRecord
	var created, updated int64
	if err := row.Scan(&p.ID, &p.MapID, &p.StudentID, &p.Revision, &p.IdempotencyKey, &p.DiagnosticSessionID, &p.ExamDate, &p.DailyMinutes, &p.SummaryJSON, &created, &updated); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	p.CreatedAt = time.Unix(0, created).UTC()
	p.UpdatedAt = time.Unix(0, updated).UTC()
	return &p, nil
}

func (a courseMapperAccess) loadCoursePlanItems(planID string) ([]CoursePlanItemRecord, error) {
	rows, err := a.db.QueryContext(context.Background(), a.rebind(`
		SELECT id, plan_id, concept_id, topic_id, title, kind, prerequisite_status, mastery_status, minutes, target_date,
		       position, part, parts, unscheduled_reason, completed_at, href
		FROM course_plan_items WHERE plan_id = ? ORDER BY position, part, id
	`), planID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCoursePlanItems(rows)
}

func (a courseMapperAccess) loadCoursePlanItemsTx(tx *sql.Tx, planID string) ([]CoursePlanItemRecord, error) {
	rows, err := tx.QueryContext(context.Background(), a.rebind(`
		SELECT id, plan_id, concept_id, topic_id, title, kind, prerequisite_status, mastery_status, minutes, target_date,
		       position, part, parts, unscheduled_reason, completed_at, href
		FROM course_plan_items WHERE plan_id = ? ORDER BY position, part, id
	`), planID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCoursePlanItems(rows)
}

func scanCoursePlanItems(rows *sql.Rows) ([]CoursePlanItemRecord, error) {
	items := make([]CoursePlanItemRecord, 0)
	for rows.Next() {
		var it CoursePlanItemRecord
		var completed sql.NullInt64
		if err := rows.Scan(&it.ID, &it.PlanID, &it.ConceptID, &it.TopicID, &it.Title, &it.Kind, &it.PrerequisiteStatus,
			&it.MasteryStatus, &it.Minutes, &it.TargetDate, &it.Position, &it.Part, &it.Parts, &it.UnscheduledReason, &completed, &it.Href); err != nil {
			return nil, err
		}
		if completed.Valid {
			t := time.Unix(0, completed.Int64).UTC()
			it.CompletedAt = &t
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (a courseMapperAccess) ListCoursePlanRevisions(studentID, planID string) ([]CoursePlanRevisionRecord, error) {
	return a.listCoursePlanRevisions(`
		SELECT r.id, r.plan_id, r.revision, r.reason, r.snapshot_json, r.created_at
		FROM course_plan_revisions r
		JOIN course_plans p ON p.id = r.plan_id
		WHERE r.plan_id = ? AND p.student_id = ? ORDER BY r.revision DESC
	`, planID, studentID)
}

func (a courseMapperAccess) ListCoursePlanRevisionsForMap(studentID, mapID string) ([]CoursePlanRevisionRecord, error) {
	return a.listCoursePlanRevisions(`
		SELECT r.id, r.plan_id, r.revision, r.reason, r.snapshot_json, r.created_at
		FROM course_plan_revisions r
		JOIN course_plans p ON p.id = r.plan_id
		WHERE p.map_id = ? AND p.student_id = ? ORDER BY p.revision ASC, r.revision ASC
	`, mapID, studentID)
}

func (a courseMapperAccess) listCoursePlanRevisions(query string, args ...any) ([]CoursePlanRevisionRecord, error) {
	rows, err := a.db.QueryContext(context.Background(), a.rebind(query), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]CoursePlanRevisionRecord, 0)
	for rows.Next() {
		var r CoursePlanRevisionRecord
		var created int64
		if err := rows.Scan(&r.ID, &r.PlanID, &r.Revision, &r.Reason, &r.SnapshotJSON, &created); err != nil {
			return nil, err
		}
		r.CreatedAt = time.Unix(0, created).UTC()
		out = append(out, r)
	}
	return out, rows.Err()
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique constraint") ||
		strings.Contains(msg, "duplicate key") ||
		strings.Contains(msg, "unique_violation")
}

func (a courseMapperAccess) SaveCourseDiagnostic(d CourseDiagnosticRecord) error {
	if d.CreatedAt.IsZero() {
		d.CreatedAt = time.Now().UTC()
	}
	_, err := a.db.ExecContext(context.Background(), a.rebind(`
		INSERT INTO course_mapper_diagnostics (id, map_id, student_id, session_id, status, report_json, created_at, completed_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (map_id, session_id) DO NOTHING
	`), d.ID, d.MapID, d.StudentID, d.SessionID, d.Status, d.ReportJSON, d.CreatedAt.UnixNano(), nullableTime(d.CompletedAt))
	if err != nil {
		return fmt.Errorf("course diagnostic: save: %w", err)
	}
	return nil
}

func (a courseMapperAccess) GetCourseDiagnosticBySession(studentID, mapID, sessionID string) (*CourseDiagnosticRecord, error) {
	row := a.db.QueryRowContext(context.Background(), a.rebind(`
		SELECT id, map_id, student_id, session_id, status, report_json, created_at, completed_at
		FROM course_mapper_diagnostics WHERE student_id = ? AND map_id = ? AND session_id = ? LIMIT 1
	`), studentID, mapID, sessionID)
	var d CourseDiagnosticRecord
	var created int64
	var completed sql.NullInt64
	if err := row.Scan(&d.ID, &d.MapID, &d.StudentID, &d.SessionID, &d.Status, &d.ReportJSON, &created, &completed); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	d.CreatedAt = time.Unix(0, created).UTC()
	if completed.Valid {
		t := time.Unix(0, completed.Int64).UTC()
		d.CompletedAt = &t
	}
	return &d, nil
}

func (a courseMapperAccess) GetCourseDiagnostic(studentID, mapID string) (*CourseDiagnosticRecord, error) {
	row := a.db.QueryRowContext(context.Background(), a.rebind(`
		SELECT id, map_id, student_id, session_id, status, report_json, created_at, completed_at
		FROM course_mapper_diagnostics WHERE student_id = ? AND map_id = ? ORDER BY created_at DESC LIMIT 1
	`), studentID, mapID)
	var d CourseDiagnosticRecord
	var created int64
	var completed sql.NullInt64
	if err := row.Scan(&d.ID, &d.MapID, &d.StudentID, &d.SessionID, &d.Status, &d.ReportJSON, &created, &completed); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	d.CreatedAt = time.Unix(0, created).UTC()
	if completed.Valid {
		t := time.Unix(0, completed.Int64).UTC()
		d.CompletedAt = &t
	}
	return &d, nil
}

func (a courseMapperAccess) CompleteCourseDiagnostic(studentID, mapID, sessionID, report string, at time.Time) error {
	res, err := a.db.ExecContext(context.Background(), a.rebind(`
		UPDATE course_mapper_diagnostics SET status = 'completed', report_json = ?, completed_at = ?
		WHERE student_id = ? AND map_id = ? AND session_id = ?
	`), report, at.UnixNano(), studentID, mapID, sessionID)
	if err != nil {
		return fmt.Errorf("course diagnostic: complete: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("course diagnostic: reference not found")
	}
	return nil
}

// JSONList is a small helper for the JSON-encoded arrays in course topic rows.
func JSONList(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
