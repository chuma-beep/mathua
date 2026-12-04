// Package coursemapper turns a private course document into a course map, a
// diagnostic scope and a prerequisite-aware study plan.
//
// It deliberately does not own mastery, XP, review scheduling or canonical
// curriculum. A course map is a private overlay on the existing concept DAG;
// the plan reads progress and due reviews from the learner's existing records.
package coursemapper

import (
	"encoding/json"
	"time"
)

// FieldStatus says how a value reached the extraction. A missing value is not
// an invitation to invent one.
type FieldStatus string

const (
	StatusExplicit FieldStatus = "explicit"
	StatusInferred FieldStatus = "inferred"
	StatusMissing  FieldStatus = "missing"
)

// Field is one extracted scalar. Source is a page or section reference.
type Field struct {
	Value  string      `json:"value"`
	Status FieldStatus `json:"status"`
	Source string      `json:"source,omitempty"`
}

// CourseMeta is the course-level structure. Objectives, assessment and
// references are slices because a syllabus can state several.
type CourseMeta struct {
	Institution     Field            `json:"institution"`
	Department      Field            `json:"department"`
	CourseCode      Field            `json:"course_code"`
	Title           Field            `json:"title"`
	Instructor      Field            `json:"instructor"`
	Description     Field            `json:"description"`
	Semester        Field            `json:"semester"`
	ExamDate        Field            `json:"exam_date"`
	Objectives      []Field          `json:"objectives"`
	Assessment      []Field          `json:"assessment"`
	AssessmentItems []AssessmentItem `json:"assessment_items,omitempty"`
	Prerequisites   []Field          `json:"prerequisites,omitempty"`
	Textbooks       []Field          `json:"textbooks"`
	References      []Field          `json:"references"`
	Schedule        []ScheduleItem   `json:"schedule,omitempty"`
	DailyMinutes    int              `json:"daily_minutes"`
}

// AssessmentItem is one assessment row or line with a name, weight and date.
type AssessmentItem struct {
	Name   string      `json:"name"`
	Weight string      `json:"weight,omitempty"`
	Date   string      `json:"date,omitempty"`
	Status FieldStatus `json:"status"`
	Source string      `json:"source,omitempty"`
}

// ScheduleItem preserves a weekly or dated schedule row.
type ScheduleItem struct {
	Week   string `json:"week,omitempty"`
	Topic  string `json:"topic"`
	Date   string `json:"date,omitempty"`
	Source string `json:"source,omitempty"`
}

// Section is a heading or paragraph with its source location.
type Section struct {
	Heading   string `json:"heading"`
	Level     int    `json:"level"`
	Page      int    `json:"page,omitempty"`
	EndPage   int    `json:"end_page,omitempty"`
	Text      string `json:"text"`
	Truncated bool   `json:"truncated,omitempty"`
}

// Segment is a contiguous block of document text with a heading and a page
// range. Direction A (outline/schedule) and Direction B (mentions scan) both
// run over segments.
type Segment struct {
	Heading   string `json:"heading,omitempty"`
	Level     int    `json:"level,omitempty"`
	Page      int    `json:"page"`
	EndPage   int    `json:"end_page"`
	Text      string `json:"text"`
	Truncated bool   `json:"truncated,omitempty"`
}

// Origin values record how a map's topics were discovered.
const (
	OriginOutline  = "outline"
	OriginSchedule = "schedule"
	OriginMentions = "mentions"
	OriginEmpty    = "empty"
)

// EmptyReason values explain why a map produced zero topics.
const (
	EmptyReasonNoText     = "no_text"
	EmptyReasonNoConcepts = "no_concepts"
)

// Candidate is one rescue or suggestion concept offered for an unplaced topic.
// Every candidate is backed by a real corpus concept id.
type Candidate struct {
	ConceptID    string `json:"concept_id"`
	ConceptLabel string `json:"concept_label"`
	Domain       string `json:"domain,omitempty"`
	Mentions     int    `json:"mentions,omitempty"`
	Evidence     string `json:"evidence,omitempty"`
}

// ExtractedTopic is a topic before mapping. The student can rename or remove it
// without changing the extraction record.
type ExtractedTopic struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	SourceLocation string   `json:"source_location"`
	Parent         string   `json:"parent,omitempty"`
	Level          int      `json:"level,omitempty"`
	Page           int      `json:"page,omitempty"`
	Objectives     []string `json:"objectives,omitempty"`
	// Snippet is a short excerpt of the section body, used only to
	// disambiguate the mapping. It is copied from the document.
	Snippet string `json:"snippet,omitempty"`
	// ConceptID, Mentions, Evidence and Suggested are populated by Direction B
	// (mentions scan) or Rescue when prose is scanned directly.
	ConceptID string      `json:"concept_id,omitempty"`
	Mentions  int         `json:"mentions,omitempty"`
	Evidence  string      `json:"evidence,omitempty"`
	Suggested []Candidate `json:"suggested,omitempty"`
}

// ExtractedDocument is the immutable result of parsing an upload.
type ExtractedDocument struct {
	Meta      CourseMeta       `json:"meta"`
	Topics    []ExtractedTopic `json:"topics"`
	Sections  []Section        `json:"sections"`
	Segments  []Segment        `json:"segments,omitempty"`
	PageCount int              `json:"page_count"`
	// Origin records whether topics came from an outline, a schedule, prose
	// mentions or nothing (empty).
	Origin string `json:"origin,omitempty"`
	// EmptyReason is no_text or no_concepts when Origin is empty.
	EmptyReason string `json:"empty_reason,omitempty"`
	// Digest is a bounded, page-labelled structural outline used by the online
	// mapping pipeline. It is at most DigestMaxChars characters.
	Digest      string   `json:"digest,omitempty"`
	Warnings    []string `json:"warnings,omitempty"`
	Diagnostics []string `json:"diagnostics,omitempty"`
	NeedsOCR    bool     `json:"needs_ocr,omitempty"`
}

// Confidence is the mapping confidence category. The thresholds live in
// mapping.go and are part of the API contract.
type Confidence string

const (
	ConfidenceHigh      Confidence = "high"
	ConfidenceMedium    Confidence = "medium"
	ConfidenceLow       Confidence = "low"
	ConfidenceUnmatched Confidence = "unmatched"
)

// TopicStatus is the student-facing state of one mapping.
type TopicStatus string

const (
	TopicSuggested TopicStatus = "suggested"
	TopicConfirmed TopicStatus = "confirmed"
	TopicRejected  TopicStatus = "rejected"
	TopicUnmatched TopicStatus = "unmatched"
)

// Topic is one editable course topic and its concept/KP mapping.
type Topic struct {
	ID                      string      `json:"id"`
	OriginalName            string      `json:"original_name"`
	Name                    string      `json:"name"`
	SourceLocation          string      `json:"source_location"`
	Parent                  string      `json:"parent,omitempty"`
	Level                   int         `json:"level,omitempty"`
	ConceptID               string      `json:"concept_id,omitempty"`
	ConceptLabel            string      `json:"concept_label,omitempty"`
	KPOrdinals              []int       `json:"kp_ordinals,omitempty"`
	Confidence              Confidence  `json:"confidence"`
	Rationale               string      `json:"rationale"`
	Status                  TopicStatus `json:"status"`
	StudentConfirmed        bool        `json:"student_confirmed"`
	DirectPrerequisites     []string    `json:"direct_prerequisites,omitempty"`
	TransitivePrerequisites []string    `json:"transitive_prerequisites,omitempty"`
	Supporting              []string    `json:"supporting,omitempty"`
	Mentions                int         `json:"mentions,omitempty"`
	Evidence                string      `json:"evidence,omitempty"`
	Suggested               []Candidate `json:"suggested,omitempty"`
}

// CourseMap is the student-owned, editable overlay. It is separate from the
// extraction document so edits never overwrite the original parse.
type CourseMap struct {
	ID          string     `json:"id"`
	DocumentID  string     `json:"document_id"`
	StudentID   string     `json:"-"`
	Meta        CourseMeta `json:"meta"`
	Topics      []Topic    `json:"topics"`
	Status      string     `json:"status"`
	Origin      string     `json:"origin,omitempty"`
	EmptyReason string     `json:"empty_reason,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	ConfirmedAt *time.Time `json:"confirmed_at,omitempty"`
	// Warnings, Diagnostics and NeedsOCR are copied from the immutable
	// extraction so the learner sees what the parser could not do. They are
	// never stored on the map itself.
	Warnings    []string `json:"warnings,omitempty"`
	Diagnostics []string `json:"diagnostics,omitempty"`
	NeedsOCR    bool     `json:"needs_ocr,omitempty"`
}

// PlanItemKind is the recommended activity.
type PlanItemKind string

const (
	PlanLearn    PlanItemKind = "learn"
	PlanPractice PlanItemKind = "practice"
	PlanReview   PlanItemKind = "review"
)

// PlanItem is one dated recommendation. Completion is derived from mastery and
// review evidence; the learner does not tick it by hand.
type PlanItem struct {
	ID                 string       `json:"id"`
	PlanID             string       `json:"plan_id"`
	ConceptID          string       `json:"concept_id"`
	TopicID            string       `json:"topic_id,omitempty"`
	Title              string       `json:"title"`
	Kind               PlanItemKind `json:"kind"`
	PrerequisiteStatus string       `json:"prerequisite_status"`
	MasteryStatus      string       `json:"mastery_status"`
	Minutes            int          `json:"minutes"`
	TargetDate         string       `json:"target_date,omitempty"`
	Position           int          `json:"position"`
	Part               int          `json:"part,omitempty"`
	Parts              int          `json:"parts,omitempty"`
	UnscheduledReason  string       `json:"unscheduled_reason,omitempty"`
	CompletedAt        *time.Time   `json:"completed_at,omitempty"`
	Href               string       `json:"href"`
}

// PlanSummary is deliberately descriptive, not a probability of passing.
type PlanSummary struct {
	TotalItems       int `json:"total_items"`
	CompletedItems   int `json:"completed_items"`
	LearnItems       int `json:"learn_items"`
	PracticeItems    int `json:"practice_items"`
	ReviewItems      int `json:"review_items"`
	BlockedItems     int `json:"blocked_items"`
	UnscheduledItems int `json:"unscheduled_items"`
	InProgressItems  int `json:"in_progress_items"`
	EstimatedMinutes int `json:"estimated_minutes"`
}

// PlanFeasibility describes whether the remaining workload fits before the
// exam. It is descriptive and never a pass probability.
type PlanFeasibility struct {
	Status             string   `json:"status"` // feasible | feasible_with_warnings | infeasible | no_deadline
	Reason             string   `json:"reason"`
	AvailableStudyDays int      `json:"available_study_days"`
	CapacityMinutes    int      `json:"capacity_minutes"`
	RequiredMinutes    int      `json:"required_minutes"`
	ScheduledMinutes   int      `json:"scheduled_minutes"`
	UnscheduledMinutes int      `json:"unscheduled_minutes"`
	Warnings           []string `json:"warnings,omitempty"`
}

// Plan is one revision of a course-specific study programme.
type Plan struct {
	ID             string          `json:"id"`
	MapID          string          `json:"map_id"`
	StudentID      string          `json:"-"`
	Revision       int             `json:"revision"`
	ExamDate       string          `json:"exam_date,omitempty"`
	DailyMinutes   int             `json:"daily_minutes"`
	Items          []PlanItem      `json:"items"`
	Summary        PlanSummary     `json:"summary"`
	Feasibility    PlanFeasibility `json:"feasibility"`
	IdempotencyKey string          `json:"idempotency_key,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

// PlanRevision records what changed and why, without overwriting the previous
// plan.
type PlanRevision struct {
	ID        string    `json:"id"`
	PlanID    string    `json:"plan_id"`
	Revision  int       `json:"revision"`
	Reason    string    `json:"reason"`
	Snapshot  string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
}

// DiagnosticRef links a course map to an existing diagnostic session.
type DiagnosticRef struct {
	ID          string     `json:"id"`
	MapID       string     `json:"map_id"`
	SessionID   string     `json:"session_id"`
	Status      string     `json:"status"`
	Report      string     `json:"-"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// Readiness separates coverage, mastery, retention and coverage gaps. It never
// presents one number as a probability of passing.
type Readiness struct {
	Level              string `json:"level"`
	CoveragePercent    int    `json:"coverage_percent"`
	MasteryPercent     int    `json:"mastery_percent"`
	RetentionPercent   int    `json:"retention_percent"`
	UnmatchedTopics    int    `json:"unmatched_topics"`
	Evidence           string `json:"evidence"`
	EvidenceSufficient bool   `json:"evidence_sufficient"`
}

// DiagnosticSummary is the stored course-map diagnostic evidence. The report is
// the learner's own diagnostic report, not an answer key.
type DiagnosticSummary struct {
	CompletedAt *time.Time      `json:"completed_at,omitempty"`
	Report      json.RawMessage `json:"report,omitempty"`
}

// Dashboard is the course workspace payload.
type Dashboard struct {
	Map               CourseMap          `json:"map"`
	Plan              *Plan              `json:"plan,omitempty"`
	Readiness         Readiness          `json:"readiness"`
	Unmatched         []Topic            `json:"unmatched"`
	WeakPrerequisites []WeakConcept      `json:"weak_prerequisites"`
	DueReviews        int                `json:"due_reviews"`
	Diagnostic        *DiagnosticSummary `json:"diagnostic,omitempty"`
}

// WeakConcept names a prerequisite that is not mastered.
type WeakConcept struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Status string `json:"status"`
}
