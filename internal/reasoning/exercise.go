// Package reasoning serves the Reasoning Lab: original exercises that ask a
// learner to identify assumptions, choose a counterexample or order the steps
// of a proof.
//
// It is deliberately separate from the practice generators and from
// internal/proof. The proof package owns the persisted proof-item contract for
// graded practice; this package owns a standalone catalogue with its own
// grading, so the lab can be exercised without touching XP, mastery, streaks,
// review scheduling or session state.
package reasoning

import (
	"crypto/hmac"
	cryptorand "crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"hash/fnv"
	"math/rand"
	"os"
	"sort"
	"strings"
	"sync/atomic"
	"time"
)

// Kind names one of the three exercise families in the lab.
type Kind string

const (
	KindAssumption     Kind = "assumption_identification"
	KindCounterexample Kind = "counterexample_selection"
	KindProofOrder     Kind = "proof_order"
)

// Option is one choice in an assumption or counterexample exercise. Only the
// id and text are public; the role or verdict that makes an option correct is
// held on the private Exercise.
type Option struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

// Step is one statement in a proof-order exercise. Dependencies are private.
type Step struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

// Dependency says that From must appear before To in a valid proof order.
type Dependency struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Role classifies an assumption relative to the conclusion under discussion.
type Role string

const (
	// RoleNecessary means the conclusion cannot hold without the assumption.
	RoleNecessary Role = "necessary"
	// RoleSufficient means the assumption is enough for the conclusion, but
	// other routes to the conclusion may exist.
	RoleSufficient Role = "sufficient_unnecessary"
	// RoleIrrelevant means the assumption neither helps nor is required.
	RoleIrrelevant Role = "irrelevant"
)

// Provenance records where the underlying result comes from and how the
// exercise itself was written.
type Provenance struct {
	SourceTitle string `json:"source_title"`
	SourceURL   string `json:"source_url,omitempty"`
	Note        string `json:"note"`
}

// Exercise is the private form. Public serves the same exercise with every
// answer-bearing field removed.
type Exercise struct {
	ID           string
	Title        string
	ConceptID    string
	ConceptLabel string
	// KPOrdinal and KPLabel pin the exercise to one of the concept's three
	// knowledge points. The label is checked against the lesson shard in the
	// tests so a concept can be renamed without silently leaving the exercise
	// pointing at a knowledge point that no longer exists.
	KPOrdinal int
	KPLabel   string
	// Domain is the canonical corpus domain, matching the file name under
	// data/concepts. It lets the lab filter by subject and lets a page link
	// from a concept to the drills that cover it.
	Domain      string
	IsSampler   bool
	Kind        Kind
	Prompt      string
	Origin      Provenance
	Explanation string

	// Options backs assumption and counterexample exercises.
	Options []Option
	// AssumptionRoles is the private key for an assumption exercise.
	AssumptionRoles map[string]Role
	// CounterexampleAnswer is the private key for a counterexample exercise.
	CounterexampleAnswer string
	// CounterexampleVerdicts records, per option, whether the hypotheses hold
	// and whether the conclusion holds. It is used to write feedback and is
	// never served.
	CounterexampleVerdicts map[string]Verdict

	// Steps and Dependencies back proof-order exercises.
	Steps        []Step
	Dependencies []Dependency
}

// Verdict is the private classification of a counterexample candidate.
type Verdict struct {
	HypothesesHold bool
	ConclusionHold bool
}

// PublicExercise is what the browser receives. It has no roles, verdicts,
// answer ids or dependency edges.
type PublicExercise struct {
	ID           string     `json:"id"`
	Kind         Kind       `json:"kind"`
	Title        string     `json:"title"`
	ConceptID    string     `json:"concept_id"`
	ConceptLabel string     `json:"concept_label"`
	Domain       string     `json:"domain"`
	KPOrdinal    int        `json:"kp_ordinal"`
	KPLabel      string     `json:"kp_label"`
	Prompt       string     `json:"prompt"`
	Origin       Provenance `json:"origin"`
	IsSampler    bool       `json:"is_sampler,omitempty"`
	Options      []Option   `json:"options,omitempty"`
	Steps        []Step     `json:"steps,omitempty"`
}

// Submission is the learner's answer. Version is optional on the wire and
// defaults to 1.
type Submission struct {
	Version     int      `json:"v,omitempty"`
	Kind        Kind     `json:"kind,omitempty"`
	Selected    []string `json:"selected,omitempty"`
	Order       []string `json:"order,omitempty"`
	CandidateID string   `json:"candidate_id,omitempty"`
}

// Result is the verdict shown to the learner. Score is 0 to 100. Explanation
// is the private mathematical reason, and it is copied here only when the
// server decides the learner has earned it: on a correct answer, or after a
// second miss. Grade itself attaches it on a correct answer.
type Result struct {
	Correct      bool   `json:"correct"`
	Score        int    `json:"score"`
	Feedback     string `json:"feedback"`
	SocraticHint string `json:"socratic_hint,omitempty"`
	Explanation  string `json:"explanation,omitempty"`
}

// Diagnosis is the structured server-side error analysis for one reasoning
// submission. Summary is meant for server-side Socratic prompting only (never
// sent to the browser), while SocraticHint and SocraticFeedback are safe to
// show on a missed first attempt without revealing the answer key.
type Diagnosis struct {
	ErrorClass       string
	Summary          string
	SocraticHint     string
	SocraticFeedback string
	Correct          bool
	Score            int
}

// normalizeKind accepts the short names the shared proof widgets emit and
// returns the catalogue's full kind name.
func normalizeKind(kind Kind) Kind {
	switch kind {
	case "assumption", KindAssumption:
		return KindAssumption
	case "counterexample", KindCounterexample:
		return KindCounterexample
	default:
		return kind
	}
}

// Public returns the exercise with every answer-bearing field removed and the
// options or steps shuffled deterministically, so a served position says
// nothing about the canonical order.
func (e *Exercise) Public() PublicExercise {
	p := PublicExercise{
		ID:           e.ID,
		Kind:         e.Kind,
		Title:        e.Title,
		ConceptID:    e.ConceptID,
		ConceptLabel: e.ConceptLabel,
		Domain:       e.Domain,
		KPOrdinal:    e.KPOrdinal,
		KPLabel:      e.KPLabel,
		Prompt:       e.Prompt,
		Origin:       e.Origin,
		IsSampler:    e.IsSampler,
	}
	if len(e.Options) > 0 {
		options := make([]Option, len(e.Options))
		for i, o := range e.Options {
			options[i] = Option{ID: signedID("o", e.ID, o.ID), Text: o.Text}
		}
		p.Options = shuffled(options, e.ID+":options")
	}
	if len(e.Steps) > 0 {
		steps := make([]Step, len(e.Steps))
		for i, s := range e.Steps {
			steps[i] = Step{ID: signedID("s", e.ID, s.ID), Text: s.Text}
		}
		p.Steps = shuffled(steps, e.ID+":steps")
	}
	return p
}

func shuffled[T any](items []T, seed string) []T {
	out := append([]T(nil), items...)
	h := fnv.New64a()
	_, _ = h.Write([]byte(seed))
	r := rand.New(rand.NewSource(int64(h.Sum64())))
	r.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

// idKey is the secret that makes a public option or step id unforgeable. It is
// derived once per process from JWT_SECRET when that is set, or generated
// randomly when it is not. A public id carries a random nonce and a MAC over the
// exercise, the nonce and the private id; the private id itself never leaves
// the server. Because the nonce travels with the id, the server can resolve a
// submission without keeping a per-serve mapping, and a guessed or reversed id
// cannot be turned into a valid one.
var idKey = newIDKey()

func newIDKey() []byte {
	// In production JWT_SECRET is shared by every replica and survives restarts.
	// Deriving the id key from it with a domain separator means an id issued by
	// one replica can be graded by another. Without the secret, local
	// development gets a random key and a restart invalidates old ids.
	if secret := strings.TrimSpace(os.Getenv("JWT_SECRET")); secret != "" {
		h := hmac.New(sha256.New, []byte(secret))
		_, _ = h.Write([]byte("mathua:reasoning-public-id:v1"))
		return h.Sum(nil)
	}
	key := make([]byte, 32)
	if _, err := cryptorand.Read(key); err == nil {
		return key
	}
	// Without JWT_SECRET this is a local development process. Do not stop the
	// server with a panic; derive a process-local key from the clock and pid so
	// ids remain unique for this run. Production sets JWT_SECRET, so this branch
	// is not the production key path.
	sum := sha256.Sum256([]byte(fmt.Sprintf("mathua:reasoning-local:%d:%d", os.Getpid(), time.Now().UnixNano())))
	return sum[:]
}

var idNonceCounter uint64

func idNonce() []byte {
	nonce := make([]byte, 9)
	if _, err := cryptorand.Read(nonce); err == nil {
		return nonce
	}
	// The system random source failed. Keep issuing unique nonces rather than
	// crashing, and bind them to the process clock and a counter. The MAC key
	// still comes from JWT_SECRET in production.
	n := atomic.AddUint64(&idNonceCounter, 1)
	sum := sha256.Sum256([]byte(fmt.Sprintf("mathua:reasoning-nonce:%d:%d:%d", os.Getpid(), time.Now().UnixNano(), n)))
	return sum[:9]
}

func signedID(prefix, exerciseID, privateID string) string {
	nonce := idNonce()
	mac := idMAC(exerciseID, prefix, nonce, privateID)
	return prefix + "." + base64.RawURLEncoding.EncodeToString(nonce) + "." + base64.RawURLEncoding.EncodeToString(mac)
}

func idMAC(exerciseID, prefix string, nonce []byte, privateID string) []byte {
	h := hmac.New(sha256.New, idKey)
	_, _ = h.Write([]byte(exerciseID))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(prefix))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write(nonce)
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(privateID))
	return h.Sum(nil)[:16]
}

// resolveSignedID returns the private id a public id was issued for. It checks
// every candidate rather than decoding the private id from the public one, so
// the public form contains no recoverable ordering information.
func resolveSignedID(exerciseID, prefix, publicID string, privateIDs []string) (string, bool) {
	parts := strings.Split(publicID, ".")
	if len(parts) != 3 || parts[0] != prefix {
		return "", false
	}
	nonce, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || len(nonce) != 9 {
		return "", false
	}
	got, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || len(got) != 16 {
		return "", false
	}
	for _, privateID := range privateIDs {
		if hmac.Equal(got, idMAC(exerciseID, prefix, nonce, privateID)) {
			return privateID, true
		}
	}
	return "", false
}

// PublicStepID issues a public id for a private step. It exists for
// server-side replay tools and tests, never for the browser.
func (e *Exercise) PublicStepID(privateID string) string {
	return signedID("s", e.ID, privateID)
}

// PublicOptionID issues a public id for a private option. It exists for
// server-side replay tools and tests, never for the browser.
func (e *Exercise) PublicOptionID(privateID string) string {
	return signedID("o", e.ID, privateID)
}

// unknownPublicID marks an id that was not issued for this exercise. The prefix
// keeps a guessed private id from being mistaken for a real public one; the
// grader strips it when it writes feedback.
const unknownPublicID = "unknown-public-id:"

// Translate converts a public submission to the catalogue's private ids. It is
// exported so the server can store a replayable submission that does not depend
// on the per-process id key.
func Translate(e *Exercise, sub Submission) Submission {
	return e.translate(sub)
}

// translate converts a public submission back to private ids before grading.
// Unknown ids are marked, so a client that guesses a private id still cannot
// use it, and the grader can report it as not part of the exercise.
func (e *Exercise) translate(sub Submission) Submission {
	out := sub
	switch e.Kind {
	case KindAssumption:
		if len(sub.Selected) == 0 {
			return out
		}
		privateIDs := make([]string, len(e.Options))
		for i, o := range e.Options {
			privateIDs[i] = o.ID
		}
		out.Selected = make([]string, len(sub.Selected))
		for i, id := range sub.Selected {
			if private, ok := resolveSignedID(e.ID, "o", id, privateIDs); ok {
				out.Selected[i] = private
			} else {
				out.Selected[i] = unknownPublicID + id
			}
		}
	case KindCounterexample:
		if sub.CandidateID == "" {
			return out
		}
		privateIDs := make([]string, len(e.Options))
		for i, o := range e.Options {
			privateIDs[i] = o.ID
		}
		if private, ok := resolveSignedID(e.ID, "o", sub.CandidateID, privateIDs); ok {
			out.CandidateID = private
		} else {
			out.CandidateID = unknownPublicID + sub.CandidateID
		}
	case KindProofOrder:
		if len(sub.Order) == 0 {
			return out
		}
		privateIDs := make([]string, len(e.Steps))
		for i, s := range e.Steps {
			privateIDs[i] = s.ID
		}
		out.Order = make([]string, len(sub.Order))
		for i, id := range sub.Order {
			if private, ok := resolveSignedID(e.ID, "s", id, privateIDs); ok {
				out.Order[i] = private
			} else {
				out.Order[i] = unknownPublicID + id
			}
		}
	}
	return out
}

// Validate checks the private invariants every catalogue entry must satisfy.
// It is used by tests and by Catalogue at construction time, so an authoring
// mistake fails at startup rather than after a learner has answered.
func (e *Exercise) Validate() error {
	if strings.TrimSpace(e.ID) == "" || strings.TrimSpace(e.Title) == "" {
		return fmt.Errorf("exercise needs an id and title")
	}
	if strings.TrimSpace(e.ConceptID) == "" || strings.TrimSpace(e.ConceptLabel) == "" {
		return fmt.Errorf("%s: exercise needs a concept", e.ID)
	}
	if strings.TrimSpace(e.Domain) == "" {
		return fmt.Errorf("%s: exercise needs a domain", e.ID)
	}
	if strings.TrimSpace(e.Explanation) == "" {
		return fmt.Errorf("%s: exercise needs an explanation", e.ID)
	}
	if e.KPOrdinal < 1 || e.KPOrdinal > 3 {
		return fmt.Errorf("%s: KP ordinal %d is outside 1..3", e.ID, e.KPOrdinal)
	}
	if strings.TrimSpace(e.KPLabel) == "" {
		return fmt.Errorf("%s: exercise needs a KP label", e.ID)
	}
	if strings.TrimSpace(e.Prompt) == "" {
		return fmt.Errorf("%s: exercise needs a prompt", e.ID)
	}
	if strings.TrimSpace(e.Origin.SourceTitle) == "" || strings.TrimSpace(e.Origin.Note) == "" {
		return fmt.Errorf("%s: exercise needs provenance", e.ID)
	}
	switch e.Kind {
	case KindAssumption:
		if err := e.validateOptions(); err != nil {
			return err
		}
		if len(e.AssumptionRoles) != len(e.Options) {
			return fmt.Errorf("%s: every option needs a role", e.ID)
		}
		seenNecessary := false
		for _, o := range e.Options {
			role, ok := e.AssumptionRoles[o.ID]
			if !ok {
				return fmt.Errorf("%s: no role for option %q", e.ID, o.ID)
			}
			switch role {
			case RoleNecessary:
				seenNecessary = true
			case RoleSufficient, RoleIrrelevant:
			default:
				return fmt.Errorf("%s: unknown role %q", e.ID, role)
			}
		}
		if !seenNecessary {
			return fmt.Errorf("%s: needs at least one necessary assumption", e.ID)
		}
	case KindCounterexample:
		if err := e.validateOptions(); err != nil {
			return err
		}
		if len(e.CounterexampleVerdicts) != len(e.Options) {
			return fmt.Errorf("%s: every option needs a verdict", e.ID)
		}
		correct := 0
		for _, o := range e.Options {
			v, ok := e.CounterexampleVerdicts[o.ID]
			if !ok {
				return fmt.Errorf("%s: no verdict for option %q", e.ID, o.ID)
			}
			if v.HypothesesHold && !v.ConclusionHold {
				correct++
				if e.CounterexampleAnswer != "" && e.CounterexampleAnswer != o.ID {
					return fmt.Errorf("%s: more than one correct counterexample", e.ID)
				}
				if e.CounterexampleAnswer == "" {
					e.CounterexampleAnswer = o.ID
				}
			}
		}
		if correct != 1 {
			return fmt.Errorf("%s: needs exactly one correct counterexample, has %d", e.ID, correct)
		}
	case KindProofOrder:
		if len(e.Steps) < 2 {
			return fmt.Errorf("%s: needs at least two steps", e.ID)
		}
		if err := e.validateSteps(); err != nil {
			return err
		}
		if len(e.Dependencies) == 0 {
			return fmt.Errorf("%s: needs at least one dependency", e.ID)
		}
		ids := make(map[string]bool, len(e.Steps))
		for _, s := range e.Steps {
			ids[s.ID] = true
		}
		seenDeps := make(map[[2]string]bool, len(e.Dependencies))
		for _, d := range e.Dependencies {
			if !ids[d.From] || !ids[d.To] {
				return fmt.Errorf("%s: dependency names an unknown step", e.ID)
			}
			if d.From == d.To {
				return fmt.Errorf("%s: dependency is a self-loop", e.ID)
			}
			key := [2]string{d.From, d.To}
			if seenDeps[key] {
				return fmt.Errorf("%s: duplicate dependency %s -> %s", e.ID, d.From, d.To)
			}
			seenDeps[key] = true
		}
		if err := acyclic(e.Steps, e.Dependencies); err != nil {
			return fmt.Errorf("%s: %w", e.ID, err)
		}
	default:
		return fmt.Errorf("%s: unknown kind %q", e.ID, e.Kind)
	}
	return nil
}

func (e *Exercise) validateOptions() error {
	if len(e.Options) < 3 {
		return fmt.Errorf("%s: needs at least three options", e.ID)
	}
	ids := make(map[string]bool, len(e.Options))
	for _, o := range e.Options {
		if strings.TrimSpace(o.ID) == "" || strings.TrimSpace(o.Text) == "" {
			return fmt.Errorf("%s: option needs an id and text", e.ID)
		}
		if ids[o.ID] {
			return fmt.Errorf("%s: duplicate option id %q", e.ID, o.ID)
		}
		ids[o.ID] = true
	}
	return nil
}

func (e *Exercise) validateSteps() error {
	ids := make(map[string]bool, len(e.Steps))
	for _, s := range e.Steps {
		if strings.TrimSpace(s.ID) == "" || strings.TrimSpace(s.Text) == "" {
			return fmt.Errorf("%s: step needs an id and text", e.ID)
		}
		if ids[s.ID] {
			return fmt.Errorf("%s: duplicate step id %q", e.ID, s.ID)
		}
		ids[s.ID] = true
	}
	return nil
}

func acyclic(steps []Step, deps []Dependency) error {
	indeg := make(map[string]int, len(steps))
	adj := make(map[string][]string, len(steps))
	for _, s := range steps {
		indeg[s.ID] = 0
	}
	for _, d := range deps {
		adj[d.From] = append(adj[d.From], d.To)
		indeg[d.To]++
	}
	ready := make([]string, 0, len(steps))
	for id, n := range indeg {
		if n == 0 {
			ready = append(ready, id)
		}
	}
	sort.Strings(ready)
	seen := 0
	for len(ready) > 0 {
		id := ready[0]
		ready = ready[1:]
		seen++
		for _, to := range adj[id] {
			indeg[to]--
			if indeg[to] == 0 {
				ready = append(ready, to)
			}
		}
	}
	if seen != len(steps) {
		return fmt.Errorf("dependencies contain a cycle")
	}
	return nil
}
