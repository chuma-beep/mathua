package proof

import "fmt"

// Envelope is the persisted form of a structured proof item: the public payload
// the learner was served together with the private key that scores it. The two
// travel as one document because the key is only meaningful against the payload
// it was authored for, every id in the key is an id in that payload, and
// validating the key without the payload cannot detect a mismatched pair.
//
// The envelope is stored server-side in the question's expected_answer text and
// must never be sent to the client. The client receives the Public field only.
type Envelope struct {
	Version int        `json:"v"`
	Public  PublicItem `json:"public"`
	Key     AnswerKey  `json:"key"`
}

// ParseEnvelope strictly decodes a persisted proof document. Any syntax error,
// unknown field or oversized body is reported as an error and must be treated as
// an unreadable answer key, not as a wrong answer.
func ParseEnvelope(data []byte) (*Envelope, error) {
	var env Envelope
	if err := decode(data, &env); err != nil {
		return nil, err
	}
	if env.Version != Version {
		return nil, fmt.Errorf("proof envelope version %d, want %d", env.Version, Version)
	}
	return &env, nil
}

// ValidateEnvelope checks the payload and then the key against it. A failure
// here means the item was authored or stored incorrectly, so the caller must
// report the question as unavailable rather than mark an attempt wrong.
func ValidateEnvelope(env *Envelope) error {
	if env == nil {
		return fmt.Errorf("proof envelope is nil")
	}
	if env.Version != Version {
		return fmt.Errorf("proof envelope version %d, want %d", env.Version, Version)
	}
	if err := ValidatePublic(&env.Public); err != nil {
		return err
	}
	return ValidateKey(&env.Public, &env.Key)
}

// Grade scores a submission against the envelope. The envelope is validated
// first, so a caller that only holds the persisted document cannot score
// against an inconsistent key.
func (e *Envelope) Grade(sub *Submission) Result {
	if err := ValidateEnvelope(e); err != nil {
		return Result{
			Unavailable: true,
			Feedback:    "The answer key for this question could not be read.",
		}
	}
	return Grade(&e.Public, &e.Key, sub)
}
