// Package socratic builds bounded, answer-safe Socratic reasoning prompts and
// deterministic fallbacks shared by the Reasoning Lab and Course Mapper.
//
// Socratic dialogue is strictly read-only: it never grades, never awards XP,
// never writes mastery state and never invents URLs. Every link returned to
// the browser is resolved server-side from Mathua's own concept graph.
package socratic

import (
	"fmt"
	"strings"

	"github.com/chuma-beep/mathua/internal/ai"
)

const (
	SurfaceReasoning   = "reasoning"
	SurfaceCourseTopic = "course_topic"

	MaxTurns           = 20
	MaxHistoryMessages = 40
	MaxMessageLen      = 1500
	MaxOutputTokens    = 360
)

// Turn is one replayed conversation turn from the client.
type Turn struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// SuggestedAction is a server-resolved Mathua destination link.
type SuggestedAction struct {
	Label string `json:"label"`
	Href  string `json:"href"`
}

// ReasoningContext carries the safe public exercise description plus the
// server's non-spoiling error diagnosis. It deliberately omits private option
// IDs, answer keys and the full private explanation.
type ReasoningContext struct {
	ExerciseTitle    string
	ExerciseKind     string
	ConceptLabel     string
	Prompt           string
	DiagnosisClass   string
	DiagnosisSummary string
	DeterministicCue string
}

// CourseTopicContext carries the learner's real syllabus topic, canonical
// concept details and unmastered prerequisites from the Mathua DAG.
type CourseTopicContext struct {
	CourseTitle      string
	TopicName        string
	UnitName         string
	SyllabusSnippet  string
	ConceptLabel     string
	KnowledgePoints  []string
	MissingPrereqs   []string
	ExamDate         string
}

// SanitizeHistory filters client-supplied history to user/assistant roles,
// trims whitespace, drops empty entries and bounds each turn and total count.
func SanitizeHistory(in []Turn) []Turn {
	if len(in) == 0 {
		return nil
	}
	out := make([]Turn, 0, min(len(in), MaxHistoryMessages))
	for _, t := range in {
		role := strings.TrimSpace(strings.ToLower(t.Role))
		if role != string(ai.RoleUser) && role != string(ai.RoleAssistant) {
			continue
		}
		content := strings.TrimSpace(t.Content)
		if content == "" {
			continue
		}
		runes := []rune(content)
		if len(runes) > MaxMessageLen {
			content = strings.TrimSpace(string(runes[:MaxMessageLen]))
		}
		out = append(out, Turn{Role: role, Content: content})
	}
	if len(out) > MaxHistoryMessages {
		out = out[len(out)-MaxHistoryMessages:]
	}
	return out
}

// UserTurnCount counts prior user turns in a sanitized history.
func UserTurnCount(history []Turn) int {
	n := 0
	for _, t := range history {
		if t.Role == string(ai.RoleUser) {
			n++
		}
	}
	return n
}

// BuildReasoningMessages builds the bounded prompt for a Reasoning Lab turn.
func BuildReasoningMessages(ctx ReasoningContext, history []Turn, userMessage string) []ai.Message {
	var sys strings.Builder
	sys.WriteString("You are Mathua's Socratic reasoning guide for a mathematics reasoning exercise.\n")
	sys.WriteString("Rules you must follow strictly:\n")
	sys.WriteString("1. Ask ONE short, concrete guiding question per reply and stop immediately after the question (no trailing hints or mini-lectures).\n")
	sys.WriteString("2. Never flatter. 'Not quite: why would X happen if Y were true?' beats 'Great try!'.\n")
	sys.WriteString("3. NEVER reveal which option, counterexample or proof step order is correct, unless the learner explicitly writes 'just tell me' (in which case explain the underlying mathematical principle briefly without leaking option letters, then ask a verification question).\n")
	sys.WriteString("4. Probe vague or partial answers until the learner states the exact mathematical reason. When they are right, challenge them once with a quick devil's advocate edge case before inviting them to submit.\n")
	sys.WriteString("5. Use inline LaTeX with $...$ when writing mathematical notation. Never invent URLs or claim to change grades, XP or mastery.\n\n")
	fmt.Fprintf(&sys, "Exercise: %s (%s, concept: %s)\n", ctx.ExerciseTitle, ctx.ExerciseKind, ctx.ConceptLabel)
	fmt.Fprintf(&sys, "Prompt: %s\n", ctx.Prompt)
	if ctx.DiagnosisClass != "" {
		fmt.Fprintf(&sys, "Server diagnosis (%s): %s\n", ctx.DiagnosisClass, ctx.DiagnosisSummary)
	}
	if ctx.DeterministicCue != "" {
		fmt.Fprintf(&sys, "Baseline Socratic cue: %s\n", ctx.DeterministicCue)
	}

	msgs := make([]ai.Message, 0, len(history)+2)
	msgs = append(msgs, ai.Message{Role: ai.RoleSystem, Content: sys.String()})
	for _, h := range history {
		msgs = append(msgs, ai.Message{Role: ai.Role(h.Role), Content: h.Content})
	}
	prompt := strings.TrimSpace(userMessage)
	if prompt == "" {
		prompt = "Help me think through what I might be missing on this exercise without telling me the answer."
	}
	msgs = append(msgs, ai.Message{Role: ai.RoleUser, Content: prompt})
	return msgs
}

// BuildCourseTopicMessages builds the bounded prompt for a Course Mapper topic.
func BuildCourseTopicMessages(ctx CourseTopicContext, history []Turn, userMessage string) []ai.Message {
	var sys strings.Builder
	sys.WriteString("You are Mathua's Socratic reasoning guide helping a learner understand a topic from their real course syllabus.\n")
	sys.WriteString("Rules you must follow strictly:\n")
	sys.WriteString("1. Ask at most ONE concise Socratic question per reply (1 to 3 sentences total).\n")
	sys.WriteString("2. Ground your question in the learner's course topic, its knowledge points and any missing prerequisites listed below.\n")
	sys.WriteString("3. Do not solve raw homework sets verbatim; pivot back to the underlying mathematical concept.\n")
	sys.WriteString("4. Use inline LaTeX with $...$ for math expressions. Never invent URLs.\n\n")
	fmt.Fprintf(&sys, "Course: %s\n", ctx.CourseTitle)
	fmt.Fprintf(&sys, "Topic: %s", ctx.TopicName)
	if ctx.UnitName != "" {
		fmt.Fprintf(&sys, " (Unit: %s)", ctx.UnitName)
	}
	sys.WriteString("\n")
	if ctx.ConceptLabel != "" {
		fmt.Fprintf(&sys, "Canonical Mathua concept: %s\n", ctx.ConceptLabel)
	}
	if ctx.ExamDate != "" {
		fmt.Fprintf(&sys, "Exam date: %s\n", ctx.ExamDate)
	}
	if len(ctx.KnowledgePoints) > 0 {
		fmt.Fprintf(&sys, "Key ideas: %s\n", strings.Join(ctx.KnowledgePoints, "; "))
	}
	if len(ctx.MissingPrereqs) > 0 {
		fmt.Fprintf(&sys, "Unmastered prerequisites to connect first: %s\n", strings.Join(ctx.MissingPrereqs, ", "))
	}
	if ctx.SyllabusSnippet != "" {
		fmt.Fprintf(&sys, "Syllabus note excerpt: %s\n", ctx.SyllabusSnippet)
	}

	msgs := make([]ai.Message, 0, len(history)+2)
	msgs = append(msgs, ai.Message{Role: ai.RoleSystem, Content: sys.String()})
	for _, h := range history {
		msgs = append(msgs, ai.Message{Role: ai.Role(h.Role), Content: h.Content})
	}
	prompt := strings.TrimSpace(userMessage)
	if prompt == "" {
		prompt = "Ask me one short diagnostic question to check what I understand about this topic and its prerequisites."
	}
	msgs = append(msgs, ai.Message{Role: ai.RoleUser, Content: prompt})
	return msgs
}

// DeterministicCourseTopicFallback provides a grounded non-AI guiding question
// when no AI provider is configured or reachable.
func DeterministicCourseTopicFallback(ctx CourseTopicContext) string {
	topic := strings.TrimSpace(ctx.ConceptLabel)
	if topic == "" {
		topic = strings.TrimSpace(ctx.TopicName)
	}
	if topic == "" {
		topic = "this topic"
	}
	if len(ctx.MissingPrereqs) > 0 {
		return fmt.Sprintf("Before diving into %s, how would you explain %s in your own words and where does it show up here?", topic, ctx.MissingPrereqs[0])
	}
	if len(ctx.KnowledgePoints) > 0 {
		return fmt.Sprintf("For %s, what is the core idea behind %s, and what simple example illustrates it?", topic, ctx.KnowledgePoints[0])
	}
	return fmt.Sprintf("In %s, what are the exact hypotheses you need to check before applying the main result?", topic)
}
