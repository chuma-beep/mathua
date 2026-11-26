package engine

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/storage"
)

// restartSession is the hand-off between the serving process and the verifying
// one. The ids are the only thing the second process may learn from the first;
// everything else has to come back from the database.
type restartSession struct {
	StudentID       string `json:"student_id"`
	SessionID       string `json:"session_id"`
	AttemptID       string `json:"attempt_id"`
	ItemGradingType string `json:"item_grading_type"`
}

func restartProofDAG(t *testing.T) *concepts.DAG {
	t.Helper()
	dag, err := concepts.Build([]concepts.Concept{
		{ID: "p", Label: "P", Domain: "d", GradingType: "numeric", Prerequisites: []string{},
			MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
	})
	if err != nil {
		t.Fatalf("build restart DAG: %v", err)
	}
	return dag
}

func restartProofRegistry(t *testing.T, envelope string) *generator.Registry {
	t.Helper()
	reg := generator.NewRegistry()
	if err := reg.Register("p", &proofItemGen{envelope: envelope}); err != nil {
		t.Fatalf("register proof generator: %v", err)
	}
	return reg
}

// TestProcessRestartHelper is the serving half of the restart test. It is a
// separate OS process: the parent test re-executes this test binary with
// MATHUA_RESTART_HELPER=1, this process opens a file-backed SQLite database,
// serves one proof item on a numeric concept and exits. The parent then opens
// the same file with a fresh engine, which is the only way to exercise
// rehydration after the process that held the in-memory session is gone.
func TestProcessRestartHelper(t *testing.T) {
	if os.Getenv("MATHUA_RESTART_HELPER") != "1" {
		t.Skip("helper process only; run through TestItemGradingTypeSurvivesARealProcessRestart")
	}
	dbPath := os.Getenv("MATHUA_RESTART_DB")
	outPath := os.Getenv("MATHUA_RESTART_OUT")
	if dbPath == "" || outPath == "" {
		t.Fatal("restart helper needs MATHUA_RESTART_DB and MATHUA_RESTART_OUT")
	}

	envelope := proofTestEnvelope(t)
	store, err := storage.NewSQLiteStore(dbPath)
	if err != nil {
		t.Fatalf("open file store: %v", err)
	}
	defer store.Close()
	e := New(store, restartProofDAG(t), restartProofRegistry(t, envelope), nil, nil)
	defer e.Close()

	st, err := e.CreateStudent("restart-mixed")
	if err != nil {
		t.Fatalf("create student: %v", err)
	}
	sess, err := e.repo.CreateSession(st.ID)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	q, err := e.NextQuestion(sess.ID, st.ID)
	if err != nil {
		t.Fatalf("serve question: %v", err)
	}
	if q == nil || q.Proof == nil {
		t.Fatalf("serving process did not receive a proof item: %+v", q)
	}
	rec, err := e.repo.GetActiveSession(sess.ID)
	if err != nil {
		t.Fatalf("read active session before exit: %v", err)
	}
	if rec == nil || rec.ItemGradingType != "proof" {
		t.Fatalf("serving process did not persist the item type: %+v", rec)
	}
	data, err := json.Marshal(restartSession{
		StudentID:       st.ID,
		SessionID:       sess.ID,
		AttemptID:       q.AttemptID,
		ItemGradingType: rec.ItemGradingType,
	})
	if err != nil {
		t.Fatalf("encode restart hand-off: %v", err)
	}
	if err := os.WriteFile(outPath, data, 0o600); err != nil {
		t.Fatalf("write restart hand-off: %v", err)
	}
}

// TestItemGradingTypeSurvivesARealProcessRestart proves the durable column at
// the boundary that matters: the process that served the question has exited,
// and a new engine opens the file store with no in-memory state. A mixed
// numeric concept serving a proof item must still report and grade proof.
func TestItemGradingTypeSurvivesARealProcessRestart(t *testing.T) {
	if os.Getenv("MATHUA_RESTART_HELPER") == "1" {
		t.Skip("serving half runs as TestProcessRestartHelper")
	}
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "restart.db")
	outPath := filepath.Join(dir, "session.json")

	cmd := exec.Command(os.Args[0],
		"-test.run=^TestProcessRestartHelper$",
		"-test.v",
		"-test.timeout=90s",
	)
	cmd.Env = append(os.Environ(),
		"MATHUA_RESTART_HELPER=1",
		"MATHUA_RESTART_DB="+dbPath,
		"MATHUA_RESTART_OUT="+outPath,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("serving process failed: %v\n%s", err, out)
	}

	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read restart hand-off: %v", err)
	}
	var handoff restartSession
	if err := json.Unmarshal(raw, &handoff); err != nil {
		t.Fatalf("decode restart hand-off: %v", err)
	}
	if handoff.ItemGradingType != "proof" {
		t.Fatalf("serving process handed off item type %q, want proof", handoff.ItemGradingType)
	}

	// A new process opens the file the serving process closed. No activeSession
	// survives, so GetCurrentQuestion and SubmitAnswer must rehydrate from the
	// row the first process wrote.
	store, err := storage.NewSQLiteStore(dbPath)
	if err != nil {
		t.Fatalf("open file store in verifying process: %v", err)
	}
	defer store.Close()
	e := New(store, restartProofDAG(t), restartProofRegistry(t, proofTestEnvelope(t)), nil, nil)
	defer e.Close()

	rec, err := e.repo.GetActiveSession(handoff.SessionID)
	if err != nil {
		t.Fatalf("read active session in verifying process: %v", err)
	}
	if rec == nil || rec.ItemGradingType != "proof" {
		t.Fatalf("rehydrated row item grading type = %+v, want proof", rec)
	}
	current, err := e.GetCurrentQuestion(handoff.SessionID, handoff.StudentID)
	if err != nil {
		t.Fatalf("rehydrate current question: %v", err)
	}
	if current == nil || current.GradingType != "proof" {
		t.Fatalf("rehydrated question grading type = %+v, want proof", current)
	}
	if current.Proof == nil || len(current.Proof.Steps) != 3 {
		t.Fatalf("rehydrated question lost its public proof payload: %+v", current)
	}
	res, err := e.SubmitAnswer(handoff.SessionID, handoff.StudentID, handoff.AttemptID,
		proofTestSubmission(t, "s1", "s2"), 5.0)
	if err != nil {
		t.Fatalf("grade across the restart boundary: %v", err)
	}
	if !res.Correct || res.Ungraded || res.Score != 1 {
		t.Fatalf("proof was not graded by the proof grader after restart: %+v", res)
	}
	if res.ExpectedAnswer != "" {
		t.Fatalf("restarted response leaked the envelope: %q", res.ExpectedAnswer)
	}
}
