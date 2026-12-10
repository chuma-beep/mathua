package coursemapper

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// PageText is one page of extracted text. Page numbers are 1-based and match
// the numbers a the model can cite back.
type PageText struct {
	Page int    `json:"page"`
	Text string `json:"text"`
}

// DigestMaxChars is the structural digest bound. A model call that carries the
// digest stays fast and cheap because the digest is about 4,500 tokens at the
// 18,000 character cap.
const DigestMaxChars = 18000

// SplitPages turns raw text with form-feed page breaks into pages. Output with
// more pages than maxPages is truncated, never resampled.
func SplitPages(text string, maxPages int) []PageText {
	if maxPages < 1 {
		maxPages = 1
	}
	raw := strings.Split(text, "\f")
	pages := make([]PageText, 0, len(raw))
	for i, chunk := range raw {
		if i >= maxPages {
			break
		}
		chunk = strings.TrimRight(chunk, "\r\n")
		pages = append(pages, PageText{Page: i + 1, Text: chunk})
	}
	for len(pages) > 0 && strings.TrimSpace(pages[len(pages)-1].Text) == "" {
		pages = pages[:len(pages)-1]
	}
	return pages
}

var digitsRE = regexp.MustCompile(`\d+`)

// marginTemplate reduces a line to the shape that survives a page change.
// Digits become one marker because a running header carries the page number on
// every second line, and that number is the only part that differs.
func marginTemplate(line string) string {
	line = strings.ToLower(normaliseUnicode(line))
	line = digitsRE.ReplaceAllString(line, "#")
	return strings.Join(strings.Fields(line), " ")
}

// stripRepeatedMarginLines removes running headers and footers. A template is
// stripped only when it appears in the margin of at least 40% of the pages and
// on at least four pages, so a short syllabus keeps its cover lines and a real
// running header such as "MTH 281   COURSE GUIDE" disappears.
func stripRepeatedMarginLines(pages []PageText) []PageText {
	if len(pages) < 4 {
		return pages
	}
	counts := map[string]int{}
	for _, page := range pages {
		seen := map[string]bool{}
		for _, line := range marginLines(page.Text) {
			t := marginTemplate(line)
			if t == "" || len(t) < 4 || seen[t] {
				continue
			}
			seen[t] = true
			counts[t]++
		}
	}
	threshold := len(pages) * 40 / 100
	if threshold < 4 {
		threshold = 4
	}
	repeated := map[string]bool{}
	for t, n := range counts {
		if n >= threshold {
			repeated[t] = true
		}
	}
	if len(repeated) == 0 {
		return pages
	}
	out := make([]PageText, 0, len(pages))
	for _, page := range pages {
		lines := strings.Split(page.Text, "\n")
		keep := make([]string, 0, len(lines))
		for _, line := range lines {
			if strings.TrimSpace(line) == "" {
				keep = append(keep, line)
				continue
			}
			if repeated[marginTemplate(line)] {
				continue
			}
			keep = append(keep, line)
		}
		out = append(out, PageText{Page: page.Page, Text: strings.Join(keep, "\n")})
	}
	return out
}

// marginLines returns the considered margin of a page: its first three and last
// three non-empty lines, in document order.
func marginLines(text string) []string {
	lines := make([]string, 0, 8)
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		lines = append(lines, line)
	}
	if len(lines) <= 6 {
		return lines
	}
	out := make([]string, 0, 6)
	out = append(out, lines[:3]...)
	out = append(out, lines[len(lines)-3:]...)
	return out
}

var structuralHeadingREs = []*regexp.Regexp{
	regexp.MustCompile(`(?i)^(?:table of )?contents?\b`),
	regexp.MustCompile(`(?i)^[ivxlcdmw]{1,6}\s+contents?\b`),
	regexp.MustCompile(`(?i)^syllabus\b`),
	regexp.MustCompile(`(?i)^course\s+(?:outline|content|contents|schedule|calendar)\b`),
	regexp.MustCompile(`(?i)^weekly\s+(?:schedule|topics|plan|outline)\b`),
	regexp.MustCompile(`(?i)^learning\s+(?:objectives|outcomes)\b`),
	regexp.MustCompile(`(?i)^programme\s+\d+\b`),
	regexp.MustCompile(`(?i)^module\s+\d+\b`),
	regexp.MustCompile(`(?i)^unit\s+\d+\b`),
	regexp.MustCompile(`(?i)^chapter\s+\d+\b`),
	regexp.MustCompile(`(?i)^week\s+\d+\b`),
	regexp.MustCompile(`(?i)^lecture\s+\d+\b`),
	regexp.MustCompile(`(?i)^topic\s+\d+\b`),
	regexp.MustCompile(`(?i)^session\s+\d+\b`),
	regexp.MustCompile(`(?i)^part\s+\d+\b`),
	regexp.MustCompile(`(?i)^section\s+\d+\b`),
	regexp.MustCompile(`(?i)^main\s+contents?\b`),
	regexp.MustCompile(`^#{1,3}\s+\S`),
}

var tocLineWithPageNumRE = regexp.MustCompile(`[A-Za-z][A-Za-z0-9\s,'’()\-/:&]{2,}\s+(?:\.{2,}\s*)?\d{1,4}\s*$`)

// isTOCContinuationPage identifies continuation pages of a multi-page textbook
// table of contents (where running headers may have been stripped or OCR'd).
func isTOCContinuationPage(lines []string) bool {
	hits := 0
	for _, line := range lines {
		t := strings.TrimSpace(line)
		if len(t) < 6 || len(t) > 140 {
			continue
		}
		if tocLineWithPageNumRE.MatchString(t) {
			hits++
			if hits >= 6 {
				return true
			}
		}
	}
	return false
}

var numberedHeadingRE = regexp.MustCompile(`^\d+\.\d+\s+[A-Z]`)

var bodyStartRE = regexp.MustCompile(`(?i)^1\.0\s+introduction\b`)

func isStructuralHeading(line string) bool {
	t := strings.TrimSpace(line)
	for _, re := range structuralHeadingREs {
		if re.MatchString(t) {
			return true
		}
	}
	return false
}

// BuildStructuralDigest selects the pages a model needs to see: the front
// matter that carries the course identity and the main outline, then every page
// that opens a unit, module, chapter, week or contents list. Each page is
// labelled with its number so an answer can cite a real page.
func BuildStructuralDigest(pages []PageText, maxChars int) string {
	if maxChars <= 0 {
		maxChars = DigestMaxChars
	}
	pages = stripRepeatedMarginLines(pages)
	if len(pages) == 0 {
		return ""
	}
	var b strings.Builder
	used := 0
	appendPage := func(page PageText, body string) bool {
		body = strings.TrimSpace(body)
		if body == "" {
			return true
		}
		block := fmt.Sprintf("=== PAGE %d ===\n%s\n\n", page.Page, body)
		if used+len(block) > maxChars {
			return false
		}
		b.WriteString(block)
		used += len(block)
		return true
	}

	frontLimit := 8
	if len(pages) < frontLimit {
		frontLimit = len(pages)
	}
	frontBudget := maxChars
	if frontBudget > 9000 {
		frontBudget = 9000
	}
	frontUsed := 0
	for i := 0; i < frontLimit; i++ {
		text := strings.TrimSpace(pages[i].Text)
		if text == "" {
			continue
		}
		header := fmt.Sprintf("=== PAGE %d ===\n", pages[i].Page)
		block := header + text + "\n\n"
		if frontUsed+len(block) > frontBudget {
			remaining := frontBudget - frontUsed - len(header) - 2
			if remaining < 200 {
				break
			}
			clipped := clipTextAtBoundary(text, remaining)
			if clipped == "" {
				break
			}
			block = header + clipped + "\n\n"
		}
		b.WriteString(block)
		frontUsed += len(block)
		used += len(block)
	}

	headingLines := 0
	for i := frontLimit; i < len(pages); i++ {
		for _, line := range strings.Split(pages[i].Text, "\n") {
			if numberedHeadingRE.MatchString(strings.TrimSpace(line)) {
				headingLines++
			}
		}
	}

	for i := frontLimit; i < len(pages); i++ {
		page := pages[i]
		lines := strings.Split(page.Text, "\n")
		start := -1
		for j, line := range lines {
			if isStructuralHeading(line) {
				start = j
				break
			}
		}
		if start < 0 && page.Page <= 30 && isTOCContinuationPage(lines) {
			start = 0
		}
		if start < 0 {
			continue
		}
		if !appendPage(page, structuralExcerpt(lines[start:])) {
			break
		}
	}

	if headingLines < 10 {
		for i := frontLimit; i < len(pages); i++ {
			var picked []string
			for _, line := range strings.Split(pages[i].Text, "\n") {
				if numberedHeadingRE.MatchString(strings.TrimSpace(line)) {
					picked = append(picked, strings.TrimSpace(line))
				}
			}
			if len(picked) == 0 {
				continue
			}
			if !appendPage(pages[i], strings.Join(picked, "\n")) {
				break
			}
		}
	}
	return strings.TrimSpace(b.String())
}

// structuralExcerpt keeps the heading line and up to 35 following non-empty
// lines, stopping at the unit body prose. The 1,500 character ceiling keeps one
// dense contents page from consuming the whole digest.
func structuralExcerpt(lines []string) string {
	var b strings.Builder
	kept := 0
	for i, line := range lines {
		t := strings.TrimSpace(line)
		if t == "" {
			continue
		}
		if i > 0 && bodyStartRE.MatchString(t) {
			break
		}
		b.WriteString(t)
		b.WriteByte('\n')
		kept++
		if kept >= 48 || b.Len() >= 1800 {
			break
		}
	}
	return b.String()
}

func clipTextAtBoundary(s string, maxBytes int) string {
	if maxBytes <= 0 || len(s) == 0 {
		return ""
	}
	if len(s) <= maxBytes {
		return s
	}
	// Walk backward to a valid UTF-8 rune boundary, then prefer a newline.
	cut := maxBytes
	for cut > 0 && (s[cut]&0xC0) == 0x80 {
		cut--
	}
	prefix := s[:cut]
	if nl := strings.LastIndexByte(prefix, '\n'); nl >= cut/2 {
		return strings.TrimSpace(prefix[:nl])
	}
	return strings.TrimSpace(prefix)
}

// digestPageOrder is a test seam: it reports the pages a digest names.
func digestPageOrder(digest string) []int {
	re := regexp.MustCompile(`=== PAGE (\d+) ===`)
	var out []int
	for _, m := range re.FindAllStringSubmatch(digest, -1) {
		var n int
		fmt.Sscanf(m[1], "%d", &n)
		out = append(out, n)
	}
	sort.Ints(out)
	return out
}
