package dsa

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/proof"
)

var allConceptIDs = []string{
	"dsa.foundations.cost",
	"dsa.foundations.recurrences",
	"dsa.arrays.invariant",
	"dsa.sorting.lower_bound",
	"dsa.sorting.merge",
	"dsa.sorting.quick",
	"dsa.sorting.heap",
	"dsa.search.binary",
	"dsa.hashing",
	"dsa.trees.bst",
	"dsa.trees.balanced",
	"dsa.sets.unionfind",
	"dsa.graphs.traversal",
	"dsa.graphs.shortest",
	"dsa.graphs.mst",
}

func TestRegisterCoversThePilot(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	if reg.Count() != len(allConceptIDs) {
		t.Fatalf("registered %d generators, want %d", reg.Count(), len(allConceptIDs))
	}
	for _, id := range allConceptIDs {
		if !reg.Has(id) {
			t.Errorf("concept %q has no generator", id)
		}
	}
	if dups := reg.Duplicates(); len(dups) != 0 {
		t.Fatalf("duplicate registrations: %v", dups)
	}
}

func TestEveryOrdinalProducesAVariedQuestion(t *testing.T) {
	for _, id := range allConceptIDs {
		gen := &dsaGen{kind: kindFor(id)}
		for kp := 1; kp <= 3; kp++ {
			seen := map[string]bool{}
			for i := 0; i < 60; i++ {
				p := gen.Generate(generator.GeneratorContext{Difficulty: 0.5, Seed: int64(100 + i), KPOrdinal: kp})
				if strings.TrimSpace(p.Question) == "" || strings.TrimSpace(p.Answer) == "" {
					t.Fatalf("%s kp%d: empty question or answer", id, kp)
				}
				seen[p.Question] = true
			}
			if len(seen) < 5 {
				t.Errorf("%s kp%d: only %d distinct questions in 60 draws", id, kp, len(seen))
			}
		}
	}
}

func kindFor(id string) string {
	for concept, kind := range map[string]string{
		"dsa.foundations.cost":        "cost",
		"dsa.foundations.recurrences": "recurrences",
		"dsa.arrays.invariant":        "array_invariant",
		"dsa.sorting.lower_bound":     "lower_bound",
		"dsa.sorting.merge":           "merge_sort",
		"dsa.sorting.quick":           "quick_sort",
		"dsa.sorting.heap":            "heap",
		"dsa.search.binary":           "binary_search",
		"dsa.hashing":                 "hashing",
		"dsa.trees.bst":               "bst",
		"dsa.trees.balanced":          "balanced",
		"dsa.sets.unionfind":          "union_find",
		"dsa.graphs.traversal":        "traversal",
		"dsa.graphs.shortest":         "shortest_path",
		"dsa.graphs.mst":              "mst",
	} {
		if concept == id {
			return kind
		}
	}
	return ""
}

func TestProofItemsAreStructuredAndGradeable(t *testing.T) {
	t.Run("lower bound assumption", func(t *testing.T) {
		gen := &dsaGen{kind: "lower_bound"}
		found := 0
		for i := 0; i < 100 && found < 4; i++ {
			p := gen.Generate(generator.GeneratorContext{KPOrdinal: 3, Seed: int64(i)})
			if p.GradingType != "proof" {
				continue
			}
			found++
			env, err := proof.ParseEnvelope([]byte(p.Answer))
			if err != nil {
				t.Fatalf("parse envelope: %v", err)
			}
			if env.Public.Kind != proof.KindAssumption {
				t.Fatalf("kind = %q, want assumption", env.Public.Kind)
			}
			public, err := json.Marshal(env.Public)
			if err != nil {
				t.Fatal(err)
			}
			for _, forbidden := range []string{"assumption_roles", `"role"`, `"key"`} {
				if strings.Contains(string(public), forbidden) {
					t.Fatalf("public payload leaks %s: %s", forbidden, public)
				}
			}
			selected := make([]string, 0)
			for _, role := range env.Key.AssumptionRoles {
				if role.Role == proof.RoleNecessary {
					selected = append(selected, role.ID)
				}
			}
			res := env.Grade(&proof.Submission{Version: proof.Version, Kind: proof.KindAssumption, Selected: selected})
			if !res.Correct || res.Score != 1 || res.Unavailable {
				t.Fatalf("necessary selection did not grade: %+v", res)
			}
		}
		if found == 0 {
			t.Fatal("no assumption item appeared at ordinal 3")
		}
	})

	t.Run("dijkstra assumption and counterexample", func(t *testing.T) {
		gen := &dsaGen{kind: "shortest_path"}
		assumptions, counterexamples := 0, 0
		for i := 0; i < 120 && (assumptions == 0 || counterexamples == 0); i++ {
			p := gen.Generate(generator.GeneratorContext{KPOrdinal: 2, Seed: int64(i)})
			if p.GradingType != "proof" {
				continue
			}
			env, err := proof.ParseEnvelope([]byte(p.Answer))
			if err != nil {
				t.Fatalf("parse envelope: %v", err)
			}
			public, err := json.Marshal(env.Public)
			if err != nil {
				t.Fatal(err)
			}
			for _, forbidden := range []string{"assumption_roles", `"role"`, `"verdict"`, "hypotheses_hold"} {
				if strings.Contains(string(public), forbidden) {
					t.Fatalf("public payload leaks %s: %s", forbidden, public)
				}
			}
			switch env.Public.Kind {
			case proof.KindAssumption:
				assumptions++
				selected := make([]string, 0)
				for _, role := range env.Key.AssumptionRoles {
					if role.Role == proof.RoleNecessary {
						selected = append(selected, role.ID)
					}
				}
				res := env.Grade(&proof.Submission{Version: proof.Version, Kind: proof.KindAssumption, Selected: selected})
				if !res.Correct || res.Score != 1 || res.Unavailable {
					t.Fatalf("necessary selection did not grade: %+v", res)
				}
			case proof.KindCounterexample:
				counterexamples++
				valid := ""
				for _, v := range env.Key.Verdicts {
					if v.HypothesesHold && !v.ConclusionHolds {
						valid = v.ID
					}
				}
				if valid == "" {
					t.Fatal("counterexample key has no valid candidate")
				}
				res := env.Grade(&proof.Submission{Version: proof.Version, Kind: proof.KindCounterexample, CandidateID: valid})
				if !res.Correct || res.Score != 1 || res.Unavailable {
					t.Fatalf("counterexample selection did not grade: %+v", res)
				}
			default:
				t.Fatalf("unexpected proof kind %q", env.Public.Kind)
			}
		}
		if assumptions == 0 || counterexamples == 0 {
			t.Fatalf("proof mix collapsed: assumptions=%d counterexamples=%d", assumptions, counterexamples)
		}
	})
}

func TestOrdinalZeroStaysNumericForEngineSelfTest(t *testing.T) {
	for _, id := range []string{"dsa.sorting.lower_bound", "dsa.graphs.shortest"} {
		gen := &dsaGen{kind: kindFor(id)}
		for i := 0; i < 40; i++ {
			p := gen.Generate(generator.GeneratorContext{Difficulty: 0.5, Seed: int64(i)})
			if p.GradingType == "proof" {
				t.Fatalf("%s: ordinal 0 produced a proof item; the engine self-test grades by concept type", id)
			}
		}
	}
}

func TestPilotFilesAreAligned(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	conceptFile := filepath.Join(root, "data", "concepts", "data_structures_algorithms.json")
	raw, err := os.ReadFile(conceptFile)
	if err != nil {
		t.Fatal(err)
	}
	var concepts []struct {
		ID            string   `json:"id"`
		Prerequisites []string `json:"prerequisites"`
	}
	if err := json.Unmarshal(raw, &concepts); err != nil {
		t.Fatal(err)
	}
	if len(concepts) != 15 {
		t.Fatalf("concept file has %d concepts, want 15", len(concepts))
	}
	seen := map[string]bool{}
	for _, c := range concepts {
		seen[c.ID] = true
		if len(c.Prerequisites) == 0 {
			t.Errorf("%s has no prerequisites", c.ID)
		}
	}
	for _, id := range allConceptIDs {
		if !seen[id] {
			t.Errorf("concept %q missing from the concept file", id)
		}
		lesson, err := os.ReadFile(filepath.Join(root, "data", "lessons", "authored", id+".md"))
		if err != nil {
			t.Errorf("%s: read lesson: %v", id, err)
			continue
		}
		kpRaw, err := os.ReadFile(filepath.Join(root, "data", "lessons", "kp", id+".json"))
		if err != nil {
			t.Errorf("%s: read KP shard: %v", id, err)
			continue
		}
		var shards []struct {
			Section string `json:"section"`
		}
		if err := json.Unmarshal(kpRaw, &shards); err != nil {
			t.Errorf("%s: parse KP shard: %v", id, err)
			continue
		}
		if len(shards) != 3 {
			t.Errorf("%s: %d KP shards, want 3", id, len(shards))
		}
		body := string(lesson)
		for _, shard := range shards {
			if !strings.Contains(body, "## "+shard.Section) {
				t.Errorf("%s: lesson has no section %q", id, shard.Section)
			}
		}
	}
}
