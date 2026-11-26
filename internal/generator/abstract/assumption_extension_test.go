package abstract

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/proof"
)

func TestFieldExtensionAssumptionIsPerItemProof(t *testing.T) {
	gen := &fieldExtensionGen{}
	p := gen.Generate(generator.GeneratorContext{KPOrdinal: 2})
	if p.GradingType != "proof" {
		t.Fatalf("kp2 grading type = %q, want proof", p.GradingType)
	}
	env, err := proof.ParseEnvelope([]byte(p.Answer))
	if err != nil {
		t.Fatal(err)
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
			t.Fatalf("public assumption payload leaks %s: %s", forbidden, public)
		}
	}
	necessary, sufficient, irrelevant := 0, 0, 0
	selected := make([]string, 0)
	for _, r := range env.Key.AssumptionRoles {
		switch r.Role {
		case proof.RoleNecessary:
			necessary++
			selected = append(selected, r.ID)
		case proof.RoleSufficient:
			sufficient++
		case proof.RoleIrrelevant:
			irrelevant++
		}
	}
	if necessary != 3 || sufficient != 2 || irrelevant != 3 {
		t.Fatalf("roles: necessary=%d sufficient=%d irrelevant=%d", necessary, sufficient, irrelevant)
	}
	res := env.Grade(&proof.Submission{Version: proof.Version, Kind: proof.KindAssumption, Selected: selected})
	if !res.Correct || res.Score != 1 || res.Unavailable {
		t.Fatalf("necessary selection: %+v", res)
	}
	if p2 := gen.Generate(generator.GeneratorContext{KPOrdinal: 3}); p2.GradingType == "proof" {
		t.Fatal("kp3 should retain the numeric generator")
	}
}

func TestFieldExtensionMixesNumericAndAssumptionItems(t *testing.T) {
	g := &fieldExtensionGen{}
	proofs, numeric := 0, 0
	for i := 0; i < 200; i++ {
		p := g.Generate(generator.GeneratorContext{Difficulty: 0.5})
		if p.GradingType == "proof" {
			proofs++
		} else {
			numeric++
		}
	}
	if proofs < 50 || numeric < 50 {
		t.Fatalf("distribution collapsed: proof=%d numeric=%d in 200 draws", proofs, numeric)
	}
}
