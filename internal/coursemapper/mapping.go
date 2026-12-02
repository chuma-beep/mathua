package coursemapper

import (
	"fmt"
	"math"
	"sort"
	"strings"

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
// lexical evidence, subject classification, modifier compatibility and the real
// prerequisite graph. It never invents a concept.
type Mapper struct {
	dag     *concepts.DAG
	indexes []conceptIndex
	idf     map[string]float64
	byID    map[string]*conceptIndex
}

func NewMapper(dag *concepts.DAG) *Mapper {
	m := &Mapper{dag: dag, idf: map[string]float64{}, byID: map[string]*conceptIndex{}}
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
	return m
}

// MapDocument maps every extracted topic. It first infers the document's broad
// subject so ambiguous phrases such as "Metric spaces" choose the matching
// subject family.
func (m *Mapper) MapDocument(doc *ExtractedDocument) []Topic {
	if doc == nil {
		return nil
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
	// Iterate in document order so a tie is deterministic and favours the
	// subject that appears first. A real analysis document that ends with a
	// topology section should still prefer real analysis for duplicate labels.
	preferred := ""
	best := 0
	for _, domain := range order {
		if votes[domain] > best {
			preferred, best = domain, votes[domain]
		}
	}
	out := make([]Topic, 0, len(doc.Topics))
	for i, topic := range doc.Topics {
		mapped := m.MapTopicWithDomain(topic, preferred)
		if mapped.ID == "" {
			mapped.ID = fmt.Sprintf("t%d", i+1)
		}
		out = append(out, mapped)
	}
	return out
}

// MapTopic maps one topic without document-level subject context.
func (m *Mapper) MapTopic(topic ExtractedTopic) Topic {
	return m.MapTopicWithDomain(topic, "")
}

// MapTopicWithDomain maps one topic and uses preferredDomain only as a
// tie-breaker.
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
	domainTokens := cloneTokens(tokens)
	for token := range subjectTokens(topic.Name + " " + strings.Join(topic.Objectives, " ")) {
		domainTokens[token] = true
	}
	domain, domainScore := m.classifyDomain(domainTokens)
	if preferredDomain != "" && (domainScore < 0.5 || domain == preferredDomain) {
		domain = preferredDomain
	}
	if isBroadTopic(phrase) {
		t.Rationale = "This is a broad subject name, not a specific concept. It is left unmatched; the closest concepts are suggestions only."
		t.Supporting = m.supporting(tokens, domain, 4)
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
	aliasID := exactAlias(topic.Name)
	if aliasID == "" {
		aliasID = canonicalAlias(phrase)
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
		if !sharesCoreToken(tokens, idx) {
			continue
		}
		score := m.scoreTopic(phrase, tokens, domain, domainScore, preferredDomain, idx)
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
	if len(candidates) == 0 || candidates[0].score < LowThreshold {
		t.Rationale = "No canonical concept has enough specific evidence for a defensible match."
		t.Supporting = m.supporting(tokens, domain, 4)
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
		t.Supporting = m.supporting(tokens, domain, 4, bestCandidate.idx.concept.ID)
	}
	return t
}

func (m *Mapper) scoreTopic(phrase string, topic map[string]bool, domain string, domainScore float64, preferred string, idx *conceptIndex) float64 {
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
	labelCoverage := m.weightedCoverage(topic, idx.labelTokens)
	topicCoverage := m.weightedCoverage(idx.labelTokens, topic)
	jaccard := m.weightedJaccard(topic, idx.labelTokens)
	bestKP := 0.0
	for _, kp := range idx.kp {
		if s := m.weightedCoverage(topic, kp.tokens); s > bestKP {
			bestKP = s
		}
	}
	base := 0.40*labelCoverage + 0.20*topicCoverage + 0.20*jaccard + 0.20*bestKP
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
	extraModifiers := 0
	for token := range idx.allTokens {
		if isModifier(token) && !topic[token] {
			extraModifiers++
		}
	}
	if extraModifiers > 0 {
		base -= 0.10 * math.Min(3, float64(extraModifiers))
	}
	extraGeneric := 0
	for token := range idx.labelTokens {
		if isGenericToken(token) && !topic[token] {
			extraGeneric++
		}
	}
	if extraGeneric > 0 {
		base -= 0.04 * math.Min(2, float64(extraGeneric))
	}
	extraSubject := 0
	for token := range idx.allTokens {
		if isSubjectNoun(token) && !topic[token] {
			extraSubject++
		}
	}
	if extraSubject > 0 {
		base -= 0.16 * math.Min(3, float64(extraSubject))
	}
	base -= 0.004 * float64(idx.depth)
	if base < 0 {
		return 0
	}
	if base > 1 {
		return 1
	}
	return base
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

func (m *Mapper) supporting(topic map[string]bool, domain string, limit int, exclude ...string) []string {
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
		score := m.scoreTopic("", topic, domain, 1, domain, idx)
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
		out[token] = true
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

func singular(s string) string {
	switch {
	case strings.HasSuffix(s, "ies") && len(s) > 4:
		return s[:len(s)-3] + "y"
	case strings.HasSuffix(s, "ses") || strings.HasSuffix(s, "xes") || strings.HasSuffix(s, "ches") || strings.HasSuffix(s, "shes"):
		return s[:len(s)-2]
	case strings.HasSuffix(s, "s") && !strings.HasSuffix(s, "ss") && len(s) > 3:
		return s[:len(s)-1]
	default:
		return s
	}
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
	"derivative":                            "calc.deriv.concept",
	"limit":                                 "calc.limit.concept",
	"continuity":                            "calc.limit.continuity",
	"integration":                           "calc.integral.definite",
	"vector space":                          "linalg.space.axioms",
	"vector spaces":                         "linalg.space.axioms",
	"eigenvalue":                            "linalg.eigen.concept",
	"eigenvector":                           "linalg.eigen.concept",
	"determinant":                           "linalg.det.properties",
	"linear transformation":                 "linalg.lintrans.concept",
	"orthogonality":                         "linalg.inner_product",
	"metric space":                          "ra.metric.spaces",
	"compactness":                           "ra.limit.compact",
	"brouwer fixed point theorem":           "topo.brouwer",
	"dynamic programming":                   "discrete.algorithms.dynamic_programming",
	"bayes theorem":                         "stat.prob.bayes",
	"markov chain":                          "prob.process.markov_chain",
	"fourier series":                        "calc.series.fourier",
	"modular arithmetic":                    "nt.basics.modular",
	"linear programming":                    "optim.lp_standard_form",
	"hypothesis testing":                    "stat.infer.hypothesis",
	"limits and continuity":                 "calc.limit.concept",
	"applications of differentiation":       "calc.deriv.applications",
	"applications of derivatives":           "calc.deriv.applications",
	"least-squares regression line":         "stat.reg.least_squares",
	"least squares regression line":         "stat.reg.least_squares",
	"vectors":                               "precalc.vector.basics",
	"geometrical representation of vectors": "precalc.vector.basics",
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
		keywords := domainKeywords[domain]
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
	"calc3":                  setOf("multivariable", "partial", "gradient", "directional", "jacobian", "double", "triple", "surface", "line", "flux", "divergence", "curl", "stokes", "green", "vector", "field", "lagrange", "maximum", "minimum"),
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
