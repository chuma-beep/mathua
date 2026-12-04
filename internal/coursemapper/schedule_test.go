package coursemapper

import (
	"strings"
	"testing"
)

// Harvard and Berkeley publish prose syllabi with a dated lecture table and no
// contents page. Before the schedule parser both produced junk: 89 topics on
// the Harvard syllabus, 34 on Berkeley, most of them sentences.
func TestScheduleTopicsReadsATrailingDateTable(t *testing.T) {
	pages := []PageText{{Page: 3, Text: strings.Join([]string{
		"Hour by hour syllabus",
		"1   What is Calculus?                 Jan 25 Mon",
		"2   Functions                         Jan 27 Wed",
		"3   Limits                            Jan 29 Fri",
		"4   Continuity                        Feb   1 Mon",
		"5   Intermediate value theorem        Feb   3 Wed",
		"Wellness day no class                 Feb   5 Fri",
		"6   A fundamental theorem             Feb   8 Mon",
		"7   Rate of Change                    Feb  10 Wed",
		"8   Derivative as a function          Feb  12 Fri",
	}, "\n")}}
	topics := parseScheduleTopics(pages)
	if len(topics) < 7 {
		t.Fatalf("expected at least 7 topics, got %d: %v", len(topics), names(topics))
	}
	want := []string{"What is Calculus?", "Functions", "Limits", "Continuity", "A fundamental theorem"}
	for _, w := range want {
		if !hasName(topics, w) {
			t.Errorf("missing topic %q in %v", w, names(topics))
		}
	}
	for _, topic := range topics {
		if strings.Contains(topic.Name, "no class") || strings.HasSuffix(topic.Name, " day") {
			t.Errorf("event row became a topic: %q", topic.Name)
		}
	}
	if topics[0].SourceLocation != "p.3" {
		t.Errorf("source location = %q, want p.3", topics[0].SourceLocation)
	}
}

func TestScheduleTopicsReadsALeadingDateList(t *testing.T) {
	pages := []PageText{{Page: 9, Text: strings.Join([]string{
		"Tentative course outline",
		"September 05  Class overview, review of algebra and functions",
		"September 07  More functions: examples, inverses, iteration",
		"September 12  Introduction to limits",
		"September 14  Limit laws and continuity",
		"September 19  Computing limits and the squeeze theorem",
		"October 03  Chain rule",
		"October 05  Implicit differentiation and inverse functions",
		"November 21  Holiday",
		"December 07  Review",
		"TBD  Final exam",
	}, "\n")}}
	topics := parseScheduleTopics(pages)
	if len(topics) < 6 {
		t.Fatalf("expected at least 6 topics, got %d: %v", len(topics), names(topics))
	}
	if !hasName(topics, "Introduction to limits") || !hasName(topics, "Chain rule") {
		t.Errorf("missing expected topics in %v", names(topics))
	}
	for _, topic := range topics {
		low := strings.ToLower(topic.Name)
		if low == "holiday" || low == "review" || low == "final exam" {
			t.Errorf("event row became a topic: %q", topic.Name)
		}
	}
}

func TestScheduleTopicsIgnoresADocumentWithoutDates(t *testing.T) {
	pages := []PageText{{Page: 1, Text: "A proportion is an equation between two ratios.\n\nChapter 1\nRatios and rates\n"}}
	if topics := parseScheduleTopics(pages); topics != nil {
		t.Fatalf("expected no schedule topics, got %v", names(topics))
	}
}

func names(topics []ExtractedTopic) []string {
	out := make([]string, 0, len(topics))
	for _, topic := range topics {
		out = append(out, topic.Name)
	}
	return out
}

func hasName(topics []ExtractedTopic, want string) bool {
	for _, topic := range topics {
		if topic.Name == want {
			return true
		}
	}
	return false
}
