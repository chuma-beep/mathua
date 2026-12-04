package coursemapper

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/concepts"
)

func mustLoadDAG(t *testing.T) *concepts.DAG {
	t.Helper()
	dag, err := concepts.LoadDir("../../data/concepts")
	if err != nil {
		t.Fatalf("load canonical concepts: %v", err)
	}
	return dag
}

type evalResult struct {
	topicsExpected      int
	topicsExtracted     int
	topicsMatched       int
	objectivesExpected  int
	objectivesExtracted int
	objectivesMatched   int
	metaChecked         int
	metaCorrect         int
	assessExpected      int
	assessExtracted     int
	assessMatched       int
	mappingLabelled     int
	mappingCorrect      int
	highCount           int
	highCorrect         int
	mediumCount         int
	mediumCorrect       int
	lowCount            int
	lowCorrect          int
	unmatchedExpected   int
	unmatchedCorrect    int
	adminLines          int
	adminFalsePositives int
	confusion           map[string]map[string]int
	misses              []string
}

func newEvalResult() *evalResult {
	return &evalResult{confusion: map[string]map[string]int{}}
}

type evalAggregate struct {
	topicsExpected      int
	topicsExtracted     int
	topicsMatched       int
	objectivesExpected  int
	objectivesExtracted int
	objectivesMatched   int
	metaChecked         int
	metaCorrect         int
	assessExpected      int
	assessExtracted     int
	assessMatched       int
	mappingLabelled     int
	mappingCorrect      int
	highCount           int
	highCorrect         int
	mediumCount         int
	mediumCorrect       int
	lowCount            int
	lowCorrect          int
	unmatchedExpected   int
	unmatchedCorrect    int
	adminLines          int
	adminFalsePositives int
}

func (a *evalAggregate) add(r *evalResult) {
	a.topicsExpected += r.topicsExpected
	a.topicsExtracted += r.topicsExtracted
	a.topicsMatched += r.topicsMatched
	a.objectivesExpected += r.objectivesExpected
	a.objectivesExtracted += r.objectivesExtracted
	a.objectivesMatched += r.objectivesMatched
	a.metaChecked += r.metaChecked
	a.metaCorrect += r.metaCorrect
	a.assessExpected += r.assessExpected
	a.assessExtracted += r.assessExtracted
	a.assessMatched += r.assessMatched
	a.mappingLabelled += r.mappingLabelled
	a.mappingCorrect += r.mappingCorrect
	a.highCount += r.highCount
	a.highCorrect += r.highCorrect
	a.mediumCount += r.mediumCount
	a.mediumCorrect += r.mediumCorrect
	a.lowCount += r.lowCount
	a.lowCorrect += r.lowCorrect
	a.unmatchedExpected += r.unmatchedExpected
	a.unmatchedCorrect += r.unmatchedCorrect
	a.adminLines += r.adminLines
	a.adminFalsePositives += r.adminFalsePositives
}

func ratio(n, d int) float64 {
	if d == 0 {
		return 1
	}
	return float64(n) / float64(d)
}

func f1(p, r float64) float64 {
	if p+r == 0 {
		return 0
	}
	return 2 * p * r / (p + r)
}

func (a *evalAggregate) topicPrecision() float64 { return ratio(a.topicsMatched, a.topicsExtracted) }
func (a *evalAggregate) topicRecall() float64    { return ratio(a.topicsMatched, a.topicsExpected) }
func (a *evalAggregate) topicF1() float64 {
	return f1(a.topicPrecision(), a.topicRecall())
}
func (a *evalAggregate) mappingPrecision() float64 { return ratio(a.mappingCorrect, a.mappingLabelled) }
func (a *evalAggregate) highConfidencePrecision() float64 {
	return ratio(a.highCorrect, a.highCount)
}
func (a *evalAggregate) highConfidenceFalsePositiveRate() float64 {
	return ratio(a.highCount-a.highCorrect, a.highCount)
}
func (a *evalAggregate) unmatchedAccuracy() float64 {
	return ratio(a.unmatchedCorrect, a.unmatchedExpected)
}
func (a *evalAggregate) adminFalsePositiveRate() float64 {
	return ratio(a.adminFalsePositives, a.adminLines)
}
func (a *evalAggregate) objectivePrecision() float64 {
	return ratio(a.objectivesMatched, a.objectivesExtracted)
}
func (a *evalAggregate) objectiveRecall() float64 {
	return ratio(a.objectivesMatched, a.objectivesExpected)
}
func (a *evalAggregate) metaAccuracy() float64 { return ratio(a.metaCorrect, a.metaChecked) }
func (a *evalAggregate) assessmentRecall() float64 {
	return ratio(a.assessMatched, a.assessExpected)
}

func (a *evalAggregate) report() string {
	var b strings.Builder
	fmt.Fprintf(&b, "aggregate: topics P=%.3f R=%.3f F1=%.3f (expected %d, extracted %d, matched %d)\n",
		a.topicPrecision(), a.topicRecall(), a.topicF1(), a.topicsExpected, a.topicsExtracted, a.topicsMatched)
	fmt.Fprintf(&b, "aggregate: objectives P=%.3f R=%.3f (expected %d, extracted %d, matched %d)\n",
		a.objectivePrecision(), a.objectiveRecall(), a.objectivesExpected, a.objectivesExtracted, a.objectivesMatched)
	fmt.Fprintf(&b, "aggregate: metadata accuracy=%.3f (%d/%d)\n", a.metaAccuracy(), a.metaCorrect, a.metaChecked)
	fmt.Fprintf(&b, "aggregate: assessment recall=%.3f (%d/%d), extracted %d\n",
		a.assessmentRecall(), a.assessMatched, a.assessExpected, a.assessExtracted)
	fmt.Fprintf(&b, "aggregate: mapping top-1 precision=%.3f (%d/%d)\n",
		a.mappingPrecision(), a.mappingCorrect, a.mappingLabelled)
	fmt.Fprintf(&b, "aggregate: high confidence precision=%.3f FP=%.3f (%d/%d)\n",
		a.highConfidencePrecision(), a.highConfidenceFalsePositiveRate(), a.highCorrect, a.highCount)
	fmt.Fprintf(&b, "aggregate: medium precision=%.3f (%d/%d), low precision=%.3f (%d/%d)\n",
		ratio(a.mediumCorrect, a.mediumCount), a.mediumCorrect, a.mediumCount,
		ratio(a.lowCorrect, a.lowCount), a.lowCorrect, a.lowCount)
	fmt.Fprintf(&b, "aggregate: unmatched classification=%.3f (%d/%d)\n",
		a.unmatchedAccuracy(), a.unmatchedCorrect, a.unmatchedExpected)
	fmt.Fprintf(&b, "aggregate: admin false-positive rate=%.3f (%d/%d)\n",
		a.adminFalsePositiveRate(), a.adminFalsePositives, a.adminLines)
	return b.String()
}

func (r *evalResult) report(id string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s: topics P=%.3f R=%.3f (expected %d, extracted %d, matched %d)\n",
		id, ratio(r.topicsMatched, r.topicsExtracted), ratio(r.topicsMatched, r.topicsExpected),
		r.topicsExpected, r.topicsExtracted, r.topicsMatched)
	fmt.Fprintf(&b, "%s: objectives P=%.3f R=%.3f, metadata=%.3f (%d/%d), assessment recall=%.3f (%d/%d)\n",
		id, ratio(r.objectivesMatched, r.objectivesExtracted), ratio(r.objectivesMatched, r.objectivesExpected),
		ratio(r.metaCorrect, r.metaChecked), r.metaCorrect, r.metaChecked,
		ratio(r.assessMatched, r.assessExpected), r.assessMatched, r.assessExpected)
	fmt.Fprintf(&b, "%s: mapping top-1=%.3f (%d/%d), high precision=%.3f (%d/%d), unmatched=%.3f (%d/%d), admin FP=%.3f (%d/%d)\n",
		id, ratio(r.mappingCorrect, r.mappingLabelled), r.mappingCorrect, r.mappingLabelled,
		ratio(r.highCorrect, r.highCount), r.highCorrect, r.highCount,
		ratio(r.unmatchedCorrect, r.unmatchedExpected), r.unmatchedCorrect, r.unmatchedExpected,
		ratio(r.adminFalsePositives, r.adminLines), r.adminFalsePositives, r.adminLines)
	if len(r.misses) > 0 {
		fmt.Fprintf(&b, "%s: misses: %s\n", id, strings.Join(r.misses, "; "))
	}
	return b.String()
}

func topicKey(s string) string {
	return normalisePhrase(cleanTopicName(s))
}

func textKey(s string) string {
	return normalisePhrase(s)
}

func containsKey(haystack, needle string) bool {
	if needle == "" || haystack == "" {
		return false
	}
	return haystack == needle || strings.Contains(" "+haystack+" ", " "+needle+" ") || strings.Contains(haystack, needle)
}

func scoreCorpusDocument(doc corpusDocument, extracted *ExtractedDocument, mapped []Topic, dag *concepts.DAG) *evalResult {
	r := newEvalResult()
	expect := doc.Expect

	byKey := map[string]corpusTopicExpect{}
	for _, e := range expect.Topics {
		byKey[topicKey(e.Name)] = e
	}
	extractedKeys := map[string]ExtractedTopic{}
	for _, t := range extracted.Topics {
		extractedKeys[topicKey(t.Name)] = t
	}
	mappedByID := map[string]Topic{}
	for _, t := range mapped {
		mappedByID[t.ID] = t
	}

	r.topicsExpected = len(expect.Topics)
	r.topicsExtracted = len(extracted.Topics)
	for _, t := range extracted.Topics {
		if _, ok := byKey[topicKey(t.Name)]; ok {
			r.topicsMatched++
		} else {
			r.misses = append(r.misses, "unexpected topic "+fmt.Sprintf("%q", t.Name))
		}
	}

	// Objectives.
	r.objectivesExpected = len(expect.Objectives)
	r.objectivesExtracted = len(extracted.Meta.Objectives)
	used := make([]bool, len(expect.Objectives))
	for _, got := range extracted.Meta.Objectives {
		key := textKey(got.Value)
		found := false
		for i, want := range expect.Objectives {
			if used[i] {
				continue
			}
			if containsKey(key, textKey(want)) || containsKey(textKey(want), key) {
				used[i] = true
				found = true
				break
			}
		}
		if found {
			r.objectivesMatched++
		} else {
			r.misses = append(r.misses, "unexpected objective "+fmt.Sprintf("%q", got.Value))
		}
	}

	// Metadata.
	checkMeta := func(label, want, got string, contains bool) {
		if want == "" {
			return
		}
		r.metaChecked++
		ok := false
		if contains {
			ok = strings.Contains(strings.ToLower(got), strings.ToLower(want))
		} else {
			ok = strings.EqualFold(strings.TrimSpace(got), strings.TrimSpace(want))
		}
		if ok {
			r.metaCorrect++
		} else {
			r.misses = append(r.misses, fmt.Sprintf("%s=%q want %q", label, got, want))
		}
	}
	m := extracted.Meta
	checkMeta("title", expect.Meta.Title, m.Title.Value, false)
	checkMeta("code", expect.Meta.Code, m.CourseCode.Value, false)
	checkMeta("institution", expect.Meta.Institution, m.Institution.Value, false)
	checkMeta("semester", expect.Meta.Semester, m.Semester.Value, false)
	checkMeta("instructor", expect.Meta.Instructor, m.Instructor.Value, false)
	checkMeta("exam_date", expect.Meta.ExamDate, m.ExamDate.Value, false)
	checkMeta("description", expect.Meta.Description, m.Description.Value, true)
	checkMeta("department", expect.Meta.Department, m.Department.Value, false)

	// Assessment.
	r.assessExpected = len(expect.Assessment)
	r.assessExtracted = len(m.AssessmentItems)
	usedAssess := make([]bool, len(expect.Assessment))
	for _, got := range m.AssessmentItems {
		for i, want := range expect.Assessment {
			if usedAssess[i] {
				continue
			}
			if !strings.Contains(strings.ToLower(got.Name), strings.ToLower(want.Name)) {
				continue
			}
			if want.Weight != "" && got.Weight != want.Weight {
				continue
			}
			if want.Date != "" && got.Date != want.Date {
				continue
			}
			usedAssess[i] = true
			r.assessMatched++
			break
		}
	}
	for i, want := range expect.Assessment {
		if !usedAssess[i] {
			r.misses = append(r.misses, "missing assessment "+want.Name)
		}
	}

	// Mapping.
	for _, want := range expect.Topics {
		if want.Unmatched {
			r.unmatchedExpected++
			got, ok := extractedKeys[topicKey(want.Name)]
			if !ok {
				r.misses = append(r.misses, "unmatched topic not extracted "+want.Name)
				continue
			}
			tp := mappedByID[got.ID]
			if tp.ConceptID == "" {
				r.unmatchedCorrect++
			} else {
				r.misses = append(r.misses, fmt.Sprintf("forced %q -> %s", want.Name, tp.ConceptID))
			}
			continue
		}
		r.mappingLabelled++
		got, ok := extractedKeys[topicKey(want.Name)]
		if !ok {
			r.misses = append(r.misses, "labelled topic not extracted "+want.Name)
			continue
		}
		tp := mappedByID[got.ID]
		if tp.ConceptID == want.ConceptID {
			r.mappingCorrect++
			switch tp.Confidence {
			case ConfidenceHigh:
				r.highCount++
				r.highCorrect++
			case ConfidenceMedium:
				r.mediumCount++
				r.mediumCorrect++
			case ConfidenceLow:
				r.lowCount++
				r.lowCorrect++
			}
		} else {
			switch tp.Confidence {
			case ConfidenceHigh:
				r.highCount++
			case ConfidenceMedium:
				r.mediumCount++
			case ConfidenceLow:
				r.lowCount++
			}
			r.misses = append(r.misses, fmt.Sprintf("mapped %q -> %s want %s (%s)", want.Name, tp.ConceptID, want.ConceptID, tp.Confidence))
		}
		// Confusion matrix at subject-family level.
		wantDomain := domainOf(dag, want.ConceptID)
		gotDomain := "(unmatched)"
		if tp.ConceptID != "" {
			gotDomain = domainOf(dag, tp.ConceptID)
		}
		if r.confusion[wantDomain] == nil {
			r.confusion[wantDomain] = map[string]int{}
		}
		r.confusion[wantDomain][gotDomain]++
	}
	for _, want := range expect.Topics {
		if !want.Unmatched {
			continue
		}
		got, ok := extractedKeys[topicKey(want.Name)]
		if !ok {
			continue
		}
		tp := mappedByID[got.ID]
		gotDomain := "(unmatched)"
		if tp.ConceptID != "" {
			gotDomain = domainOf(dag, tp.ConceptID)
		}
		if r.confusion["(broad subject)"] == nil {
			r.confusion["(broad subject)"] = map[string]int{}
		}
		r.confusion["(broad subject)"][gotDomain]++
	}

	// Administrative false positives.
	r.adminLines = len(expect.AdminNoise)
	for _, noise := range expect.AdminNoise {
		key := topicKey(noise)
		if key == "" {
			continue
		}
		hit := false
		for _, t := range extracted.Topics {
			if containsKey(topicKey(t.Name), key) {
				hit = true
				r.misses = append(r.misses, "admin line became a topic "+fmt.Sprintf("%q", noise))
				break
			}
		}
		if hit {
			r.adminFalsePositives++
		}
	}
	return r
}

func domainOf(dag *concepts.DAG, conceptID string) string {
	if conceptID == "" {
		return "(unmatched)"
	}
	for _, c := range dag.Order() {
		if c.ID == conceptID {
			return c.Domain
		}
	}
	return "(unknown)"
}

func confusionReport(r *evalResult) string {
	rows := make([]string, 0, len(r.confusion))
	for want, got := range r.confusion {
		keys := make([]string, 0, len(got))
		for k := range got {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			parts = append(parts, fmt.Sprintf("%s=%d", k, got[k]))
		}
		rows = append(rows, want+" -> "+strings.Join(parts, " "))
	}
	sort.Strings(rows)
	return strings.Join(rows, "\n")
}
