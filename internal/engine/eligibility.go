package engine

import (
	"fmt"
	"os"
	"time"

	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/scheduler"
	"github.com/chuma-beep/mathua/internal/storage"
)

// eligibilitySnapshotsFrom builds only the snapshot fields EligibilityOf reads.
// It deliberately skips topic speeds and banked credit: the eligibility rule
// depends on prerequisites and decay, so loading those two extra tables on every
// practice and answer request bought nothing.
func (e *Engine) eligibilitySnapshotsFrom(progress map[string]*storage.ConceptProgress) map[string]*scheduler.ConceptSnapshot {
	snapshots := make(map[string]*scheduler.ConceptSnapshot, len(progress))
	for cid, p := range progress {
		reqStreak := 0
		timeThresh := 0.0
		encompassed := false
		if c := e.dag.Concept(cid); c != nil {
			reqStreak = c.MasteryThreshold.Streak
			timeThresh = c.MasteryThreshold.AvgTimeSeconds
			encompassed = len(c.Encompasses) > 0
		}
		snapshots[cid] = &scheduler.ConceptSnapshot{
			Status:         mastery.Status(p.Status),
			Streak:         p.Streak,
			LastAttempted:  timeOrZero(p.LastAttempted),
			LastReviewed:   timeOrZero(p.LastReviewed),
			MasteredAt:     timeOrZero(p.MasteredAt),
			NextReviewDue:  p.NextReviewDue,
			RequiredStreak: reqStreak,
			TimeThreshold:  timeThresh,
			WeaknessScore:  p.WeaknessScore,
			Placement:      p.PlacementSeeded,
			IsProvisional:  p.IsProvisional,
			Repetitions:    p.SM2Repetitions,
			Interval:       p.SM2Interval,
			EFactor:        p.SM2EFactor,
			FSRSStability:  p.FSRSStability,
			FSRSDifficulty: p.FSRSDifficulty,
			FSRSLastReview: p.FSRSLastReview,
			Encompassed:    encompassed,
		}
	}
	// Concepts without a progress row stay absent: EligibilityOf treats a nil
	// snapshot as UNSEEN, which is exactly what the old full-DAG loop produced,
	// without allocating 3030 snapshots on every practice and answer request.
	return snapshots
}

// ConceptEligibility is the learner-facing answer to "may I start this, and if
// not, why". The decision is made in internal/scheduler (EligibilityOf), which
// reuses the same prerequisite rule the recommendation engine and question
// scheduler use; this type only renders it.
type ConceptEligibility struct {
	ConceptID     string              `json:"conceptId"`
	Title         string              `json:"title"`
	Eligible      bool                `json:"eligible"`
	State         string              `json:"state"`
	Reason        string              `json:"reason,omitempty"`
	Prerequisites []EligibilityPrereq `json:"prerequisites"`
}

// EligibilityPrereq names one prerequisite and whether it is satisfied. `Met`
// is the server's verdict; the client renders it and never recomputes it.
type EligibilityPrereq struct {
	ConceptID string `json:"conceptId"`
	Title     string `json:"title"`
	State     string `json:"state"`
	Met       bool   `json:"met"`
}

// EligibilityFor reports whether the learner may enter the /learn loop for a
// concept. It is the one place the practice endpoint, the study-answer endpoint
// and the curriculum surfaces ask, so a locked topic cannot be started through
// any of them (invariant 3).
func (e *Engine) EligibilityFor(studentID, conceptID string) (*ConceptEligibility, error) {
	return e.EligibilityForWithProgress(studentID, conceptID, nil)
}

// EligibilityForWithProgress is EligibilityFor with an already loaded progress
// map. Callers that just read progress for the same student reuse it instead
// of issuing a second GetAllProgress round trip on the answer hot path.
func (e *Engine) EligibilityForWithProgress(studentID, conceptID string, progress map[string]*storage.ConceptProgress) (*ConceptEligibility, error) {
	c := e.dag.Concept(conceptID)
	if c == nil {
		return nil, fmt.Errorf("%w: %q", ErrUnknownConcept, conceptID)
	}
	if progress == nil && studentID != "" {
		if p, err := e.repo.GetAllProgress(studentID); err == nil {
			progress = p
		}
	}
	snapshots := e.eligibilitySnapshotsFrom(progress)
	now := time.Now()
	el := scheduler.EligibilityOf(snapshots, now, c)

	missing := make(map[string]bool, len(el.Missing))
	for _, id := range el.Missing {
		missing[id] = true
	}

	out := &ConceptEligibility{
		ConceptID:     c.ID,
		Title:         c.Label,
		Eligible:      el.Eligible,
		State:         el.State,
		Reason:        el.Reason,
		Prerequisites: make([]EligibilityPrereq, 0, len(c.Prerequisites)),
	}
	for _, pid := range c.Prerequisites {
		pre := e.dag.Concept(pid)
		title := pid
		state := ""
		if pre != nil {
			title = pre.Label
			state = scheduler.EligibilityOf(snapshots, now, pre).State
		}
		out.Prerequisites = append(out.Prerequisites, EligibilityPrereq{
			ConceptID: pid,
			Title:     title,
			State:     state,
			Met:       !missing[pid],
		})
	}

	// MATHUA_DEV_UNLOCK=1 opens every concept on a local instance, so a reviewer
	// can read a lesson without first mastering its prerequisites. It lives here
	// because this is the single place the practice, study-answer and curriculum
	// surfaces ask, so the override cannot be applied to one surface and not
	// another. It is read per call and is never set in a deployment.
	if os.Getenv("MATHUA_DEV_UNLOCK") == "1" {
		out.Eligible = true
		out.State = "unlocked"
		out.Reason = ""
		for i := range out.Prerequisites {
			out.Prerequisites[i].Met = true
			out.Prerequisites[i].State = "mastered"
		}
	}
	return out, nil
}
