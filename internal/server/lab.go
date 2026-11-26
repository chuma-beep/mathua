package server

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/proof"
)

// The lab is the admin's reproduction bench: search any concept, generate its
// questions at a chosen difficulty, try an answer with the same field the
// learner gets, and see the same verdict the engine would return, without
// writing a single attempt, XP point or mastery update.
//
// It exists because a moderator could previously see a report but not the
// question as served, and "I cannot reproduce it" is not a resolution. The
// replay in the report queue answers one report; the lab answers the next one
// before it is filed, and covers the concepts nobody has reported yet.

type labQuestion struct {
	Question        string `json:"question"`
	Answer          string `json:"answer"`
	Explanation     string `json:"explanation"`
	AnswerHint      string `json:"answer_hint"`
	AnswerInputMode string `json:"answer_input_mode"`
	// Proof is the public payload a structured proof item shows. It is nil for
	// every other kind.
	Proof *proof.PublicItem `json:"proof,omitempty"`
	// ProofRef names the server-side envelope for a proof item. The lab is
	// stateless and normally round-trips the expected answer through the
	// browser, which a proof item cannot do: its answer is the private key. The
	// reference is opaque, bounded and short-lived, and the key never leaves the
	// server.
	ProofRef string `json:"proof_ref,omitempty"`
}

// labProofTTL and labProofMax bound the lab's proof references. The bench is an
// admin tool, so a small in-memory map is enough and a restart only means the
// moderator generates the question again.
const (
	labProofTTL = time.Hour
	labProofMax = 256
)

type labProofEntry struct {
	conceptID string
	envelope  string
	expires   time.Time
}

type labProofStore struct {
	mu    sync.Mutex
	items map[string]labProofEntry
}

func newLabProofStore() *labProofStore {
	return &labProofStore{items: make(map[string]labProofEntry)}
}

// put stores an envelope for one concept and returns an opaque reference, or
// "" when a token could not be read from the system source. The concept id is
// stored with the envelope and checked on retrieval: a reference generated for
// one proof concept must never grade another concept's question.
func (s *labProofStore) put(conceptID, envelope string) string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	id := hex.EncodeToString(b)
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, entry := range s.items {
		if now.After(entry.expires) {
			delete(s.items, key)
		}
	}
	if len(s.items) >= labProofMax {
		var oldest string
		var oldestExp time.Time
		for key, entry := range s.items {
			if oldest == "" || entry.expires.Before(oldestExp) {
				oldest, oldestExp = key, entry.expires
			}
		}
		delete(s.items, oldest)
	}
	s.items[id] = labProofEntry{conceptID: conceptID, envelope: envelope, expires: now.Add(labProofTTL)}
	return id
}

func (s *labProofStore) get(id string) (string, string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.items[id]
	if !ok {
		return "", "", false
	}
	if time.Now().After(entry.expires) {
		delete(s.items, id)
		return "", "", false
	}
	return entry.envelope, entry.conceptID, true
}

// POST /api/admin/lab/generate
// Body: { "concept_id": "...", "count": 3, "difficulty": 0.5 }
//
// The expected answer is included on purpose: this route requires content.read,
// and a moderator cannot judge a question without seeing what it grades to.
// None of it is learner-visible.
func (s *Server) handleAdminLabGenerate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", 405)
		return
	}
	var req struct {
		ConceptID  string  `json:"concept_id"`
		Count      int     `json:"count"`
		Difficulty float64 `json:"difficulty"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, "invalid request", 400)
		return
	}
	conceptID := strings.TrimSpace(req.ConceptID)
	dag := s.eng.GetDAG()
	if dag == nil {
		writeError(w, "curriculum unavailable", 503)
		return
	}
	c := dag.Concept(conceptID)
	if c == nil {
		writeError(w, "unknown concept", 404)
		return
	}
	count := req.Count
	if count < 1 {
		count = 3
	}
	if count > 10 {
		count = 10
	}
	difficulty := req.Difficulty
	if difficulty < 0.05 || difficulty > 1 {
		difficulty = 0.5
	}
	reg := s.eng.GetGeneratorRegistry()
	if reg == nil {
		writeError(w, "generators unavailable", 503)
		return
	}
	problems, err := reg.BatchGenerate(conceptID, count, difficulty)
	if err != nil {
		// A curated-only concept has no generator; that is not a server fault.
		writeError(w, "no generator for this concept", 404)
		return
	}
	format := s.answerFormatOf(conceptID)
	questions := make([]labQuestion, len(problems))
	for i, p := range problems {
		// The item type wins over the concept type, exactly as grading does.
		// An item-level proof on a numeric concept must not fall through to the
		// branch that echoes the expected answer, because that answer is the key.
		env, envErr := proof.ParseEnvelope([]byte(p.Answer))
		parsedEnvelope := envErr == nil
		if parsedEnvelope {
			// Parsing proves the document is an envelope, not that its key is
			// usable. A parseable but inconsistent key is a broken item, and
			// serving a reference to it would hand the moderator an
			// ungradeable question.
			if err := proof.ValidateEnvelope(env); err != nil {
				envErr = err
			}
		}
		// A malformed envelope still carries a private key, so shape alone is
		// enough to keep it out of the answer field.
		isProof := c.GradingType == string(grader.GradingProof) || p.GradingType == string(grader.GradingProof) || parsedEnvelope || engine.IsProofEnvelope(p.Answer)
		itemFormat := format
		if isProof {
			itemFormat = generator.DefaultAnswerFormat(string(grader.GradingProof))
		}
		q := labQuestion{
			Question:        p.Question,
			Explanation:     p.Explanation,
			AnswerHint:      itemFormat.Hint,
			AnswerInputMode: itemFormat.InputMode,
		}
		if isProof {
			if envErr != nil {
				// The moderator is looking at a question nobody can grade. Say so
				// here rather than serve the envelope to the browser.
				writeError(w, "proof item could not be read", 500)
				return
			}
			q.Proof = &env.Public
			q.ProofRef = s.labProofs.put(conceptID, p.Answer)
			if q.ProofRef == "" {
				writeError(w, "proof item could not be stored", 500)
				return
			}
		} else {
			q.Answer = p.Answer
		}
		questions[i] = q
	}
	writeJSON(w, map[string]interface{}{
		"concept_id":        conceptID,
		"concept_name":      c.Label,
		"grading_type":      c.GradingType,
		"answer_hint":       format.Hint,
		"answer_input_mode": format.InputMode,
		"difficulty":        difficulty,
		"questions":         questions,
		"writes":            false,
	})
}

// POST /api/admin/lab/grade
// Body: { "concept_id": "...", "expected": "...", "answer": "..." }
//
// Pure. GradeAnswer reads the generator and the grader and returns a verdict;
// it never enters SubmitAnswer, so no attempt, XP, streak or mastery changes.
// The report replay and the lab share writeGradeResult so the two cannot drift.
func (s *Server) handleAdminLabGrade(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", 405)
		return
	}
	var req struct {
		ConceptID string `json:"concept_id"`
		Expected  string `json:"expected"`
		ProofRef  string `json:"proof_ref"`
		Answer    string `json:"answer"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, "invalid request", 400)
		return
	}
	conceptID := strings.TrimSpace(req.ConceptID)
	expected := strings.TrimSpace(req.Expected)
	answer := strings.TrimSpace(req.Answer)
	proofRef := strings.TrimSpace(req.ProofRef)
	if expected != "" && proofRef != "" {
		// Supplying both would let the caller grade arbitrary expected content
		// under any concept while the bound reference sits unused. A reference
		// is authoritative or absent, never optional.
		writeError(w, "send either expected or proof_ref, not both", 400)
		return
	}
	if proofRef != "" {
		resolved, owner, ok := s.labProofs.get(proofRef)
		if !ok {
			writeError(w, "proof reference expired, generate the question again", 400)
			return
		}
		if owner != conceptID {
			writeError(w, "proof reference belongs to a different concept", 403)
			return
		}
		expected = resolved
	}
	if conceptID == "" || expected == "" || answer == "" {
		writeError(w, "concept_id, expected or proof_ref, and answer are required", 400)
		return
	}
	dag := s.eng.GetDAG()
	if dag == nil || dag.Concept(conceptID) == nil {
		writeError(w, "unknown concept", 404)
		return
	}
	s.writeGradeResult(w, conceptID, expected, answer)
}

// writeGradeResult is the one shape both the report replay and the lab return.
// writes:false is the server stating what it did, so a client can label the
// result "writes nothing" without asserting it on the server's behalf.
func (s *Server) writeGradeResult(w http.ResponseWriter, conceptID, expected, answer string) {
	res := s.eng.GradeAnswer(conceptID, expected, answer)
	format := s.answerFormatOf(conceptID)
	writeJSON(w, map[string]interface{}{
		"correct":           res.Correct,
		"score":             res.Score,
		"feedback":          res.Feedback,
		"diagnosis":         res.Diagnosis,
		"unavailable":       res.Unavailable,
		"graded_answer":     answer,
		"expected":          engine.RedactExpectedAnswer(expected),
		"answer_hint":       format.Hint,
		"answer_input_mode": format.InputMode,
		"writes":            false,
	})
}

// answerFormatIsOverride reports whether a concept's served format differs from
// the default its grading type alone would give. The lab's override table lists
// exactly these, which is the same condition the format guard test checks: a
// concept where the grader and the input disagree is the class of bug that put a
// digits-only keypad in front of "5 R 2".
func (s *Server) answerFormatIsOverride(conceptID, gradingType string) (generator.AnswerFormat, bool) {
	served := s.answerFormatOf(conceptID)
	def := generator.DefaultAnswerFormat(gradingType)
	return served, served != def
}
