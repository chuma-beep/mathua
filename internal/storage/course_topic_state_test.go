package storage

import (
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/coursemapper"
)

func TestSetCourseTopicStateTouchesOneOwnerScopedRow(t *testing.T) {
	store := newSQLiteStore(t)
	owner, err := store.CreateStudent("topic state owner")
	if err != nil {
		t.Fatal(err)
	}
	other, err := store.CreateStudent("topic state other")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	cm := store.CourseMapper()
	doc := CourseDocument{
		ID: "doc-state", StudentID: owner.ID, Filename: "syllabus.md",
		ContentType: "text/markdown", SizeBytes: 4, SHA256: "sha",
		Status: CourseDocumentImported, Original: []byte{},
		CreatedAt: now, UpdatedAt: now,
	}
	if err := cm.CreateCourseDocument(doc); err != nil {
		t.Fatal(err)
	}
	m := CourseMapRecord{
		ID: "map-state", StudentID: owner.ID, DocumentID: doc.ID,
		MetaJSON: "{}", DailyMinutes: 30, Status: "draft", CreatedAt: now, UpdatedAt: now,
	}
	topics := []CourseTopicRecord{
		{ID: "topic-a", MapID: m.ID, OriginalName: "Limits", Name: "Limits", ConceptID: "a", Confidence: "high", Status: string(coursemapper.TopicSuggested)},
		{ID: "topic-b", MapID: m.ID, OriginalName: "Series", Name: "Series", ConceptID: "a", Confidence: "high", Status: string(coursemapper.TopicSuggested)},
	}
	if err := cm.CreateCourseMap(m, topics); err != nil {
		t.Fatal(err)
	}

	at := now.Add(time.Minute)
	if err := cm.SetCourseTopicState(owner.ID, m.ID, "topic-a", string(coursemapper.TopicConfirmed), true, at); err != nil {
		t.Fatalf("set state: %v", err)
	}
	_, got, err := cm.GetCourseMap(owner.ID, m.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, topic := range got {
		switch topic.ID {
		case "topic-a":
			if topic.Status != string(coursemapper.TopicConfirmed) || !topic.StudentConfirmed {
				t.Fatalf("topic-a = %s/%v, want confirmed/true", topic.Status, topic.StudentConfirmed)
			}
		case "topic-b":
			if topic.Status != string(coursemapper.TopicSuggested) || topic.StudentConfirmed {
				t.Fatalf("topic-b changed with topic-a: %s/%v", topic.Status, topic.StudentConfirmed)
			}
		}
	}

	if err := cm.SetCourseTopicState(other.ID, m.ID, "topic-a", string(coursemapper.TopicRejected), false, at); err == nil {
		t.Fatal("another learner changed the topic")
	}
	if err := cm.SetCourseTopicState(owner.ID, m.ID, "missing", string(coursemapper.TopicConfirmed), true, at); err == nil {
		t.Fatal("an unknown topic was accepted")
	}
}

func TestSetCourseTopicStatePostgresParity(t *testing.T) {
	store := newPostgresStore(t)
	owner, err := store.CreateStudent("topic state pg owner " + time.Now().UTC().Format("20060102150405.000000000"))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	cm := store.CourseMapper()
	doc := CourseDocument{
		ID: "pg-doc-state-" + owner.ID, StudentID: owner.ID, Filename: "s.md",
		ContentType: "text/markdown", SizeBytes: 1, SHA256: "s",
		Status: CourseDocumentImported, Original: []byte{},
		CreatedAt: now, UpdatedAt: now,
	}
	if err := cm.CreateCourseDocument(doc); err != nil {
		t.Fatal(err)
	}
	m := CourseMapRecord{
		ID: "pg-map-state-" + owner.ID, StudentID: owner.ID, DocumentID: doc.ID,
		MetaJSON: "{}", DailyMinutes: 30, Status: "draft", CreatedAt: now, UpdatedAt: now,
	}
	if err := cm.CreateCourseMap(m, []CourseTopicRecord{
		{ID: "pg-topic-state-" + owner.ID, MapID: m.ID, OriginalName: "Limits", Name: "Limits", ConceptID: "a", Confidence: "high", Status: string(coursemapper.TopicSuggested)},
	}); err != nil {
		t.Fatal(err)
	}
	if err := cm.SetCourseTopicState(owner.ID, m.ID, "pg-topic-state-"+owner.ID, string(coursemapper.TopicConfirmed), true, now); err != nil {
		t.Fatalf("set state: %v", err)
	}
	_, topics, err := cm.GetCourseMap(owner.ID, m.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(topics) != 1 || topics[0].Status != string(coursemapper.TopicConfirmed) || !topics[0].StudentConfirmed {
		t.Fatalf("postgres topic state = %+v", topics)
	}
}

// TestSetCourseTopicsStateIsAtomic proves a bulk approval is one decision: the
// rows it names move together, and a single unknown topic rolls the whole set
// back so a learner is never told they decided something half of which applied.
func TestSetCourseTopicsStateIsAtomic(t *testing.T) {
	store := newSQLiteStore(t)
	owner, err := store.CreateStudent("bulk state owner")
	if err != nil {
		t.Fatal(err)
	}
	other, err := store.CreateStudent("bulk state other")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	cm := store.CourseMapper()
	doc := CourseDocument{
		ID: "doc-bulk", StudentID: owner.ID, Filename: "syllabus.md",
		ContentType: "text/markdown", SizeBytes: 4, SHA256: "sha",
		Status: CourseDocumentImported, Original: []byte{},
		CreatedAt: now, UpdatedAt: now,
	}
	if err := cm.CreateCourseDocument(doc); err != nil {
		t.Fatal(err)
	}
	m := CourseMapRecord{
		ID: "map-bulk", StudentID: owner.ID, DocumentID: doc.ID,
		MetaJSON: "{}", DailyMinutes: 30, Status: "draft", CreatedAt: now, UpdatedAt: now,
	}
	topics := []CourseTopicRecord{
		{ID: "bulk-a", MapID: m.ID, OriginalName: "Limits", Name: "Limits", ConceptID: "a", Confidence: "high", Status: string(coursemapper.TopicSuggested)},
		{ID: "bulk-b", MapID: m.ID, OriginalName: "Series", Name: "Series", ConceptID: "a", Confidence: "high", Status: string(coursemapper.TopicSuggested)},
		{ID: "bulk-c", MapID: m.ID, OriginalName: "Derivatives", Name: "Derivatives", ConceptID: "a", Confidence: "high", Status: string(coursemapper.TopicSuggested)},
	}
	if err := cm.CreateCourseMap(m, topics); err != nil {
		t.Fatal(err)
	}
	confirmed := func(id string) CourseTopicStateUpdate {
		return CourseTopicStateUpdate{TopicID: id, Status: string(coursemapper.TopicConfirmed), StudentConfirmed: true}
	}

	if err := cm.SetCourseTopicsState(owner.ID, m.ID, []CourseTopicStateUpdate{confirmed("bulk-a"), confirmed("bulk-b")}, now); err != nil {
		t.Fatalf("bulk apply: %v", err)
	}
	_, got, err := cm.GetCourseMap(owner.ID, m.ID)
	if err != nil {
		t.Fatal(err)
	}
	states := map[string]string{}
	for _, topic := range got {
		states[topic.ID] = topic.Status
	}
	if states["bulk-a"] != string(coursemapper.TopicConfirmed) || states["bulk-b"] != string(coursemapper.TopicConfirmed) {
		t.Fatalf("bulk apply states = %v", states)
	}
	if states["bulk-c"] != string(coursemapper.TopicSuggested) {
		t.Fatalf("an unnamed topic moved: %v", states)
	}

	// A missing topic in the set must roll back the rows before it.
	if err := cm.SetCourseTopicsState(owner.ID, m.ID, []CourseTopicStateUpdate{confirmed("bulk-c"), confirmed("missing")}, now); err == nil {
		t.Fatal("an unknown topic was accepted")
	}
	_, got, err = cm.GetCourseMap(owner.ID, m.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, topic := range got {
		if topic.ID == "bulk-c" && topic.Status != string(coursemapper.TopicSuggested) {
			t.Fatalf("bulk-c changed despite a failed set: %+v", topic)
		}
	}

	// Another learner owns none of it.
	if err := cm.SetCourseTopicsState(other.ID, m.ID, []CourseTopicStateUpdate{confirmed("bulk-c")}, now); err == nil {
		t.Fatal("another learner applied a bulk change")
	}
	// The set is bounded and cannot repeat a topic.
	nine := make([]CourseTopicStateUpdate, 0, 9)
	for i := 0; i < 9; i++ {
		nine = append(nine, confirmed("bulk-a"))
	}
	if err := cm.SetCourseTopicsState(owner.ID, m.ID, nine, now); err == nil {
		t.Fatal("nine updates were accepted")
	}
	if err := cm.SetCourseTopicsState(owner.ID, m.ID, []CourseTopicStateUpdate{confirmed("bulk-a"), confirmed("bulk-a")}, now); err == nil {
		t.Fatal("a duplicated topic was accepted")
	}
}

func TestSetCourseTopicsStatePostgresParity(t *testing.T) {
	store := newPostgresStore(t)
	owner, err := store.CreateStudent("bulk pg owner " + time.Now().UTC().Format("20060102150405.000000000"))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	cm := store.CourseMapper()
	doc := CourseDocument{
		ID: "pg-doc-bulk-" + owner.ID, StudentID: owner.ID, Filename: "s.md",
		ContentType: "text/markdown", SizeBytes: 1, SHA256: "s",
		Status: CourseDocumentImported, Original: []byte{},
		CreatedAt: now, UpdatedAt: now,
	}
	if err := cm.CreateCourseDocument(doc); err != nil {
		t.Fatal(err)
	}
	m := CourseMapRecord{
		ID: "pg-map-bulk-" + owner.ID, StudentID: owner.ID, DocumentID: doc.ID,
		MetaJSON: "{}", DailyMinutes: 30, Status: "draft", CreatedAt: now, UpdatedAt: now,
	}
	if err := cm.CreateCourseMap(m, []CourseTopicRecord{
		{ID: "pg-bulk-a-" + owner.ID, MapID: m.ID, OriginalName: "Limits", Name: "Limits", ConceptID: "a", Confidence: "high", Status: string(coursemapper.TopicSuggested)},
		{ID: "pg-bulk-b-" + owner.ID, MapID: m.ID, OriginalName: "Series", Name: "Series", ConceptID: "a", Confidence: "high", Status: string(coursemapper.TopicSuggested)},
	}); err != nil {
		t.Fatal(err)
	}
	if err := cm.SetCourseTopicsState(owner.ID, m.ID, []CourseTopicStateUpdate{
		{TopicID: "pg-bulk-a-" + owner.ID, Status: string(coursemapper.TopicConfirmed), StudentConfirmed: true},
		{TopicID: "pg-bulk-b-" + owner.ID, Status: string(coursemapper.TopicRejected)},
	}, now); err != nil {
		t.Fatalf("postgres bulk apply: %v", err)
	}
	_, topics, err := cm.GetCourseMap(owner.ID, m.ID)
	if err != nil {
		t.Fatal(err)
	}
	states := map[string]string{}
	for _, topic := range topics {
		states[topic.ID] = topic.Status
	}
	if states["pg-bulk-a-"+owner.ID] != string(coursemapper.TopicConfirmed) || states["pg-bulk-b-"+owner.ID] != string(coursemapper.TopicRejected) {
		t.Fatalf("postgres bulk states = %v", states)
	}
}
