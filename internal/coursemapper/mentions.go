package coursemapper

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/chuma-beep/mathua/internal/concepts"
)

// Stage 4: Direction B (Mentions Scan) and Stage 5.2 (Rescue).
//
// When a document discusses mathematics without naming an outline or schedule,
// mentions scanning finds canonical corpus concepts directly in prose using a
// linear whole-token walk with longest-match masking and evidence gating.

type mentionPhrase struct {
	tokens    []string
	conceptID string
	label     string
	domain    string
	weight    float64
	depth     int
	generic   bool
	fromKP    bool
}

type mentionIndex struct {
	buckets map[string][]mentionPhrase
}

var genericSingleWordConcepts = map[string]bool{
	"function": true, "limit": true, "series": true, "matrix": true,
	"vector": true, "integral": true, "integr": true, "derivative": true,
	"deriv": true, "sequence": true, "graph": true,
}

var (
	definitionCueRE = regexp.MustCompile(`(?i)(?:\bis defined as\b|\bwe define\b|\bdefine\b|\bdefinition\b|\blet\b[^.]{1,40}\bbe\b|\bis called\b|\bdenoted\b)`)
	exampleCueRE    = regexp.MustCompile(`(?i)(?:\bexample\b|\be\.g\.|\bfor instance\b|\bsolution\b|\bworked\b)`)
)

// buildMentionIndex constructs the firstToken -> []mentionPhrase index from
// canonical labels, aliases and knowledge-point titles (R4.1 to R4.4).
func buildMentionIndex(dag *concepts.DAG, byID map[string]*conceptIndex) *mentionIndex {
	idx := &mentionIndex{buckets: map[string][]mentionPhrase{}}
	if dag == nil {
		return idx
	}
	depthOf := func(id string) int {
		if ci := byID[id]; ci != nil {
			return ci.depth
		}
		return 0
	}
	seenPhrase := map[string]map[string]bool{} // joined tokens -> conceptIDs already indexed
	// A knowledge point occasionally carries a generic study heading as its
	// title ("Worked example", "Definition"). Indexed as a phrase, one of
	// those matches every exercise in every document and attaches an unrelated
	// concept to it, so they never enter the index.
	genericKPPhrase := map[string]bool{
		"worked example": true, "worked examples": true, "example": true,
		"examples": true, "definition": true, "definitions": true,
		"theorem": true, "theorems": true, "proof": true, "proofs": true,
		"introduction": true, "overview": true, "summary": true,
		"exercise": true, "exercises": true, "solution": true, "solutions": true,
		"applications": true, "notation": true, "remarks": true, "key idea": true,
	}
	addPhrase := func(raw, conceptID, label, domain string, weight float64, fromKP bool) {
		tokens := mentionFoldTokens(raw)
		if len(tokens) == 0 || len(tokens) > 6 {
			return
		}
		joined := strings.Join(tokens, " ")
		if len(joined) < 3 {
			return
		}
		if fromKP && genericKPPhrase[joined] {
			return
		}
		if allStopOrGeneric(tokens) {
			return
		}
		if seenPhrase[joined] == nil {
			seenPhrase[joined] = map[string]bool{}
		}
		if seenPhrase[joined][conceptID] {
			return
		}
		seenPhrase[joined][conceptID] = true

		generic := len(tokens) == 1 && genericSingleWordConcepts[tokens[0]]
		p := mentionPhrase{
			tokens:    tokens,
			conceptID: conceptID,
			label:     label,
			domain:    domain,
			weight:    weight,
			depth:     depthOf(conceptID),
			generic:   generic,
			fromKP:    fromKP,
		}
		idx.buckets[tokens[0]] = append(idx.buckets[tokens[0]], p)
	}

	for _, c := range dag.Order() {
		addPhrase(c.Label, c.ID, c.Label, c.Domain, 1.0, false)
		for _, kp := range c.KnowledgePoints {
			if strings.TrimSpace(kp.Title) != "" {
				// Knowledge points enter at lower weight (R4.1) and require at
				// least two tokens so vague single-word KP headings ("Statement",
				// "Definition", "Examples") never pollute prose scanning.
				if len(mentionFoldTokens(kp.Title)) >= 2 {
					addPhrase(kp.Title, c.ID, c.Label, c.Domain, 0.65, true)
				}
			}
		}
	}
	for phrase, id := range exactAliases {
		if c := dag.Concept(id); c != nil {
			addPhrase(phrase, c.ID, c.Label, c.Domain, 1.05, false)
		}
	}
	for phrase, id := range aliases {
		if c := dag.Concept(id); c != nil {
			addPhrase(phrase, c.ID, c.Label, c.Domain, 1.02, false)
		}
	}

	// Sort each bucket longest-first, then highest weight, then shallower DAG
	// depth, then concept id (R4.4).
	for key := range idx.buckets {
		list := idx.buckets[key]
		sort.SliceStable(list, func(i, j int) bool {
			if len(list[i].tokens) != len(list[j].tokens) {
				return len(list[i].tokens) > len(list[j].tokens)
			}
			if list[i].weight != list[j].weight {
				return list[i].weight > list[j].weight
			}
			if list[i].depth != list[j].depth {
				return list[i].depth < list[j].depth
			}
			return list[i].conceptID < list[j].conceptID
		})
		idx.buckets[key] = list
	}
	return idx
}

func mentionFoldTokens(raw string) []string {
	norm := normaliseUnicode(strings.ToLower(raw))
	norm = strings.NewReplacer(
		"leibnitz", "leibniz",
		"trapezium", "trapezoidal",
		"function of a function", "chain rule",
		"mean-value", "mean value",
	).Replace(norm)
	norm = strings.ReplaceAll(norm, "'s ", " ")
	norm = strings.TrimSuffix(norm, "'s")
	var out []string
	for _, field := range strings.Fields(norm) {
		tok := strings.Trim(field, `.,;:()[]{}<>/\|!?*"'“”‘’-`)
		if tok == "" {
			continue
		}
		if tok == "the" || tok == "a" || tok == "an" {
			continue
		}
		tok = mathStem(singular(tok))
		if tok == "" {
			continue
		}
		out = append(out, tok)
	}
	return out
}

func allStopOrGeneric(tokens []string) bool {
	for _, tok := range tokens {
		if !stopwords[tok] && !genericTopicWords[tok] && !isGenericToken(tok) {
			return false
		}
	}
	return true
}

type mentionEvidenceClass int

const (
	evidenceWeak mentionEvidenceClass = iota
	evidenceExample
	evidenceDefinition
	evidenceHeading
)

type scannedToken struct {
	folded   string
	lineIdx  int
	charOff  int
	page     int
	heading  bool
	lineText string
}

// MentionMatch is one concept discovered in prose by Direction B scanning.
type MentionMatch struct {
	ConceptID      string
	ConceptLabel   string
	Domain         string
	Mentions       int
	StrongCount    int
	StrongHeadings int
	WeakCount      int
	Generic        bool
	FirstOrder     int
	FirstPage      int
	BestEvidence   string
	BestClass      mentionEvidenceClass
	Accepted       bool
}

// MentionScanResult captures both accepted concepts and diagnostic counts (R11.1).
type MentionScanResult struct {
	Accepted      []MentionMatch
	TotalMentions int
	AcceptedCount int
	RejectedCount int
}

// ScanMentions scans segments linearly for canonical corpus mentions and
// applies the R4.9 to R4.14 evidence and acceptance rules.
func (m *Mapper) ScanMentions(segments []Segment) MentionScanResult {
	res := MentionScanResult{}
	if m == nil || m.mentions == nil || len(segments) == 0 {
		return res
	}

	hits := map[string]*MentionMatch{}
	globalOrder := 0

	scanLine := func(line string, page int, isSegmentHeading bool) {
		trimmed := strings.Join(strings.Fields(line), " ")
		if trimmed == "" {
			return
		}
		toks := tokeniseLineForMentions(trimmed, page, isSegmentHeading)
		if len(toks) == 0 {
			return
		}
		lineClass := classifyLineEvidence(trimmed, isSegmentHeading)

		for i := 0; i < len(toks); {
			bucket := m.mentions.buckets[toks[i].folded]
			var matched *mentionPhrase
			for j := range bucket {
				cand := &bucket[j]
				n := len(cand.tokens)
				if i+n > len(toks) {
					continue
				}
				ok := true
				for k := 1; k < n; k++ {
					if toks[i+k].folded != cand.tokens[k] {
						ok = false
						break
					}
				}
				if ok {
					matched = cand
					break
				}
			}
			if matched == nil {
				i++
				continue
			}
			globalOrder++
			res.TotalMentions++

			// Mask consumed tokens so "uniform convergence" does not also emit
			// "convergence" and "chain rule" does not also emit "rule" (R4.6).
			i += len(matched.tokens)

			rec := hits[matched.conceptID]
			if rec == nil {
				rec = &MentionMatch{
					ConceptID:    matched.conceptID,
					ConceptLabel: matched.label,
					Domain:       matched.domain,
					Generic:      matched.generic,
					FirstOrder:   globalOrder,
					FirstPage:    maxInt(1, page),
					BestEvidence: clipEvidenceLine(trimmed),
					BestClass:    lineClass,
				}
				hits[matched.conceptID] = rec
			}
			rec.Mentions++
			if lineClass == evidenceWeak {
				rec.WeakCount++
			} else {
				rec.StrongCount++
				if lineClass == evidenceHeading {
					rec.StrongHeadings++
				}
			}
			if lineClass > rec.BestClass {
				rec.BestClass = lineClass
				rec.BestEvidence = clipEvidenceLine(trimmed)
			}
		}
	}

	for _, seg := range segments {
		if isNonMathSectionHeading(seg.Heading) {
			continue
		}
		page := maxInt(1, seg.Page)
		if strings.TrimSpace(seg.Heading) != "" {
			scanLine(seg.Heading, page, true)
		}
		inNonMath := false
		for _, line := range strings.Split(seg.Text, "\n") {
			trimmed := strings.Join(strings.Fields(line), " ")
			if trimmed == "" {
				continue
			}
			if isStandaloneNonMathHeading(trimmed) {
				inNonMath = true
				continue
			}
			if inNonMath {
				if isMathSectionResetHeading(trimmed) {
					inNonMath = false
				} else {
					continue
				}
			}
			if isNonMathMentionLine(trimmed) {
				continue
			}
			scanLine(trimmed, page, false)
		}
	}

	accepted := make([]MentionMatch, 0, len(hits))
	for _, rec := range hits {
		if acceptMention(rec) {
			rec.Accepted = true
			accepted = append(accepted, *rec)
			res.AcceptedCount++
		} else {
			res.RejectedCount++
		}
	}

	// R4.13: order strictly by first appearance in the document.
	sort.SliceStable(accepted, func(i, j int) bool {
		if accepted[i].FirstOrder != accepted[j].FirstOrder {
			return accepted[i].FirstOrder < accepted[j].FirstOrder
		}
		return accepted[i].ConceptID < accepted[j].ConceptID
	})
	res.Accepted = accepted
	return res
}

// acceptMention applies Section 9.4 acceptance rules:
// - Generic single-word concepts require mentions >= 3 OR a strong heading mention.
// - Non-generic concepts require strong >= 1 OR weak >= 2.
func acceptMention(rec *MentionMatch) bool {
	if rec == nil || rec.Mentions == 0 {
		return false
	}
	if rec.Generic {
		return rec.Mentions >= 3 || rec.StrongHeadings >= 1
	}
	return rec.StrongCount >= 1 || rec.WeakCount >= 2
}

var (
	nonMathHeadingRE = regexp.MustCompile(`(?i)^(?:\d+(?:\.\d+)*\s+)?(?:references?|bibliography|reading\s+lists?|further\s+reading|recommended\s+reading|suggested\s+reading|books?|textbooks?|examination\s+regulations?|exam\s+regulations?|assessment(?:\s+(?:and\s+)?(?:marking|grading|regulations?|criteria|weighting))?|marking(?:\s+(?:scheme|scale|criteria))?|grading(?:\s+(?:scale|policy|criteria))?|degree\s+classification|honours\s+classification|plagiarism|academic\s+integrity|late\s+submission|penalties|mitigating\s+circumstances|administrative\s+information)\s*:?$`)
	authorYearCiteRE = regexp.MustCompile(`^[A-Z][a-z]+,\s+[A-Z]\.(?:\s*[A-Z]\.)*\s*\(?(?:19|20)\d{2}\)?\b`)
	editionCiteRE    = regexp.MustCompile(`\b\d+(?:st|nd|rd|th)\s+ed(?:ition)?\b`)
	mathResetHeadRE  = regexp.MustCompile(`(?i)^(?:#{1,3}\s+\S|(?:paper|unit|module|chapter|section|part|lecture|week)\s+[A-Z0-9]+\b|\d+\.\d+\s+[A-Z])`)
)

var examRegSubstrings = []string{
	"weighted average of",
	"weighted mean of",
	"achieve a weighted",
	"overall mark",
	"pass mark",
	"final mark",
	"degree classification",
	"honours classification",
	"upper second",
	"lower second",
	"first class honours",
	"grade point average",
	"credit weighting",
	"examination regulation",
	"marks will be",
	"mark of ",
	"weighting of ",
}

var citationSubstrings = []string{
	"isbn",
	"university press",
	"springer",
	"wiley",
	"elsevier",
	"addison-wesley",
	"addison wesley",
	"prentice hall",
	"mcgraw-hill",
	"mcgraw hill",
	"chapman & hall",
	"dover publications",
	", pp. ",
}

func isNonMathSectionHeading(heading string) bool {
	h := strings.TrimSpace(heading)
	if h == "" || len(h) > 64 {
		return false
	}
	return nonMathHeadingRE.MatchString(h)
}

func isStandaloneNonMathHeading(line string) bool {
	if len(line) > 55 || strings.HasSuffix(line, ".") {
		return false
	}
	return nonMathHeadingRE.MatchString(strings.TrimLeft(line, "# "))
}

func isMathSectionResetHeading(line string) bool {
	if len(line) > 90 || isNonMathSectionHeading(strings.TrimLeft(line, "# ")) {
		return false
	}
	return mathResetHeadRE.MatchString(line)
}

func isNonMathMentionLine(line string) bool {
	low := strings.ToLower(line)
	for _, sub := range examRegSubstrings {
		if strings.Contains(low, sub) {
			return true
		}
	}
	for _, sub := range citationSubstrings {
		if strings.Contains(low, sub) {
			return true
		}
	}
	if strings.Contains(low, " ed") && editionCiteRE.MatchString(low) {
		return true
	}
	if strings.Contains(line, ",") && strings.Contains(line, ".") && authorYearCiteRE.MatchString(line) {
		return true
	}
	return false
}

func tokeniseLineForMentions(line string, page int, heading bool) []scannedToken {
	norm := normaliseUnicode(strings.ToLower(line))
	norm = strings.NewReplacer(
		"leibnitz", "leibniz",
		"trapezium", "trapezoidal",
		"function of a function", "chain rule",
		"mean-value", "mean value",
	).Replace(norm)
	norm = strings.ReplaceAll(norm, "'s ", " ")
	norm = strings.TrimSuffix(norm, "'s")

	fields := strings.Fields(norm)
	out := make([]scannedToken, 0, len(fields))
	offset := 0
	for _, field := range fields {
		tok := strings.Trim(field, `.,;:()[]{}<>/\|!?*"'“”‘’-`)
		if tok != "" && tok != "the" && tok != "a" && tok != "an" {
			folded := mathStem(singular(tok))
			if folded != "" {
				out = append(out, scannedToken{
					folded:   folded,
					charOff:  offset,
					page:     page,
					heading:  heading,
					lineText: line,
				})
			}
		}
		offset += len(field) + 1
	}
	return out
}

func classifyLineEvidence(line string, isSegmentHeading bool) mentionEvidenceClass {
	if isSegmentHeading {
		return evidenceHeading
	}
	words := strings.Fields(line)
	if len(words) <= 8 && looksLikeTitle(line) && !strings.HasSuffix(line, ".") {
		return evidenceHeading
	}
	if definitionCueRE.MatchString(line) {
		return evidenceDefinition
	}
	if exampleCueRE.MatchString(line) {
		return evidenceExample
	}
	return evidenceWeak
}

func clipEvidenceLine(line string) string {
	line = strings.Join(strings.Fields(line), " ")
	r := []rune(line)
	if len(r) <= 120 {
		return line
	}
	cut := 117
	for cut > 80 && r[cut] != ' ' {
		cut--
	}
	return strings.TrimSpace(string(r[:cut])) + "..."
}

// Rescue scans an unplaced topic's own segment text (or snippet) for corpus
// concepts, returning at most three Candidates ranked by evidence then mention
// count, excluding sibling concepts already placed in the same segment (R5.2-R5.4).
func (m *Mapper) Rescue(text string, page int, exclude map[string]bool) []Candidate {
	if m == nil || m.mentions == nil || strings.TrimSpace(text) == "" {
		return nil
	}
	scan := m.ScanMentions([]Segment{{Page: maxInt(1, page), EndPage: maxInt(1, page), Text: text}})
	if len(scan.Accepted) == 0 {
		return nil
	}
	ranked := make([]MentionMatch, 0, len(scan.Accepted))
	for _, match := range scan.Accepted {
		if exclude[match.ConceptID] {
			continue
		}
		ranked = append(ranked, match)
	}
	if len(ranked) == 0 {
		return nil
	}
	sort.SliceStable(ranked, func(i, j int) bool {
		if ranked[i].BestClass != ranked[j].BestClass {
			return ranked[i].BestClass > ranked[j].BestClass
		}
		if ranked[i].StrongCount != ranked[j].StrongCount {
			return ranked[i].StrongCount > ranked[j].StrongCount
		}
		if ranked[i].Mentions != ranked[j].Mentions {
			return ranked[i].Mentions > ranked[j].Mentions
		}
		return ranked[i].FirstOrder < ranked[j].FirstOrder
	})
	limit := 3
	if len(ranked) < limit {
		limit = len(ranked)
	}
	out := make([]Candidate, 0, limit)
	for _, r := range ranked[:limit] {
		out = append(out, Candidate{
			ConceptID:    r.ConceptID,
			ConceptLabel: r.ConceptLabel,
			Domain:       r.Domain,
			Mentions:     r.Mentions,
			Evidence:     r.BestEvidence,
		})
	}
	return out
}

// mentionTopic converts one accepted MentionMatch into a pre-bound Topic row
// (R4.12, I1, I2, I3, I6).
func (m *Mapper) mentionTopic(index int, match MentionMatch) Topic {
	conf := ConfidenceMedium
	if match.StrongHeadings >= 1 || (match.StrongCount >= 1 && match.Mentions >= 2) || match.Mentions >= 4 {
		conf = ConfidenceHigh
	}
	source := fmt.Sprintf("p.%d · found in text", maxInt(1, match.FirstPage))
	rationale := fmt.Sprintf("Found in text (%d mentions) matching canonical concept %q.", match.Mentions, match.ConceptLabel)
	if match.Mentions == 1 {
		rationale = fmt.Sprintf("Found in text with strong evidence matching canonical concept %q.", match.ConceptLabel)
	}
	return Topic{
		ID:                      fmt.Sprintf("t%d", index+1),
		OriginalName:            match.ConceptLabel,
		Name:                    match.ConceptLabel,
		SourceLocation:          source,
		ConceptID:               match.ConceptID,
		ConceptLabel:            match.ConceptLabel,
		Confidence:              conf,
		Rationale:               rationale,
		Status:                  TopicSuggested,
		StudentConfirmed:        false,
		DirectPrerequisites:     directPrereqIDs(m.dag, match.ConceptID),
		TransitivePrerequisites: transitivePrereqIDs(m.dag, match.ConceptID),
		Mentions:                match.Mentions,
		Evidence:                match.BestEvidence,
	}
}
