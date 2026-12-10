package coursemapper

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode"

	"github.com/chuma-beep/mathua/internal/concepts"
)

// Confidence thresholds are calibrated against the Stage 2 evaluation corpus.
// A score below LowThreshold is unmatched, not forced into a nearby concept.
const (
	HighThreshold   = 0.80
	MediumThreshold = 0.58
	LowThreshold    = 0.50
)

type scoredCandidate struct {
	idx   *conceptIndex
	score float64
}

type kpIndex struct {
	ordinal int
	text    string
	tokens  map[string]bool
}

type conceptIndex struct {
	concept     *concepts.Concept
	label       string
	labelTokens map[string]bool
	domain      string
	subdomain   string
	kp          []kpIndex
	depth       int
	allTokens   map[string]bool
}

// Mapper maps extracted topics onto the canonical DAG. It uses deterministic
// lexical evidence, subject classification, modifier compatibility, prose
// mentions scanning and the real prerequisite graph. It never invents a concept.
type Mapper struct {
	dag      *concepts.DAG
	indexes  []conceptIndex
	idf      map[string]float64
	byID     map[string]*conceptIndex
	mentions *mentionIndex
	embedder *embeddingReranker
}

func NewMapper(dag *concepts.DAG) *Mapper {
	m := &Mapper{
		dag:      dag,
		idf:      map[string]float64{},
		byID:     map[string]*conceptIndex{},
		embedder: newEmbeddingRerankerFromEnv(),
	}
	if dag == nil {
		return m
	}
	df := map[string]int{}
	for _, c := range dag.Order() {
		idx := conceptIndex{
			concept:     c,
			label:       normalisePhrase(c.Label),
			labelTokens: contentTokens(c.Label),
			domain:      c.Domain,
			subdomain:   c.Subdomain,
			depth:       0,
			allTokens:   map[string]bool{},
		}
		for t := range idx.labelTokens {
			idx.allTokens[t] = true
		}
		for _, kp := range c.KnowledgePoints {
			text := kp.Title + " " + strings.Join(kp.Subgoals, " ")
			tokens := contentTokens(text)
			idx.kp = append(idx.kp, kpIndex{ordinal: kp.Ordinal, text: text, tokens: tokens})
			for t := range tokens {
				idx.allTokens[t] = true
			}
		}
		for t := range idx.allTokens {
			df[t]++
		}
		m.indexes = append(m.indexes, idx)
	}
	for i := range m.indexes {
		m.byID[m.indexes[i].concept.ID] = &m.indexes[i]
	}
	n := float64(len(m.indexes))
	for token, count := range df {
		m.idf[token] = math.Log(1 + n/(1+float64(count)))
	}
	for i := range m.indexes {
		idx := &m.indexes[i]
		depth := 0
		for _, p := range m.dag.PrereqsOf(idx.concept.ID) {
			if pi := m.byID[p.ID]; pi != nil && pi.depth+1 > depth {
				depth = pi.depth + 1
			}
		}
		idx.depth = depth
	}
	m.mentions = buildMentionIndex(dag, m.byID)
	return m
}

// MapDocument maps every extracted topic and runs Stage 4 (Direction B mentions
// scan), Stage 5.2 (Rescue on unplaced topics) and Stage 6 (Origin assembly).
func (m *Mapper) MapDocument(doc *ExtractedDocument) []Topic {
	if doc == nil {
		return nil
	}
	if doc.EmptyReason == EmptyReasonNoText {
		doc.Origin = OriginEmpty
		return []Topic{}
	}

	// Direction A: outline or schedule topics exist (R8.1, R8.2).
	if len(doc.Topics) > 0 {
		if doc.Origin == "" {
			doc.Origin = OriginOutline
		}
		votes := map[string]int{}
		var order []string
		for _, topic := range doc.Topics {
			if domain, score := m.classifyDomain(contentTokens(topic.Name)); domain != "" && score >= 0.5 {
				if votes[domain] == 0 {
					order = append(order, domain)
				}
				votes[domain]++
			}
		}
		preferred := ""
		best := 0
		for _, domain := range order {
			if votes[domain] > best {
				preferred, best = domain, votes[domain]
			}
		}
		out := make([]Topic, 0, len(doc.Topics))
		for i, topic := range doc.Topics {
			// A pre-bound Direction B topic skips the lexical scorer (R4.12).
			if topic.ConceptID != "" {
				if c := m.dag.Concept(topic.ConceptID); c != nil {
					mapped := m.mentionTopic(i, MentionMatch{
						ConceptID:    c.ID,
						ConceptLabel: c.Label,
						Domain:       c.Domain,
						Mentions:     maxInt(1, topic.Mentions),
						FirstPage:    maxInt(1, topic.Page),
						BestEvidence: topic.Evidence,
						StrongCount:  1,
					})
					if topic.ID != "" {
						mapped.ID = topic.ID
					}
					out = append(out, mapped)
					continue
				}
			}
			mapped := m.MapTopicWithDomain(topic, preferred)
			if mapped.ID == "" {
				mapped.ID = fmt.Sprintf("t%d", i+1)
			}
			out = append(out, mapped)
		}

		// Stage 5.2: Rescue unmatched topics using their segment text or snippet (R5.2-R5.5).
		mappedCount, unplacedCount, rescuedCount := 0, 0, 0
		distinctConcepts := map[string]bool{}
		siblingsByParent := map[string]map[string]bool{}
		for _, t := range out {
			if t.ConceptID != "" {
				mappedCount++
				distinctConcepts[t.ConceptID] = true
				key := strings.ToLower(strings.TrimSpace(t.Parent))
				if siblingsByParent[key] == nil {
					siblingsByParent[key] = map[string]bool{}
				}
				siblingsByParent[key][t.ConceptID] = true
			} else {
				unplacedCount++
			}
		}

		// An outline that places nothing, a noisy outline of four or more
		// heading-shaped lines that places fewer than three concepts, or a
		// large repeated-header list where many lines collapse to a handful of
		// concepts is weak evidence of real structure. Scan the document body
		// and move to mentions when the prose carries substantially more real
		// concepts, while preserving small legitimate 1-3 topic syllabi.
		collapsedHeaders := len(out) >= 12 && len(distinctConcepts) <= 5 && len(distinctConcepts)*4 <= len(out)
		noisyOutline := (mappedCount == 0 && len(out) > 0) || (len(out) >= 4 && mappedCount < 3) || collapsedHeaders
		if noisyOutline {
			scan := m.ScanMentions(documentSegments(doc))
			doc.Diagnostics = append(doc.Diagnostics, fmt.Sprintf("mentions=%d accepted=%d rejected=%d", scan.TotalMentions, scan.AcceptedCount, scan.RejectedCount))
			minAccepted := 2
			if len(distinctConcepts) > 0 {
				minAccepted = maxInt(3, len(distinctConcepts)*2)
			}
			if collapsedHeaders {
				minAccepted = maxInt(6, len(distinctConcepts)*2)
			}
			if len(scan.Accepted) >= minAccepted {
				doc.Origin = OriginMentions
				doc.EmptyReason = ""
				topics := make([]Topic, 0, len(scan.Accepted))
				for i, match := range scan.Accepted {
					topics = append(topics, m.mentionTopic(i, match))
				}
				doc.Diagnostics = append(doc.Diagnostics, fmt.Sprintf("origin_moved=mentions topics=%d", len(topics)), fmt.Sprintf("mapped=%d unplaced=0 rescued=0", len(topics)))
				return topics
			}
		}

		sharedText := sharedSegmentTexts(doc.Segments)
		suggested := map[string]bool{}
		for i := range out {
			if out[i].ConceptID != "" {
				continue
			}
			rescueText, page := rescueTextForTopic(doc, doc.Topics[i])
			if rescueText == "" || sharedText[rescueText] {
				continue
			}
			exclude := mergeExclude(siblingsByParent[strings.ToLower(strings.TrimSpace(out[i].Parent))], suggested)
			cands := m.Rescue(rescueText, page, exclude)
			if len(cands) == 0 {
				continue
			}
			for _, cand := range cands {
				suggested[cand.ConceptID] = true
			}
			out[i].Suggested = cands
			rescuedCount++
		}
		doc.Diagnostics = append(doc.Diagnostics, fmt.Sprintf("mapped=%d unplaced=%d rescued=%d", mappedCount, unplacedCount, rescuedCount))
		return out
	}

	// Direction B: No outline or schedule found; run mentions scan over segments (R8.1, R8.3).
	segs := documentSegments(doc)
	scan := m.ScanMentions(segs)
	doc.Diagnostics = append(doc.Diagnostics, fmt.Sprintf("mentions=%d accepted=%d rejected=%d", scan.TotalMentions, scan.AcceptedCount, scan.RejectedCount))
	if len(scan.Accepted) > 0 {
		doc.Origin = OriginMentions
		doc.EmptyReason = ""
		out := make([]Topic, 0, len(scan.Accepted))
		for i, match := range scan.Accepted {
			out = append(out, m.mentionTopic(i, match))
		}
		doc.Diagnostics = append(doc.Diagnostics, fmt.Sprintf("mapped=%d unplaced=0 rescued=0", len(out)))
		return out
	}

	doc.Origin = OriginEmpty
	if !hasReadableText(joinSegmentTexts(segs), maxInt(1, doc.PageCount)) {
		doc.EmptyReason = EmptyReasonNoText
		for _, diag := range doc.Diagnostics {
			if strings.HasPrefix(diag, "format=pdf") {
				doc.NeedsOCR = true
				break
			}
		}
		doc.Diagnostics = append(doc.Diagnostics, "empty_reason=no_text")
		return []Topic{}
	}
	doc.EmptyReason = EmptyReasonNoConcepts
	doc.Diagnostics = append(doc.Diagnostics, "empty_reason=no_concepts")
	return []Topic{}
}

func joinSegmentTexts(segs []Segment) string {
	var b strings.Builder
	for _, s := range segs {
		if s.Heading != "" {
			b.WriteString(s.Heading)
			b.WriteByte('\n')
		}
		if s.Text != "" {
			b.WriteString(s.Text)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func isGlyphNoiseRune(r rune) bool {
	if r == '\uFFFD' || (r < 0x20 && !unicode.IsSpace(r)) {
		return true
	}
	if (r >= 0xE000 && r <= 0xF8FF) || (r >= 0xF0000 && r <= 0xFFFFD) || (r >= 0x100000 && r <= 0x10FFFD) {
		return true
	}
	return false
}

// hasReadableText distinguishes real text from empty or broken-encoding glyph
// streams (such as math-font PDFs without a /ToUnicode map) so unreadable files
// are reported as no_text / needs_ocr rather than no_concepts.
func hasReadableText(text string, pageCount int) bool {
	var nonSpace, letters, noiseRunes, words3 int
	runLen := 0
	var prevRune rune
	allSame := true

	flushWord := func() {
		if runLen >= 3 && !allSame {
			words3++
		}
		runLen = 0
		prevRune = 0
		allSame = true
	}

	for _, r := range text {
		if unicode.IsSpace(r) {
			flushWord()
			continue
		}
		nonSpace++
		if isGlyphNoiseRune(r) {
			noiseRunes++
			flushWord()
			continue
		}
		if unicode.IsLetter(r) {
			letters++
			low := unicode.ToLower(r)
			if runLen == 0 {
				prevRune = low
				allSame = true
			} else if low != prevRune {
				allSame = false
			}
			runLen++
			continue
		}
		flushWord()
	}
	flushWord()

	if letters < 6 || words3 == 0 {
		return false
	}
	// A multi-page PDF with only a stray watermark or signature stamp (for
	// example a single name or scanner footer across dozens of image pages)
	// is a scanned document, not readable text.
	if pageCount >= 3 && words3 < min(pageCount*2, 12) {
		return false
	}
	if nonSpace >= 40 {
		letterRatio := float64(letters) / float64(nonSpace)
		noiseRatio := float64(noiseRunes) / float64(nonSpace)
		if noiseRatio >= 0.25 && words3 < 15 {
			return false
		}
		if letterRatio < 0.15 && words3 < 15 {
			return false
		}
		if pageCount >= 3 && words3 < pageCount*2 && letterRatio < 0.30 {
			return false
		}
	}
	return true
}

// documentSegments returns the segments to scan, rebuilding them from sections
// when the extractor did not record any.
func documentSegments(doc *ExtractedDocument) []Segment {
	if doc == nil {
		return nil
	}
	if len(doc.Segments) > 0 {
		return doc.Segments
	}
	segs := make([]Segment, 0, len(doc.Sections))
	for _, sec := range doc.Sections {
		segs = append(segs, Segment{
			Heading:   sec.Heading,
			Level:     sec.Level,
			Page:      maxInt(1, sec.Page),
			EndPage:   maxInt(maxInt(1, sec.Page), sec.EndPage),
			Text:      sec.Text,
			Truncated: sec.Truncated,
		})
	}
	return segs
}

// sharedSegmentTexts reports the segment bodies that more than one heading
// carries. A page-granular segmentation gives every heading on a page the same
// text, so rescuing from it attaches the same candidate to unrelated topics.
func sharedSegmentTexts(segments []Segment) map[string]bool {
	count := map[string]int{}
	for _, seg := range segments {
		text := strings.TrimSpace(seg.Text)
		if text == "" {
			continue
		}
		count[text]++
	}
	shared := map[string]bool{}
	for text, n := range count {
		if n > 1 {
			shared[text] = true
		}
	}
	return shared
}

func mergeExclude(a, b map[string]bool) map[string]bool {
	out := make(map[string]bool, len(a)+len(b))
	for k := range a {
		out[k] = true
	}
	for k := range b {
		out[k] = true
	}
	return out
}

// rescueTextForTopic picks the unmatched topic's own segment text when segmented
// by heading, or falls back to its section snippet when the document has only a
// whole-document segment (R5.2).
func rescueTextForTopic(doc *ExtractedDocument, topic ExtractedTopic) (string, int) {
	page := maxInt(1, topic.Page)
	if len(doc.Segments) == 1 && doc.Segments[0].Heading == "" {
		if strings.TrimSpace(topic.Snippet) != "" {
			return topic.Snippet, page
		}
		return "", page
	}
	nameLow := strings.ToLower(strings.TrimSpace(topic.Name))
	if nameLow != "" {
		for _, seg := range doc.Segments {
			hLow := strings.ToLower(strings.TrimSpace(seg.Heading))
			if hLow != "" && (hLow == nameLow || strings.Contains(hLow, nameLow)) {
				if strings.TrimSpace(seg.Text) != "" {
					return seg.Text, maxInt(1, seg.Page)
				}
			}
		}
	}
	if strings.TrimSpace(topic.Snippet) != "" {
		return topic.Snippet, page
	}
	return "", page
}

// MapTopic maps one topic without document-level subject context.
func (m *Mapper) MapTopic(topic ExtractedTopic) Topic {
	return m.MapTopicWithDomain(topic, "")
}

// MapTopicWithDomain maps one topic and uses preferredDomain only as a
// tie-breaker.

// genericTopicWords are the section names that say nothing about the subject.
// They borrow their meaning from the unit that contains them.
var genericTopicWords = map[string]bool{
	"definition": true, "definitions": true, "introduction": true, "overview": true,
	"summary": true, "applications": true, "application": true, "examples": true,
	"example": true, "exercises": true, "exercise": true, "properties": true,
	"property": true, "types": true, "type": true, "methods": true, "method": true,
	"techniques": true, "technique": true, "theorems": true, "theorem": true,
	"proof": true, "proofs": true, "problems": true, "problem": true, "review": true,
	"notation": true, "basics": true, "concepts": true, "rules": true,
	"operations": true, "formulae": true, "formulas": true,
}

// genericTopicEvidence reports whether a title that names no subject of its own
// ("Definition", "Theorem") is supported by body text that says something the
// unit does not already say. Without that, a parent word such as "series"
// alone would pull the topic into an unrelated series concept.
func genericTopicEvidence(snippet, parent map[string]bool, idx *conceptIndex) bool {
	if len(snippet) == 0 {
		return false
	}
	for token := range snippet {
		if parent[token] || genericTopicWords[token] {
			continue
		}
		if idx.labelTokens[token] || idx.allTokens[token] {
			return true
		}
	}
	return false
}

func allGenericTokens(tokens map[string]bool) bool {
	if len(tokens) == 0 || len(tokens) > 3 {
		return false
	}
	for token := range tokens {
		if !genericTopicWords[token] {
			return false
		}
	}
	return true
}

func (m *Mapper) MapTopicWithDomain(topic ExtractedTopic, preferredDomain string) Topic {
	t := Topic{
		ID:             topic.ID,
		OriginalName:   topic.Name,
		Name:           topic.Name,
		SourceLocation: topic.SourceLocation,
		Parent:         topic.Parent,
		Level:          topic.Level,
		Status:         TopicUnmatched,
		Confidence:     ConfidenceUnmatched,
	}
	if m.dag == nil || len(m.indexes) == 0 {
		t.Rationale = "The canonical concept graph is unavailable, so this topic was left unmatched."
		return t
	}
	phrase := normaliseTopicPhrase(topic.Name)
	tokens := contentTokens(topic.Name + " " + strings.Join(topic.Objectives, " "))
	parentTokens := contentTokens(topic.Parent)
	// A subtopic such as "3.1 Definition" carries no subject of its own. Its
	// unit does, so the unit is read as context rather than as a second title.
	// A short name that does carry a subject, such as "Simpson's Rule", keeps
	// its own words; merging the unit there would bury the alias.
	titleGeneric := allGenericTokens(tokens)
	if titleGeneric && len(parentTokens) > 0 {
		phrase = normaliseTopicPhrase(topic.Name + " " + topic.Parent)
		for token := range parentTokens {
			tokens[token] = true
		}
	}
	domainTokens := cloneTokens(tokens)
	// The unit supplies subject context that the section title omits:
	// "Function of a Function" is a one-variable chain rule on its own, but
	// under "Partial Differentiation" it is the multivariable version.
	for token := range parentTokens {
		domainTokens[token] = true
	}
	for token := range subjectTokens(topic.Name + " " + strings.Join(topic.Objectives, " ") + " " + topic.Parent) {
		domainTokens[token] = true
	}
	domain, domainScore := m.classifyDomain(domainTokens)
	// A multi-domain course such as a modular calculus and numerical analysis
	// text must not be forced into one subject. The unit decides when the line
	// itself is silent, and the document preference is only the last resort.
	if domainScore < 0.5 && len(parentTokens) > 0 {
		parentDomainTokens := cloneTokens(parentTokens)
		for token := range subjectTokens(topic.Parent) {
			parentDomainTokens[token] = true
		}
		if parentDomain, parentScore := m.classifyDomain(parentDomainTokens); parentScore >= 0.5 {
			domain = parentDomain
			domainScore = parentScore * 0.75
		}
	}
	if preferredDomain != "" && domainScore < 0.5 {
		domain = preferredDomain
	}
	if isBroadTopic(phrase) {
		t.Rationale = "This is a broad subject name, not a specific concept. It is left unmatched; the closest concepts are suggestions only."
		t.Supporting = m.supporting(tokens, parentTokens, domain, 4)
		return t
	}
	if containsAny(phrase, "assessment", "grading", "exam", "grading policy") {
		t.Rationale = "This line is assessment or administrative text, not a mathematical topic."
		return t
	}
	if len(tokens) == 0 {
		t.Rationale = "The topic has no searchable mathematical terms."
		return t
	}
	snippetTokens := contentTokens(topic.Snippet)
	aliasID := exactAlias(topic.Name)
	if aliasID == "" {
		aliasID = canonicalAlias(phrase)
	}
	if aliasID != "" {
		if idx := m.byID[aliasID]; idx != nil && parentTokens["partial"] {
			if override := domainAlias(phrase, "partial_context"); override != "" {
				aliasID = override
				idx = m.byID[aliasID]
			}
		}
		if idx := m.byID[aliasID]; idx != nil {
			// The same words can name different concepts in different
			// subjects: "chain rule" is a calculus I derivative but a
			// multivariable rule in a calculus III unit, and "Simpson's
			// rule" belongs to numerical analysis there. A strong subject
			// for the topic overrides the default destination.
			if domain != "" && domainScore >= 0.5 && idx.domain != domain {
				// Only a recorded override moves the alias. Dropping it
				// otherwise let a subject misclassification such as reading
				// "Vectors in Space" as linear algebra send an exact name to a
				// weaker neighbour.
				if override := domainAlias(phrase, domain); override != "" {
					aliasID = override
					idx = m.byID[aliasID]
				}
			}
		}
	}
	if aliasID != "" {
		if idx := m.byID[aliasID]; idx != nil {
			t.ConceptID = idx.concept.ID
			t.ConceptLabel = idx.concept.Label
			t.Confidence = ConfidenceHigh
			t.Status = TopicSuggested
			t.Rationale = fmt.Sprintf("Canonical syllabus phrase matched %q in the %s family.", idx.concept.Label, humanDomain(idx.domain))
			t.KPOrdinals = m.kpOrdinals(tokens, idx)
			t.DirectPrerequisites = directPrereqIDs(m.dag, idx.concept.ID)
			t.TransitivePrerequisites = transitivePrereqIDs(m.dag, idx.concept.ID)
			return t
		}
	}

	var candidates []scoredCandidate
	for i := range m.indexes {
		idx := &m.indexes[i]
		if !sharesCoreToken(tokens, idx) && !(allGenericTokens(tokens) && sharesCoreToken(parentTokens, idx)) {
			continue
		}
		// A title such as "Definition" says nothing on its own, and the unit
		// name would send it to whichever concept shares the unit's words. It
		// earns a match only when its own text names something the unit does not.
		if titleGeneric && !genericTopicEvidence(snippetTokens, parentTokens, idx) {
			continue
		}
		// A title of one or two words carries too little evidence for a
		// token-overlap match: "Conditions" is not numerical conditioning and
		// "Number Theory" is not a condition number. Such a title must name
		// the concept's own head word, and a weak subject must match the
		// label outright.
		if len(tokens) <= 2 {
			head := headContentToken(topic.Name)
			if head == "" || !(idx.labelTokens[head] || idx.allTokens[head]) {
				continue
			}
			if domainScore < 0.5 && normaliseTopicPhrase(idx.concept.Label) != phrase {
				continue
			}
		}
		score := m.scoreTopic(phrase, tokens, parentTokens, snippetTokens, domain, domainScore, preferredDomain, idx)
		if score > 0 {
			candidates = append(candidates, scoredCandidate{idx: idx, score: score})
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if math.Abs(candidates[i].score-candidates[j].score) > 0.015 {
			return candidates[i].score > candidates[j].score
		}
		if candidates[i].idx.domain == preferredDomain && candidates[j].idx.domain != preferredDomain {
			return true
		}
		if candidates[i].idx.domain != preferredDomain && candidates[j].idx.domain == preferredDomain {
			return false
		}
		return candidates[i].idx.depth < candidates[j].idx.depth
	})
	if m.embedder != nil && m.embedder.enabled() && len(candidates) >= 2 {
		m.embedder.rerank(topic.Name, candidates)
		sort.SliceStable(candidates, func(i, j int) bool {
			if math.Abs(candidates[i].score-candidates[j].score) > 0.015 {
				return candidates[i].score > candidates[j].score
			}
			return candidates[i].idx.depth < candidates[j].idx.depth
		})
	}
	if len(candidates) == 0 || candidates[0].score < LowThreshold {
		t.Rationale = "No canonical concept has enough specific evidence for a defensible match."
		t.Supporting = m.supporting(tokens, parentTokens, domain, 4)
		return t
	}
	bestCandidate := candidates[0]
	t.ConceptID = bestCandidate.idx.concept.ID
	t.ConceptLabel = bestCandidate.idx.concept.Label
	t.Confidence = confidenceFor(bestCandidate.score)
	t.Rationale = m.rationale(phrase, tokens, bestCandidate, domain)
	t.KPOrdinals = m.kpOrdinals(tokens, bestCandidate.idx)
	t.Status = TopicSuggested
	t.DirectPrerequisites = directPrereqIDs(m.dag, bestCandidate.idx.concept.ID)
	t.TransitivePrerequisites = transitivePrereqIDs(m.dag, bestCandidate.idx.concept.ID)
	if t.Confidence != ConfidenceHigh {
		t.Supporting = m.supporting(tokens, parentTokens, domain, 4, bestCandidate.idx.concept.ID)
	}
	return t
}

// headContentToken returns the last word of a title after the same folding the
// rest of the mapper uses. English noun phrases put the subject last, so it is
// the word that decides what a two-word title is about.
func headContentToken(name string) string {
	words := strings.Fields(normaliseTopicPhrase(name))
	for i := len(words) - 1; i >= 0; i-- {
		token := mathStem(singular(words[i]))
		if token == "" || stopwords[token] || genericTopicWords[token] {
			continue
		}
		return token
	}
	return ""
}

func (m *Mapper) scoreTopic(phrase string, topic, parent, snippet map[string]bool, domain string, domainScore float64, preferred string, idx *conceptIndex) float64 {
	if phrase != "" && phrase == idx.label {
		base := 0.96
		if preferred != "" && idx.domain == preferred {
			base += 0.04
		}
		return base
	}
	if phrase != "" && (containsPhrase(phrase, idx.label) || containsPhrase(idx.label, phrase)) {
		base := 0.90
		if preferred != "" && idx.domain == preferred {
			base += 0.04
		}
		return math.Min(1, base)
	}
	if structuralConflict(topic, idx.labelTokens) || structureOnlyEvidence(topic, idx.labelTokens) || weakSingleTokenOverlap(topic, idx.labelTokens) {
		return 0
	}
	labelCoverage := m.weightedCoverage(topic, idx.labelTokens)
	topicCoverage := m.weightedCoverage(idx.labelTokens, topic)
	jaccard := m.weightedJaccard(topic, idx.labelTokens)
	bestKP := bestKPCoverage(m, topic, idx)
	base := 0.40*labelCoverage + 0.20*topicCoverage + 0.20*jaccard + 0.20*bestKP
	// The unit that contains a topic is context, not a second title. It can
	// lift a section such as "Definition" towards its subject, so it is
	// weighted below the topic's own words rather than merged into them.
	if len(parent) > 0 {
		parentCoverage := 0.5*m.weightedCoverage(parent, idx.labelTokens) + 0.5*bestKPCoverage(m, parent, idx)
		base = 0.38*labelCoverage + 0.18*topicCoverage + 0.18*jaccard + 0.16*bestKP + 0.10*parentCoverage
	}
	if len(snippet) > 0 {
		base += 0.06 * m.weightedCoverage(snippet, idx.allTokens)
	}
	if domain != "" {
		if idx.domain == domain {
			base += 0.14
		} else if domainScore >= 0.5 {
			base -= 0.18
		}
	}
	if preferred != "" && idx.domain == preferred {
		base += 0.04
	}
	// A concept whose label carries a modifier the topic does not mention is
	// not the concept the topic names. Only the label is evidence here: a
	// knowledge point may legitimately use words the title omits, which is why
	// this used to over-penalise correct matches.
	penalty := 0.0
	extraModifiers := 0
	for token := range idx.labelTokens {
		if isModifier(token) && !topic[token] && !parent[token] {
			extraModifiers++
		}
	}
	if extraModifiers > 0 {
		penalty += 0.06 * math.Min(2, float64(extraModifiers))
	}
	extraGeneric := 0
	for token := range idx.labelTokens {
		if isGenericToken(token) && !topic[token] && !parent[token] {
			extraGeneric++
		}
	}
	if extraGeneric > 0 {
		penalty += 0.04 * math.Min(2, float64(extraGeneric))
	}
	extraSubject := 0
	for token := range idx.labelTokens {
		if isSubjectNoun(token) && !topic[token] && !parent[token] {
			extraSubject++
		}
	}
	if extraSubject > 0 {
		penalty += 0.08 * math.Min(2, float64(extraSubject))
	}
	base -= math.Min(0.20, penalty)
	if base < 0 {
		return 0
	}
	if base > 1 {
		return 1
	}
	return base
}

// structuralConflict reports a topic and a label that name different algebraic
// structures. "Ring homomorphisms" is not a group homomorphism, and a shared
// word such as "homomorphism" must not bridge the two.
var structureNouns = map[string]bool{"group": true, "ring": true, "field": true, "module": true, "ideal": true}

func structuralConflict(topic, label map[string]bool) bool {
	topicHit := false
	for token := range structureNouns {
		if topic[token] {
			topicHit = true
			break
		}
	}
	if !topicHit {
		return false
	}
	for token := range structureNouns {
		if topic[token] && label[token] {
			return false
		}
	}
	// A topic that names a structure must meet that structure in the label.
	// Otherwise a shared method word such as "homomorphism" carries it to a
	// concept from an unrelated structure.
	return true
}

// structureOnlyEvidence reports a topic whose only shared word with a label is
// a structural noun. "Ring homomorphisms" shares "ring" with a valuation
// concept, and that is not enough to call them the same idea.
func structureOnlyEvidence(topic, label map[string]bool) bool {
	specific := false
	for token := range topic {
		if !isGenericToken(token) && !structureNouns[token] {
			specific = true
			break
		}
	}
	if !specific {
		return false
	}
	for token := range topic {
		if label[token] && !structureNouns[token] && !isGenericToken(token) {
			return false
		}
	}
	return true
}

// weakModifierTokens are common adjectives or structural labels that appear in
// multi-word math concepts ("Open balls", "Unit vectors", "The unit circle",
// "Type I and II errors and power") as well as everyday prose ("National Open
// University", "UNIT 1"). Sharing only one of these words with a multi-word
// concept label is never enough to claim a match.
var weakModifierTokens = map[string]bool{
	"open": true, "clos": true, "closed": true, "unit": true, "type": true,
	"power": true, "real": true, "simpl": true, "simple": true, "gener": true,
	"general": true, "special": true, "direct": true, "total": true, "local": true,
	"global": true, "free": true, "first": true, "second": true, "third": true,
	"order": true, "form": true, "part": true, "base": true, "law": true,
	"rule": true, "basic": true, "standard": true, "common": true, "natur": true,
	"natural": true, "chang": true, "change": true, "rate": true, "valu": true,
	"value": true, "number": true, "system": true, "method": true, "test": true,
}

func weakSingleTokenOverlap(topic, label map[string]bool) bool {
	if len(label) < 2 {
		return false
	}
	shared := sharedTerms(topic, label)
	if len(shared) != 1 {
		return false
	}
	if weakModifierTokens[shared[0]] {
		return true
	}
	// A long non-title line (such as an author credit block or regulation
	// paragraph) that overlaps only one word of a multi-word concept label is
	// incidental prose, not a topic match.
	if len(topic) >= 6 {
		return true
	}
	return false
}

func bestKPCoverage(m *Mapper, needle map[string]bool, idx *conceptIndex) float64 {
	best := 0.0
	for _, kp := range idx.kp {
		if s := m.weightedCoverage(needle, kp.tokens); s > best {
			best = s
		}
	}
	return best
}

func (m *Mapper) rationale(phrase string, topic map[string]bool, c scoredCandidate, domain string) string {
	terms := sharedTerms(topic, c.idx.labelTokens)
	if len(terms) > 0 {
		msg := fmt.Sprintf("Matched %s in the concept %q.", strings.Join(terms, ", "), c.idx.concept.Label)
		if domain != "" {
			msg += " Subject family: " + humanDomain(domain) + "."
		}
		return msg
	}
	msg := fmt.Sprintf("Matched the knowledge points of %q with a score of %.2f.", c.idx.concept.Label, c.score)
	if domain != "" {
		msg += " Subject family: " + humanDomain(domain) + "."
	}
	return msg
}

func (m *Mapper) kpOrdinals(topic map[string]bool, idx *conceptIndex) []int {
	type scored struct {
		ordinal int
		score   float64
	}
	var out []scored
	for _, kp := range idx.kp {
		if s := m.weightedCoverage(topic, kp.tokens); s >= 0.42 {
			out = append(out, scored{ordinal: kp.ordinal, score: s})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].score > out[j].score })
	if len(out) > 2 {
		out = out[:2]
	}
	ids := make([]int, len(out))
	for i, s := range out {
		ids[i] = s.ordinal
	}
	sort.Ints(ids)
	return ids
}

func (m *Mapper) supporting(topic, parent map[string]bool, domain string, limit int, exclude ...string) []string {
	type candidate struct {
		id    string
		score float64
	}
	var out []candidate
	skip := map[string]bool{}
	for _, id := range exclude {
		skip[id] = true
	}
	for i := range m.indexes {
		idx := &m.indexes[i]
		if skip[idx.concept.ID] || !sharesCoreToken(topic, idx) {
			continue
		}
		score := m.scoreTopic("", topic, parent, nil, domain, 1, domain, idx)
		if score < 0.28 {
			continue
		}
		out = append(out, candidate{id: idx.concept.ID, score: score})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].score > out[j].score })
	ids := make([]string, 0, limit)
	for _, c := range out {
		ids = append(ids, c.id)
		if len(ids) == limit {
			break
		}
	}
	return ids
}

func (m *Mapper) weightedCoverage(needle, hay map[string]bool) float64 {
	if len(needle) == 0 || len(hay) == 0 {
		return 0
	}
	total, matched := 0.0, 0.0
	for t := range needle {
		w := m.weight(t)
		total += w
		if hay[t] {
			matched += w
		}
	}
	if total == 0 {
		return 0
	}
	return matched / total
}

func (m *Mapper) weightedJaccard(a, b map[string]bool) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	inter, union := 0.0, 0.0
	seen := map[string]bool{}
	for t := range a {
		seen[t] = true
		w := m.weight(t)
		union += w
		if b[t] {
			inter += w
		}
	}
	for t := range b {
		if seen[t] {
			continue
		}
		union += m.weight(t)
	}
	if union == 0 {
		return 0
	}
	return inter / union
}

func (m *Mapper) weight(token string) float64 {
	if isGenericToken(token) {
		return 0.25
	}
	w := m.idf[token]
	if w < 0.2 {
		w = 0.2
	}
	return w
}

func sharesCoreToken(topic map[string]bool, idx *conceptIndex) bool {
	for token := range topic {
		if isGenericToken(token) {
			continue
		}
		if idx.labelTokens[token] {
			return true
		}
		for _, kp := range idx.kp {
			if kp.tokens[token] && !isGenericToken(token) {
				return true
			}
		}
	}
	return false
}

func confidenceFor(score float64) Confidence {
	switch {
	case score >= HighThreshold:
		return ConfidenceHigh
	case score >= MediumThreshold:
		return ConfidenceMedium
	case score >= LowThreshold:
		return ConfidenceLow
	default:
		return ConfidenceUnmatched
	}
}

func directPrereqIDs(dag *concepts.DAG, conceptID string) []string {
	out := make([]string, 0)
	for _, p := range dag.PrereqsOf(conceptID) {
		out = append(out, p.ID)
	}
	sort.Strings(out)
	return out
}

func transitivePrereqIDs(dag *concepts.DAG, conceptID string) []string {
	seen := map[string]bool{}
	var visit func(string)
	visit = func(id string) {
		for _, p := range dag.PrereqsOf(id) {
			if seen[p.ID] {
				continue
			}
			seen[p.ID] = true
			visit(p.ID)
		}
	}
	visit(conceptID)
	out := make([]string, 0, len(seen))
	for _, c := range dag.Order() {
		if seen[c.ID] {
			out = append(out, c.ID)
		}
	}
	return out
}

func sharedTerms(a, b map[string]bool) []string {
	var out []string
	for k := range a {
		if b[k] && !isGenericToken(k) {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	if len(out) > 5 {
		out = out[:5]
	}
	return out
}

func containsPhrase(haystack, needle string) bool {
	if haystack == "" || needle == "" {
		return false
	}
	return strings.Contains(" "+haystack+" ", " "+needle+" ")
}

func normaliseTopicPhrase(s string) string {
	s = normaliseUnicode(strings.ToLower(s))
	s = strings.TrimSpace(s)
	// Regional and textbook wording that names the same standard concept.
	s = strings.NewReplacer(
		"leibnitz", "leibniz",
		"trapezium", "trapezoidal",
		"function of a function", "chain rule",
		"numerical integrations", "numerical integration",
		"mean-value", "mean value",
	).Replace(s)
	// A possessive names the same idea: "Leibnitz's Formula" and "Leibniz
	// formula" are one topic, so drop the possessive before the alias lookup.
	s = strings.ReplaceAll(s, "'s ", " ")
	s = strings.TrimSuffix(s, "'s")
	for _, prefix := range []string{"topics in ", "introduction to ", "intro to ", "survey of ", "selected topics in "} {
		s = strings.TrimPrefix(s, prefix)
	}
	return normalisePhrase(s)
}

// contentTokens keeps mathematical terms and removes syllabus glue.
func contentTokens(s string) map[string]bool {
	out := map[string]bool{}
	for _, raw := range strings.Fields(normaliseUnicode(strings.ToLower(s))) {
		token := strings.Trim(raw, `.,;:()[]{}<>/\\|!?*"'“”‘’`)
		if len(token) < 2 {
			continue
		}
		token = singular(token)
		if stopwords[token] || isGenericToken(token) {
			continue
		}
		out[mathStem(token)] = true
	}
	return out
}

func normalisePhrase(s string) string {
	tokens := make([]string, 0)
	for _, raw := range strings.Fields(normaliseUnicode(strings.ToLower(s))) {
		token := strings.Trim(raw, `.,;:()[]{}<>/\\|!?*"'“”‘’`)
		if len(token) < 2 || stopwords[token] {
			continue
		}
		tokens = append(tokens, singular(token))
	}
	sort.Strings(tokens)
	return strings.Join(tokens, " ")
}

// singularWords are words that end in s or es and are already singular, or
// whose plural form is not the one a suffix rule would produce. Stripping a
// letter from any of them turns a mathematical term into a different word:
// "series" must not become "serie" and "analysis" must not become "analysi".
var singularWords = map[string]bool{
	"series": true, "analysis": true, "calculus": true, "continuous": true,
	"discontinuous": true, "homogeneous": true, "basis": true, "radius": true,
	"locus": true, "focus": true, "modulus": true, "hypothesis": true,
	"thesis": true, "ellipsis": true, "mathematics": true, "statistics": true,
	"physics": true, "dynamics": true, "mechanics": true, "combinatorics": true,
	"asymptotics": true, "gauss": true, "stokes": true, "bayes": true,
	"leibniz": true, "laplace": true, "fourier": true, "riemann": true,
	"euler": true,
}

// singularPlurals are the irregular plurals a suffix rule cannot recover.
var singularPlurals = map[string]string{
	"matrices": "matrix", "indices": "index", "vertices": "vertex",
	"axes": "axis", "radii": "radius", "loci": "locus", "foci": "focus",
	"extrema": "extremum", "maxima": "maximum", "minima": "minimum",
	"formulae": "formula", "theses": "thesis", "hypotheses": "hypothesis",
	"bases": "basis",
}

func singular(s string) string {
	if singularWords[s] {
		return s
	}
	if plural, ok := singularPlurals[s]; ok {
		return plural
	}
	switch {
	case strings.HasSuffix(s, "ies") && len(s) > 4:
		return s[:len(s)-3] + "y"
	case strings.HasSuffix(s, "ses") || strings.HasSuffix(s, "xes") || strings.HasSuffix(s, "ches") || strings.HasSuffix(s, "shes"):
		return s[:len(s)-2]
	case strings.HasSuffix(s, "s") && !strings.HasSuffix(s, "ss") && !strings.HasSuffix(s, "us") && !strings.HasSuffix(s, "is") && len(s) > 3:
		return s[:len(s)-1]
	default:
		return s
	}
}

// mathStem folds the word forms that name one mathematical idea so a label
// written with a noun and a syllabus written with a verb still share a token.
var mathStems = map[string]string{
	"differentiation": "deriv", "differentiability": "deriv", "differentiable": "deriv",
	"differentiate": "deriv", "derivative": "deriv",
	"continuity": "continu", "continuous": "continu", "discontinuity": "continu", "discontinuous": "continu",
	"convergence": "converg", "convergent": "converg", "converge": "converg", "converging": "converg",
	"divergence": "diverg", "divergent": "diverg", "diverge": "diverg", "diverging": "diverg",
	"integration": "integr", "integrable": "integr", "integrability": "integr", "integrate": "integr", "integral": "integr",
	"expansion": "expan", "expand": "expan", "expanding": "expan",
	"orthogonal": "orthogon", "orthogonality": "orthogon", "orthonormal": "orthogon", "orthonormality": "orthogon",
	"diagonalize": "diagonal", "diagonalizable": "diagonal", "diagonalization": "diagonal",
	"invertible": "invert", "invertibility": "invert", "inverse": "invert",
	"homogeneous": "homogen", "homogeneity": "homogen",
	"implicit": "implicit", "implicitly": "implicit",
	"parametric": "parametr", "parametrization": "parametr", "parameterization": "parametr",
	"approximation": "approx", "approximate": "approx", "approximating": "approx",
	"maximum": "extrem", "minimum": "extrem", "extremum": "extrem",
	"partial": "partial", "partially": "partial",
	"multivariable": "multivar", "multivariate": "multivar",
}

func mathStem(s string) string {
	if stem, ok := mathStems[s]; ok {
		return stem
	}
	return s
}

var stopwords = map[string]bool{
	"a": true, "an": true, "the": true, "and": true, "or": true, "of": true,
	"to": true, "in": true, "on": true, "for": true, "with": true, "by": true,
	"from": true, "at": true, "as": true, "is": true, "are": true, "be": true,
	"this": true, "that": true, "these": true, "those": true, "it": true,
	"its": true, "into": true, "using": true, "use": true, "introduction": true,
	"course": true, "topic": true, "chapter": true, "section": true, "week": true,
	"part": true, "unit": true, "overview": true,
}

func isGenericToken(s string) bool {
	switch s {
	case "theory", "theories", "algebra", "analysis", "calculus", "topology", "mathematics", "math",
		"method", "methods", "technique", "techniques", "introduction", "intro", "advanced", "basic",
		"fundamental", "foundation", "foundations", "principle", "principles", "element", "elements",
		"application", "applications", "selected", "special", "survey", "problem", "problems",
		"study", "studies", "material", "content", "topic", "topics", "course", "general":
		return true
	}
	return false
}

func cloneTokens(in map[string]bool) map[string]bool {
	out := make(map[string]bool, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func subjectTokens(s string) map[string]bool {
	out := map[string]bool{}
	low := strings.ToLower(s)
	for _, token := range []string{"calculus", "algebra", "analysis", "topology", "probability", "statistics", "geometry", "trigonometry", "discrete", "differential", "complex", "numerical", "optimization", "machine", "learning", "graph", "number"} {
		if strings.Contains(low, token) {
			out[token] = true
		}
	}
	return out
}

func isSubjectNoun(s string) bool {
	switch s {
	case "group", "ring", "field", "module", "ideal", "galois", "graph", "matrix", "vector", "distribution", "neural", "network", "convolutional", "recurrent", "partial", "ordinary":
		return true
	}
	switch mathStem(singular(s)) {
	case "partial", "invert", "continu", "parametr", "multivar", "extrem", "homogen":
		return true
	}
	return false
}

func isModifier(s string) bool {
	switch s {
	case "hyperbolic", "inverse", "partial", "directional", "implicit", "higher", "numerical",
		"complex", "stochastic", "generalized", "multivariable", "parametric", "polar", "spherical",
		"nonparametric", "bayesian", "robust", "adversarial", "hierarchical", "mixed", "bounded",
		"unbounded", "uniform", "absolute", "conditional", "joint", "marginal", "discrete",
		"continuous", "maximum", "minimum", "local", "global", "nonlinear", "ordinary", "exact",
		"singular", "spectral", "random", "stationary", "recurrent", "cauchy", "riemann", "lebesgue",
		"fourier", "laplace", "linear", "quadratic", "cubic", "trigonometric", "exponential",
		"logarithmic", "rational", "irrational", "algebraic", "analytic", "smooth", "weak":
		return true
	}
	switch mathStem(singular(s)) {
	case "continu", "invert", "partial", "extrem", "homogen", "multivar", "parametr":
		return true
	}
	return false
}

var broadTopics = map[string]bool{
	"topology": true, "algebraic topology": true, "calculus": true, "calculus i": true,
	"calculus ii": true, "calculus iii": true, "linear algebra": true, "abstract algebra": true,
	"real analysis": true, "complex analysis": true, "functional analysis": true,
	"number theory": true, "group theory": true, "ring theory": true, "field theory": true,
	"galois theory": true, "discrete mathematics": true, "probability": true, "statistics": true,
	"probability and statistics": true, "probability distributions": true,
	"differential equations": true, "ordinary differential equations": true,
	"partial differential equations": true, "numerical analysis": true, "optimization": true,
	"convex optimization": true, "machine learning": true, "graph theory": true,
	"graph algorithms": true, "geometry": true, "trigonometry": true, "precalculus": true,
	"algebra": true, "analysis": true, "mathematics": true, "mathematical methods": true,
	"topics in algebraic topology": true, "neural networks": true,
	"sequences and series": true, "loci": true,
}

func isBroadTopic(phrase string) bool {
	if broadTopics[phrase] {
		return true
	}
	for key := range broadTopics {
		if normalisePhrase(key) == phrase {
			return true
		}
	}
	return false
}

func canonicalAlias(phrase string) string {
	if id := aliases[phrase]; id != "" {
		return id
	}
	for key, id := range aliases {
		if normalisePhrase(key) == phrase {
			return id
		}
	}
	return ""
}

// domainAliases hold the phrases that name a different concept inside another
// subject. "Chain rule" is a calculus I derivative and a multivariable rule in
// a calculus III unit; the unit decides which one the syllabus means.
var domainAliases = map[string]string{
	"chain rule|calc3":                    "calc.deriv.chain_multi",
	"implicit differentiation|calc3":      "calc.multi.implicit_function",
	"trapezoidal rule|numerical_analysis": "numa.integration.trapezoid",
	"trapezoid rule|numerical_analysis":   "numa.integration.trapezoid",
	"simpson rule|numerical_analysis":     "numa.integration.simpson",
	"continuity|calc3":                    "calc.multi.continuity",
	// The unit title is a stronger cue than the domain scorer when the
	// section name is itself a one-variable phrase.
	"chain rule|partial_context":               "calc.deriv.chain_multi",
	"implicit differentiation|partial_context": "calc.multi.implicit_function",
}

func domainAlias(phrase, domain string) string {
	return domainAliases[phrase+"|"+domain]
}

// exactAliases are checked before the token-normalised alias table. They keep
// phrases that differ only by a stopword apart: "vector spaces" is the abstract
// linear-algebra structure, while "vectors in space" is three-dimensional
// geometry.
var exactAliases = map[string]string{
	"vector space":     "linalg.space.axioms",
	"vector spaces":    "linalg.space.axioms",
	"vectors in space": "precalc.vector.three_d",
	"gradient gradient angle of slope and equation of a straight line": "geo.coord.lines",
	"gradient angle of slope and equation of a straight line":          "geo.coord.lines",
}

func exactAlias(name string) string {
	key := strings.ToLower(normaliseUnicode(strings.TrimSpace(name)))
	key = strings.NewReplacer("(", " ", ")", " ", ",", " ", ":", " ").Replace(key)
	return exactAliases[strings.Join(strings.Fields(key), " ")]
}

var aliases = map[string]string{
	"derivative":                             "calc.deriv.concept",
	"chain rule":                             "calc.deriv.chain_rule",
	"fundamental theorem of calculus":        "calc.integral.ftc",
	"trapezoidal rule":                       "calc.integral.trapezoid",
	"trapezoid rule":                         "calc.integral.trapezoid",
	"leibniz formula":                        "calc.deriv.leibniz_rule",
	"leibniz theorem":                        "calc.deriv.leibniz_rule",
	"higher derivatives and leibniz formula": "calc.deriv.leibniz_rule",
	"maclaurin series":                       "calc.series.maclaurin",
	"taylor and maclaurin series":            "calc.series.taylor",
	"mean value theorem":                     "calc.deriv.mvt",
	"numerical integration":                  "calc.integral.numerical",
	"simpson rule":                           "calc.integral.simpson",
	"absolute convergence":                   "calc.series.absolute",
	"power series":                           "calc.series.power",
	"absolute convergence and conditional convergence": "calc.series.absolute",
	"error estimates":                           "numa.integration.error",
	"error estimate":                            "numa.integration.error",
	"error bounds for quadrature":               "numa.integration.error",
	"higher order partial derivatives":          "calc.deriv.partial_higher",
	"rates of change":                           "calc.deriv.rate",
	"average and instantaneous rates of change": "calc.deriv.rate",
	"partial differentiation":                   "calc.deriv.partial",
	"partial derivative":                        "calc.deriv.partial",
	"limit":                                     "calc.limit.concept",
	"continuity":                                "calc.limit.continuity",
	"integration":                               "calc.integral.definite",
	"vector space":                              "linalg.space.axioms",
	"vector spaces":                             "linalg.space.axioms",
	"eigenvalue":                                "linalg.eigen.concept",
	"eigenvector":                               "linalg.eigen.concept",
	"determinant":                               "linalg.det.properties",
	"linear transformation":                     "linalg.lintrans.concept",
	"orthogonality":                             "linalg.inner_product",
	"metric space":                              "ra.metric.spaces",
	"compactness":                               "ra.limit.compact",
	"brouwer fixed point theorem":               "topo.brouwer",
	"dynamic programming":                       "discrete.algorithms.dynamic_programming",
	"bayes theorem":                             "stat.prob.bayes",
	"markov chain":                              "prob.process.markov_chain",
	"fourier series":                            "calc.series.fourier",
	"modular arithmetic":                        "nt.basics.modular",
	"linear programming":                        "optim.lp_standard_form",
	"hypothesis testing":                        "stat.infer.hypothesis",
	"limits and continuity":                     "calc.limit.concept",
	"applications of differentiation":           "calc.deriv.applications",
	"applications of derivatives":               "calc.deriv.applications",
	"least-squares regression line":             "stat.reg.least_squares",
	"least squares regression line":             "stat.reg.least_squares",
	"vectors":                                   "precalc.vector.basics",
	"geometrical representation of vectors":     "precalc.vector.basics",
	"geometrical representation of vectors in 1-3 dimensions": "precalc.vector.basics",
	"types of vectors":                                  "precalc.vector.basics",
	"two equal vectors":                                 "precalc.vector.basics",
	"equal vectors":                                     "precalc.vector.basics",
	"addition of vectors":                               "precalc.vector.ops",
	"sum of a number of vectors":                        "precalc.vector.ops",
	"vector addition":                                   "precalc.vector.ops",
	"components of a given vector":                      "precalc.vector.orthogonal_decomposition",
	"component of a given vector":                       "precalc.vector.orthogonal_decomposition",
	"components of a vector":                            "precalc.vector.orthogonal_decomposition",
	"components of a vector in terms of unit vectors":   "precalc.vector.three_d",
	"component of an given vector":                      "precalc.vector.orthogonal_decomposition",
	"vectors in space":                                  "precalc.vector.three_d",
	"scalar product":                                    "precalc.vector.dot",
	"scalar product of two vectors":                     "precalc.vector.dot",
	"vector product":                                    "linalg.vector.cross",
	"vector product of two vectors":                     "linalg.vector.cross",
	"cross product":                                     "linalg.vector.cross",
	"straight line":                                     "geo.coord.lines",
	"cartesian coordinates":                             "geo.coord.plot",
	"angle between two lines":                           "geo.coord.lines",
	"coordinate geometry (circle)":                      "geo.coord.equation_circle",
	"equation of a circle":                              "geo.coord.equation_circle",
	"parametric equation of a circle":                   "alg.conic.circle",
	"points outside and inside a circle":                "geo.circle.power_point",
	"touching circles":                                  "geo.circle.common_tangents",
	"tangents to a circle":                              "geo.circle.tangent_length",
	"parabola":                                          "alg.conic.parabola",
	"definition of parabola":                            "alg.conic.parabola",
	"the formula for a parabola vertical axis":          "alg.conic.parabola",
	"parabola with horizontal axis":                     "alg.conic.parabola",
	"shifting the vertex of a parabola from the origin": "alg.conic.translation",
	"limit continuity and differentiability":            "calc.limit.continuity",
	"convergence of infinite series":                    "calc.series.concept",
	"continuous and discontinuous functions":            "calc.limit.continuity",
	"functions of several independent variables":        "calc.multi.functions_several",
	"first partial derivatives":                         "calc.deriv.partial",
	"higher partial derivatives":                        "calc.deriv.partial_higher",
	"higher total derivatives":                          "calc.deriv.partial_higher",
	"total derivatives":                                 "calc.deriv.total_diff",
	"commutative property of partial differentiation":   "calc.deriv.partial",
	"euler theorem":                                     "calc.multi.euler_homogeneous",
	"change of variables":                               "calc.multi.transform_jacobian",
	"taylor theorem for function of two independent":    "calc.multi.taylor2",
	"maxima and minima of function of two variables":    "calc.multi.saddle_test",
	"alternating series":                                "calc.series.alternating",
	"absolute convergence test":                         "calc.series.absolute",
	"product of two series":                             "calc.series.cauchy_product",
	"taylor theorem":                                    "calc.series.taylor",
	"standard expansions":                               "calc.series.maclaurin",
	"series expansion method":                           "calc.series.taylor",
	"theorem on series":                                 "calc.series.concept",
}

func (m *Mapper) classifyDomain(topic map[string]bool) (string, float64) {
	if len(topic) == 0 {
		return "", 0
	}
	best, bestScore := "", 0.0
	domains := make([]string, 0, len(domainKeywords))
	for domain := range domainKeywords {
		domains = append(domains, domain)
	}
	sort.Strings(domains)
	for _, domain := range domains {
		keywords := domainKeywordSets[domain]
		score := 0.0
		for token := range topic {
			if keywords[token] {
				score += 1.0 + 0.12*float64(len(token))
			}
		}
		if score > bestScore || (score == bestScore && score > 0 && domainPriority[domain] > domainPriority[best]) {
			best, bestScore = domain, score
		}
	}
	norm := math.Sqrt(float64(len(topic)))
	if norm == 0 {
		return "", 0
	}
	return best, math.Min(1, bestScore/(norm*1.6))
}

var domainKeywords = map[string]map[string]bool{
	"calc1":                  setOf("derivative", "differentiation", "limit", "continuity", "tangent", "slope", "optimization", "integral", "antiderivative", "function", "graph", "asymptote", "rate", "change"),
	"calc2":                  setOf("sequence", "series", "convergence", "divergence", "taylor", "maclaurin", "improper", "integration", "part", "substitution", "polar", "parametric", "arc", "length", "volume"),
	"calc3":                  setOf("multivariable", "partial", "derivative", "differentiation", "chain", "gradient", "directional", "jacobian", "double", "triple", "surface", "line", "flux", "divergence", "curl", "stokes", "green", "vector", "field", "lagrange", "maximum", "minimum"),
	"linear_algebra":         setOf("vector", "matrix", "matrices", "eigenvalue", "eigenvector", "determinant", "span", "basis", "linear", "transformation", "orthogonal", "orthogonality", "inner", "product", "rank", "null", "subspace", "diagonal", "svd", "singular", "value", "decomposition"),
	"real_analysis":          setOf("sequence", "limit", "continuity", "uniform", "compactness", "metric", "series", "convergence", "cauchy", "supremum", "infimum", "riemann", "lebesgue", "measure", "integral", "differentiable", "bounded", "variation", "banach", "hilbert", "operator"),
	"abstract_algebra":       setOf("group", "ring", "field", "homomorphism", "ideal", "galois", "module", "symmetric", "permutation", "coset", "quotient", "extension", "polynomial", "algebraic", "closure", "kummer", "hilbert"),
	"topology":               setOf("topology", "topological", "open", "closed", "compact", "connected", "hausdorff", "homotopy", "fundamental", "group", "manifold", "covering", "knot", "homology", "cohomology", "brouwer", "retract", "surface", "genus", "bundle", "fibration"),
	"discrete_math":          setOf("graph", "algorithm", "recurrence", "combinatorics", "logic", "proof", "set", "tree", "sorting", "dynamic", "programming", "induction", "invariant", "complexity", "asymptotic", "greedy", "search"),
	"probability_theory":     setOf("probability", "random", "distribution", "expectation", "variance", "markov", "martingale", "bayes", "conditional", "independence", "convergence", "limit", "poisson", "brownian", "stochastic", "likelihood"),
	"statistics":             setOf("statistics", "hypothesis", "confidence", "p", "value", "regression", "anova", "sampling", "test", "estimator", "bias", "power", "correlation", "data", "mean", "median", "variance"),
	"differential_equations": setOf("differential", "equation", "equation", "ode", "pde", "laplace", "boundary", "initial", "stability", "phase", "system", "linear", "nonlinear", "solution", "transform", "fourier", "eigenfunction"),
	"complex_numbers":        setOf("complex", "analytic", "residue", "contour", "holomorphic", "cauchy", "riemann", "laurent", "singularity", "argument", "modulus"),
	"numerical_analysis":     setOf("numerical", "interpolation", "quadrature", "floating", "error", "iterative", "newton", "euler", "runge", "kutta", "stability", "convergence", "approximation", "finite", "difference"),
	"optimization":           setOf("optimization", "convex", "linear", "programming", "gradient", "kkt", "simplex", "duality", "constraint", "lagrange", "descent", "newton", "barrier", "penalty", "minimum", "maximum"),
	"machine_learning":       setOf("machine", "learning", "neural", "network", "regression", "classification", "clustering", "backpropagation", "training", "model", "feature", "supervised", "unsupervised"),
	"graph_theory":           setOf("graph", "vertex", "edge", "tree", "planar", "coloring", "matching", "path", "cycle", "connectivity", "network", "flow"),
}

// domainKeywordSets is domainKeywords with the stemmed form of every word
// added. contentTokens returns stems, so "convergence" arrives as "converg"
// and a raw keyword lookup would silently stop classifying the subject.
var domainKeywordSets = func() map[string]map[string]bool {
	out := make(map[string]map[string]bool, len(domainKeywords))
	for domain, keywords := range domainKeywords {
		set := map[string]bool{}
		for word := range keywords {
			set[word] = true
			set[mathStem(singular(word))] = true
		}
		out[domain] = set
	}
	return out
}()

// domainPriority breaks ties deterministically. "regression" alone, for
// example, is a statistics term before it is a machine-learning term.
var domainPriority = map[string]int{
	"calc1": 30, "calc2": 30, "calc3": 30,
	"linear_algebra": 40, "real_analysis": 40, "abstract_algebra": 40, "topology": 40,
	"discrete_math": 35, "probability_theory": 50, "statistics": 55,
	"differential_equations": 40, "complex_numbers": 40, "numerical_analysis": 45,
	"optimization": 35, "machine_learning": 30, "graph_theory": 35,
}

func setOf(values ...string) map[string]bool {
	out := make(map[string]bool, len(values))
	for _, v := range values {
		out[v] = true
	}
	return out
}

func humanDomain(domain string) string {
	return strings.ReplaceAll(domain, "_", " ")
}
