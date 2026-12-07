package server

import (
	"context"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/chuma-beep/mathua/internal/coursemapper"
)

// The AI mapping stage is optional. When it is off, when the learner has used
// the day's allowance, or when the provider fails, the deterministic mapper
// answers instead, so an upload never depends on a network call succeeding.

const (
	courseMapperAISlots       = 2
	courseMapperAIDailyCapped = 10
)

// courseMapperExtractionSlots bounds how many documents are parsed or mapped at
// once. pdftotext and DOCX parsing are process work, and the deployment runs on
// a small machine.
var courseMapperExtractionSlots = make(chan struct{}, courseMapperAISlots)

func acquireCourseMapperSlot() bool {
	select {
	case courseMapperExtractionSlots <- struct{}{}:
		return true
	default:
		return false
	}
}

func releaseCourseMapperSlot() { <-courseMapperExtractionSlots }

// courseMapperAIBudget is an in-memory daily allowance per learner. Losing the
// count on restart costs at most one extra allowance and is preferable to a
// schema change for a soft cost control.
type courseMapperAIBudget struct {
	mu   sync.Mutex
	day  string
	used map[string]int
}

func (b *courseMapperAIBudget) take(studentID string, now time.Time) bool {
	if studentID == "" {
		return false
	}
	today := now.UTC().Format("2006-01-02")
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.day != today {
		b.day = today
		b.used = map[string]int{}
	}
	if b.used[studentID] >= courseMapperAIDailyCapped {
		return false
	}
	b.used[studentID]++
	return true
}

// courseMapperAIPipelineDisabled reports whether the operator explicitly
// switched the hybrid pipeline off.
func courseMapperAIPipelineDisabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("MATHUA_COURSE_MAPPER_AI_PIPELINE"))) {
	case "0", "false", "off", "no":
		return true
	}
	return false
}

// courseMapperAIPipelineOn reports whether the hybrid pipeline may run. The
// empty value follows the AI chain, so an installation with a configured
// provider gets the pipeline and one without it does not.
func (s *Server) courseMapperAIPipelineOn() bool {
	if s.aiChain == nil || !s.aiChain.Enabled() {
		return false
	}
	return !courseMapperAIPipelineDisabled()
}

// mapCourseDocument returns the topics for a document and the diagnostics that
// describe how they were produced. It never fails: the deterministic mapper is
// the floor.
func (s *Server) mapCourseDocument(ctx context.Context, studentID string, doc *coursemapper.ExtractedDocument) ([]coursemapper.Topic, []string) {
	mapper := coursemapper.NewMapper(s.eng.GetDAG())
	if doc != nil && doc.EmptyReason == coursemapper.EmptyReasonNoText {
		topics := mapper.MapDocument(doc)
		return topics, append([]string{}, doc.Diagnostics...)
	}
	if courseMapperAIPipelineDisabled() {
		topics := mapper.MapDocument(doc)
		return topics, append([]string{}, doc.Diagnostics...)
	}
	chain, isBYOK := s.aiChainForStudentTask(ctx, studentID, "course_map_extract")
	if chain == nil || !chain.Enabled() {
		topics := mapper.MapDocument(doc)
		return topics, append([]string{}, doc.Diagnostics...)
	}
	if !isBYOK && !s.courseMapperAIBudget.take(studentID, time.Now()) {
		topics := mapper.MapDocument(doc)
		return topics, append(append([]string{}, doc.Diagnostics...), "ai_extract=fallback:daily_cap")
	}
	aiCtx, cancel := context.WithTimeout(ctx, coursemapper.AIPipelineTimeout)
	defer cancel()
	result, err := coursemapper.AIMapDocument(aiCtx, chain, s.eng.GetDAG(), doc)
	if err != nil {
		topics := mapper.MapDocument(doc)
		return topics, append(append([]string{}, doc.Diagnostics...), "ai_extract=fallback:"+courseMapperFallbackReason(err))
	}
	return result.Topics, append(append([]string{}, doc.Diagnostics...), result.Diagnostics...)
}

// courseMapperFallbackReason keeps provider internals out of the stored map.
// The full error is logged by the caller when it matters.
func courseMapperFallbackReason(err error) string {
	if err == nil {
		return "none"
	}
	switch {
	case strings.Contains(err.Error(), "context deadline exceeded"), strings.Contains(err.Error(), "timeout"):
		return "timeout"
	case strings.Contains(err.Error(), "disabled"):
		return "disabled"
	default:
		return "provider"
	}
}
