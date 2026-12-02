package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/approvals"
	"github.com/chuma-beep/mathua/internal/audit"
	"github.com/chuma-beep/mathua/internal/auth"
	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/coursemapper"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/integrations"
	"github.com/chuma-beep/mathua/internal/storage"
)

func newApprovalServer(t *testing.T) (*Server, *storage.SQLiteStore, *approvals.Service) {
	t.Helper()
	d, err := concepts.Build([]concepts.Concept{{
		ID: "a", Label: "A", Domain: "d", GradingType: "numeric",
		Prerequisites:    []string{},
		MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60},
	}})
	if err != nil {
		t.Fatal(err)
	}
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	reg := generator.NewRegistry()
	reg.Register("a", &testGen{})
	service, err := approvals.NewService(store.Approvals(), CourseTopicExecutors(store.CourseMapper()))
	if err != nil {
		t.Fatal(err)
	}
	recorder, err := audit.NewRecorder(store.AuditEvents())
	if err != nil {
		t.Fatal(err)
	}
	srv := New(engine.New(store, d, reg, nil, nil), store, auth.New(store), WithApprovals(service), WithAudit(recorder))
	return srv, store, service
}

// seedApprovalMap writes one imported course document, one map and two topics.
func seedApprovalMap(t *testing.T, store *storage.SQLiteStore, studentID string) (mapID, topicA, topicB string) {
	t.Helper()
	now := time.Now().UTC()
	cm := store.CourseMapper()
	doc := storage.CourseDocument{
		ID: "doc-approval", StudentID: studentID, Filename: "syllabus.md",
		ContentType: "text/markdown", SizeBytes: 4, SHA256: "sha",
		Status: storage.CourseDocumentImported, Original: []byte{},
		CreatedAt: now, UpdatedAt: now,
	}
	if err := cm.CreateCourseDocument(doc); err != nil {
		t.Fatal(err)
	}
	m := storage.CourseMapRecord{
		ID: "map-approval", StudentID: studentID, DocumentID: doc.ID,
		MetaJSON: "{}", DailyMinutes: 30, Status: "draft", CreatedAt: now, UpdatedAt: now,
	}
	topics := []storage.CourseTopicRecord{
		{ID: "topic-1", MapID: m.ID, OriginalName: "Limits", Name: "Limits", ConceptID: "a", ConceptLabel: "A", Confidence: "high", Status: string(coursemapper.TopicSuggested)},
		{ID: "topic-2", MapID: m.ID, OriginalName: "Series", Name: "Series", ConceptID: "a", ConceptLabel: "A", Confidence: "high", Status: string(coursemapper.TopicSuggested)},
	}
	if err := cm.CreateCourseMap(m, topics); err != nil {
		t.Fatal(err)
	}
	return m.ID, "topic-1", "topic-2"
}

func approvalPayload(t *testing.T, mapID, topicID string) []byte {
	t.Helper()
	raw, err := json.Marshal(map[string]string{"map_id": mapID, "topic_id": topicID})
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func proposeTopicChange(t *testing.T, service *approvals.Service, studentID, kind, mapID, topicID string) approvals.Proposal {
	t.Helper()
	proposal, err := service.Propose(context.Background(), approvals.ProposeRequest{
		StudentID:  studentID,
		Kind:       approvals.Kind(kind),
		TargetType: "course_topic",
		TargetID:   topicID,
		Summary:    "Confirm Limits as a topic",
		Changes: []approvals.Change{
			{Field: "status", Before: string(coursemapper.TopicSuggested), After: string(coursemapper.TopicConfirmed)},
		},
		Payload:    approvalPayload(t, mapID, topicID),
		ProposedBy: "learner",
	})
	if err != nil {
		t.Fatal(err)
	}
	return *proposal
}

func approvalRequest(method, path, studentID string) *http.Request {
	req := httptest.NewRequest(method, path, nil)
	return req.WithContext(context.WithValue(req.Context(), authStudentKey{}, studentID))
}

func topicState(t *testing.T, store *storage.SQLiteStore, studentID, mapID, topicID string) storage.CourseTopicRecord {
	t.Helper()
	_, topics, err := store.CourseMapper().GetCourseMap(studentID, mapID)
	if err != nil {
		t.Fatal(err)
	}
	for _, topic := range topics {
		if topic.ID == topicID {
			return topic
		}
	}
	t.Fatalf("topic %s is missing from the map", topicID)
	return storage.CourseTopicRecord{}
}

func TestApprovalsListAndApproveApplyOneTopic(t *testing.T) {
	srv, store, service := newApprovalServer(t)
	student, err := store.CreateStudent("approval learner")
	if err != nil {
		t.Fatal(err)
	}
	mapID, topicA, topicB := seedApprovalMap(t, store, student.ID)
	proposal := proposeTopicChange(t, service, student.ID, string(approvals.KindCourseTopicConfirm), mapID, topicA)

	list := httptest.NewRecorder()
	srv.handleApprovalsList(list, approvalRequest(http.MethodGet, "/api/approvals", student.ID))
	if list.Code != http.StatusOK {
		t.Fatalf("list: %d %s", list.Code, list.Body.String())
	}
	var listed struct {
		Proposals []proposalResponse `json:"proposals"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed.Proposals) != 1 || listed.Proposals[0].ID != proposal.ID {
		t.Fatalf("listed proposals = %+v", listed.Proposals)
	}
	if listed.Proposals[0].Summary == "" || len(listed.Proposals[0].Changes) != 1 {
		t.Fatalf("proposal detail missing: %+v", listed.Proposals[0])
	}
	if strings.Contains(list.Body.String(), "payload") || strings.Contains(list.Body.String(), string(proposal.Payload)) {
		t.Fatalf("list exposed the executor payload: %s", list.Body.String())
	}

	approve := httptest.NewRecorder()
	srv.handleApprovalsRoute(approve, approvalRequest(http.MethodPost, "/api/approvals/"+proposal.ID+"/approve", student.ID))
	if approve.Code != http.StatusOK {
		t.Fatalf("approve: %d %s", approve.Code, approve.Body.String())
	}
	var decided struct {
		Proposal proposalResponse `json:"proposal"`
	}
	if err := json.Unmarshal(approve.Body.Bytes(), &decided); err != nil {
		t.Fatal(err)
	}
	if decided.Proposal.Status != string(approvals.StatusApproved) || decided.Proposal.DecidedAt == nil {
		t.Fatalf("decided proposal = %+v", decided.Proposal)
	}
	if got := topicState(t, store, student.ID, mapID, topicA); got.Status != string(coursemapper.TopicConfirmed) || !got.StudentConfirmed {
		t.Fatalf("approved topic = %s/%v", got.Status, got.StudentConfirmed)
	}
	if got := topicState(t, store, student.ID, mapID, topicB); got.Status != string(coursemapper.TopicSuggested) {
		t.Fatalf("the other topic changed: %s", got.Status)
	}

	again := httptest.NewRecorder()
	srv.handleApprovalsRoute(again, approvalRequest(http.MethodPost, "/api/approvals/"+proposal.ID+"/approve", student.ID))
	if again.Code != http.StatusConflict {
		t.Fatalf("second approve = %d %s", again.Code, again.Body.String())
	}

	recorder, err := audit.NewRecorder(store.AuditEvents())
	if err != nil {
		t.Fatal(err)
	}
	events, err := recorder.List(context.Background(), student.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	var approvalsAudit []audit.Event
	for _, event := range events {
		if strings.HasPrefix(event.Action, "approval.") {
			approvalsAudit = append(approvalsAudit, event)
		}
	}
	if len(approvalsAudit) != 2 {
		t.Fatalf("approval audit = %+v", approvalsAudit)
	}
	var okEvents int
	for _, event := range approvalsAudit {
		if event.Action != "approval.approve" {
			t.Fatalf("unexpected action %s", event.Action)
		}
		if event.Outcome == "ok" {
			okEvents++
		}
	}
	if okEvents != 1 {
		t.Fatalf("approval audit did not record exactly one applied change: %+v", approvalsAudit)
	}
	for _, event := range approvalsAudit {
		raw, _ := json.Marshal(event)
		if strings.Contains(string(raw), "Limits") || strings.Contains(string(raw), "topic-1") {
			t.Fatalf("audit stored content: %s", raw)
		}
	}
}

func TestApprovalRejectAppliesNothing(t *testing.T) {
	srv, store, service := newApprovalServer(t)
	student, err := store.CreateStudent("reject learner")
	if err != nil {
		t.Fatal(err)
	}
	mapID, topicA, _ := seedApprovalMap(t, store, student.ID)
	proposal := proposeTopicChange(t, service, student.ID, string(approvals.KindCourseTopicReject), mapID, topicA)

	rec := httptest.NewRecorder()
	srv.handleApprovalsRoute(rec, approvalRequest(http.MethodPost, "/api/approvals/"+proposal.ID+"/reject", student.ID))
	if rec.Code != http.StatusOK {
		t.Fatalf("reject: %d %s", rec.Code, rec.Body.String())
	}
	if got := topicState(t, store, student.ID, mapID, topicA); got.Status != string(coursemapper.TopicSuggested) || got.StudentConfirmed {
		t.Fatalf("a rejected proposal changed the topic: %s/%v", got.Status, got.StudentConfirmed)
	}
}

func TestApprovalIsOwnerScopedAndPausedIsFailClosed(t *testing.T) {
	srv, store, service := newApprovalServer(t)
	owner, err := store.CreateStudent("approval owner")
	if err != nil {
		t.Fatal(err)
	}
	other, err := store.CreateStudent("approval other")
	if err != nil {
		t.Fatal(err)
	}
	mapID, topicA, _ := seedApprovalMap(t, store, owner.ID)
	proposal := proposeTopicChange(t, service, owner.ID, string(approvals.KindCourseTopicConfirm), mapID, topicA)

	cross := httptest.NewRecorder()
	srv.handleApprovalsRoute(cross, approvalRequest(http.MethodPost, "/api/approvals/"+proposal.ID+"/approve", other.ID))
	if cross.Code != http.StatusNotFound {
		t.Fatalf("cross-learner approve = %d %s", cross.Code, cross.Body.String())
	}
	if got := topicState(t, store, owner.ID, mapID, topicA); got.Status != string(coursemapper.TopicSuggested) {
		t.Fatalf("a foreign approval changed the topic: %s", got.Status)
	}

	pauseFile := filepath.Join(t.TempDir(), "paused")
	if err := os.WriteFile(pauseFile, []byte("paused"), 0o600); err != nil {
		t.Fatal(err)
	}
	srv.killSwitch = integrations.NewKillSwitch(pauseFile)
	paused := httptest.NewRecorder()
	srv.handleApprovalsRoute(paused, approvalRequest(http.MethodPost, "/api/approvals/"+proposal.ID+"/approve", owner.ID))
	if paused.Code != http.StatusServiceUnavailable {
		t.Fatalf("paused approve = %d %s", paused.Code, paused.Body.String())
	}
	if got := topicState(t, store, owner.ID, mapID, topicA); got.Status != string(coursemapper.TopicSuggested) {
		t.Fatalf("a paused approval changed the topic: %s", got.Status)
	}
}

func TestApprovalRefusesToConfirmAnUnmatchedTopic(t *testing.T) {
	srv, store, service := newApprovalServer(t)
	student, err := store.CreateStudent("unmatched learner")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	cm := store.CourseMapper()
	doc := storage.CourseDocument{ID: "doc-unmatched", StudentID: student.ID, Filename: "s.md", ContentType: "text/markdown", SizeBytes: 1, SHA256: "s", Status: storage.CourseDocumentImported, Original: []byte{}, CreatedAt: now, UpdatedAt: now}
	if err := cm.CreateCourseDocument(doc); err != nil {
		t.Fatal(err)
	}
	m := storage.CourseMapRecord{ID: "map-unmatched", StudentID: student.ID, DocumentID: doc.ID, MetaJSON: "{}", DailyMinutes: 30, Status: "draft", CreatedAt: now, UpdatedAt: now}
	if err := cm.CreateCourseMap(m, []storage.CourseTopicRecord{
		{ID: "topic-n", MapID: m.ID, OriginalName: "Mystery", Name: "Mystery", Confidence: "unmatched", Status: string(coursemapper.TopicUnmatched)},
	}); err != nil {
		t.Fatal(err)
	}
	proposal := proposeTopicChange(t, service, student.ID, string(approvals.KindCourseTopicConfirm), m.ID, "topic-n")

	rec := httptest.NewRecorder()
	srv.handleApprovalsRoute(rec, approvalRequest(http.MethodPost, "/api/approvals/"+proposal.ID+"/approve", student.ID))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("unmatched confirm = %d %s", rec.Code, rec.Body.String())
	}
	if got := topicState(t, store, student.ID, m.ID, "topic-n"); got.Status != string(coursemapper.TopicUnmatched) {
		t.Fatalf("unmatched topic changed: %s", got.Status)
	}
	pending, err := service.Pending(context.Background(), student.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 1 || pending[0].Status != approvals.StatusPending {
		t.Fatalf("a failed executor did not leave the proposal pending: %+v", pending)
	}
}

func TestApprovalsAreDarkWithoutAService(t *testing.T) {
	srv := testServer(t)
	rec := httptest.NewRecorder()
	srv.handleApprovalsList(rec, approvalRequest(http.MethodGet, "/api/approvals", "s1"))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("dark list = %d %s", rec.Code, rec.Body.String())
	}
}

func TestApprovalRouteRejectsUnknownActions(t *testing.T) {
	srv, store, _ := newApprovalServer(t)
	student, err := store.CreateStudent("route learner")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/api/approvals/abc/delete", "/api/approvals/only-one-part"} {
		rec := httptest.NewRecorder()
		srv.handleApprovalsRoute(rec, approvalRequest(http.MethodPost, path, student.ID))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s = %d %s", path, rec.Code, rec.Body.String())
		}
	}
}

func TestAgentCanProposeButNotApply(t *testing.T) {
	srv, store, service := newApprovalServer(t)
	student, err := store.CreateStudent("agent proposal learner")
	if err != nil {
		t.Fatal(err)
	}
	mapID, topicA, _ := seedApprovalMap(t, store, student.ID)

	proposer := courseProposer{service: service, store: store.CourseMapper()}
	proposal, err := proposer.ProposeCourseTopic(context.Background(), student.ID, mapID, topicA, true)
	if err != nil {
		t.Fatal(err)
	}
	if proposal.ProposedBy != "agent" || proposal.Status != approvals.StatusPending || proposal.Kind != approvals.KindCourseTopicConfirm {
		t.Fatalf("proposal = %+v", proposal)
	}
	if len(proposal.Changes) != 1 || proposal.Changes[0].After != string(coursemapper.TopicConfirmed) {
		t.Fatalf("changes = %+v", proposal.Changes)
	}
	if got := topicState(t, store, student.ID, mapID, topicA); got.Status != string(coursemapper.TopicSuggested) {
		t.Fatalf("a proposal applied itself: %s", got.Status)
	}

	approve := httptest.NewRecorder()
	srv.handleApprovalsRoute(approve, approvalRequest(http.MethodPost, "/api/approvals/"+proposal.ID+"/approve", student.ID))
	if approve.Code != http.StatusOK {
		t.Fatalf("approve: %d %s", approve.Code, approve.Body.String())
	}
	if got := topicState(t, store, student.ID, mapID, topicA); got.Status != string(coursemapper.TopicConfirmed) {
		t.Fatalf("approval did not apply: %s", got.Status)
	}
}

// TestApprovalRenameChangesOnlyTheName proves the second write kind: a rename
// leaves the topic's status, concept match and confirmation flag exactly as the
// learner left them, and a stale proposal that names another topic fails.
func TestApprovalRenameChangesOnlyTheName(t *testing.T) {
	srv, store, service := newApprovalServer(t)
	student, err := store.CreateStudent("rename learner")
	if err != nil {
		t.Fatal(err)
	}
	mapID, topicA, topicB := seedApprovalMap(t, store, student.ID)
	before := topicState(t, store, student.ID, mapID, topicA)

	proposer := courseProposer{service: service, store: store.CourseMapper()}
	proposal, err := proposer.ProposeCourseTopicRename(context.Background(), student.ID, mapID, topicA, "Limits and continuity")
	if err != nil {
		t.Fatal(err)
	}
	if proposal.Kind != approvals.KindCourseTopicRename || proposal.ProposedBy != "agent" || proposal.Status != approvals.StatusPending {
		t.Fatalf("proposal = %+v", proposal)
	}
	if len(proposal.Changes) != 1 || proposal.Changes[0].Field != "name" || proposal.Changes[0].After != "Limits and continuity" {
		t.Fatalf("changes = %+v", proposal.Changes)
	}
	if got := topicState(t, store, student.ID, mapID, topicA); got.Name != before.Name {
		t.Fatalf("a proposal renamed the topic before approval: %q", got.Name)
	}

	approve := httptest.NewRecorder()
	srv.handleApprovalsRoute(approve, approvalRequest(http.MethodPost, "/api/approvals/"+proposal.ID+"/approve", student.ID))
	if approve.Code != http.StatusOK {
		t.Fatalf("approve: %d %s", approve.Code, approve.Body.String())
	}
	after := topicState(t, store, student.ID, mapID, topicA)
	if after.Name != "Limits and continuity" {
		t.Fatalf("name = %q", after.Name)
	}
	if after.Status != before.Status || after.StudentConfirmed != before.StudentConfirmed || after.ConceptID != before.ConceptID {
		t.Fatalf("a rename changed more than the name: before %+v after %+v", before, after)
	}
	if sibling := topicState(t, store, student.ID, mapID, topicB); sibling.Name == "Limits and continuity" {
		t.Fatalf("sibling topic was renamed too: %+v", sibling)
	}

	if _, err := proposer.ProposeCourseTopicRename(context.Background(), student.ID, mapID, topicA, "Limits and continuity"); err == nil {
		t.Fatal("a rename to the current name was accepted")
	}
	if _, err := proposer.ProposeCourseTopicRename(context.Background(), student.ID, mapID, topicA, "  "); err == nil {
		t.Fatal("an empty rename was accepted")
	}
}

func TestAgentCannotProposeForAnotherLearner(t *testing.T) {
	_, store, service := newApprovalServer(t)
	owner, err := store.CreateStudent("proposal owner")
	if err != nil {
		t.Fatal(err)
	}
	other, err := store.CreateStudent("proposal other")
	if err != nil {
		t.Fatal(err)
	}
	mapID, topicA, _ := seedApprovalMap(t, store, owner.ID)
	proposer := courseProposer{service: service, store: store.CourseMapper()}
	if _, err := proposer.ProposeCourseTopic(context.Background(), other.ID, mapID, topicA, true); err == nil {
		t.Fatal("another learner's map accepted a proposal")
	}
	pending, err := service.Pending(context.Background(), other.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 0 {
		t.Fatalf("foreign proposals = %+v", pending)
	}
}
