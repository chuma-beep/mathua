package proof

import (
	"encoding/json"
	"strings"
	"testing"
)

func marshal(t *testing.T, value any) []byte {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestEnvelopeRoundTripsAndGrades(t *testing.T) {
	env := &Envelope{Version: Version, Public: *orderItem(), Key: *orderKey()}
	parsed, err := ParseEnvelope(marshal(t, env))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := ValidateEnvelope(parsed); err != nil {
		t.Fatalf("validate: %v", err)
	}
	res := parsed.Grade(&Submission{Version: Version, Kind: KindOrder, Order: []string{"s1", "s2"}})
	if !res.Correct || res.Score != 1 || res.Unavailable {
		t.Fatalf("full order: %+v", res)
	}
}

func TestEnvelopeRejectsAnotherVersion(t *testing.T) {
	env := &Envelope{Version: 9, Public: *orderItem(), Key: *orderKey()}
	if _, err := ParseEnvelope(marshal(t, env)); err == nil {
		t.Fatal("accepted a future envelope version")
	}
}

func TestEnvelopeRejectsAKeyForAnotherPayload(t *testing.T) {
	key := orderKey()
	key.RequiredSteps = []string{"missing"}
	env := &Envelope{Version: Version, Public: *orderItem(), Key: *key}
	if err := ValidateEnvelope(env); err == nil {
		t.Fatal("accepted a key naming a step the payload does not offer")
	}
	res := env.Grade(&Submission{Version: Version, Kind: KindOrder, Order: []string{"s1"}})
	if !res.Unavailable || res.Correct {
		t.Fatalf("inconsistent key graded as a learner attempt: %+v", res)
	}
	if !strings.Contains(res.Feedback, "could not be read") {
		t.Fatalf("feedback does not name the key: %q", res.Feedback)
	}
}

func TestEnvelopeRejectsUnknownFieldsAndTrailingData(t *testing.T) {
	valid := string(marshal(t, &Envelope{Version: Version, Public: *orderItem(), Key: *orderKey()}))
	withField := strings.Replace(valid, `"v":1`, `"v":1,"note":"leak"`, 1)
	if _, err := ParseEnvelope([]byte(withField)); err == nil {
		t.Fatal("accepted an unknown envelope field")
	}
	if _, err := ParseEnvelope([]byte(valid + "{}")); err == nil {
		t.Fatal("accepted trailing data")
	}
}
