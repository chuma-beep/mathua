package coursemapper

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/ledongthuc/pdf"
)

const (
	MaxDocumentBytes   = 64 << 20
	MaxZipUncompressed = 64 << 20
	maxZipEntries      = 4000
	maxDocxTextBytes   = 8 << 20
	maxTopics          = 300
)

var ErrUnsupportedDocument = errors.New("unsupported document type")
var ErrNoTopics = errors.New("no mathematical course topics were found")
var ErrOCRRequired = errors.New("the PDF contains no text; OCR is required")

type blockKind string

const (
	blockHeading   blockKind = "heading"
	blockParagraph blockKind = "paragraph"
	blockList      blockKind = "list"
	blockTable     blockKind = "table"
)

type block struct {
	kind   blockKind
	text   string
	level  int
	page   int
	font   float64
	cells  []string
	source string
}

// Extract parses a PDF, DOCX, Markdown or plain text document and returns the
// document plus its detected content type. It never executes macros or embedded
// scripts and never trusts the filename extension.
func Extract(data []byte, maxPages int) (*ExtractedDocument, string, error) {
	if len(data) == 0 {
		return nil, "", errors.New("the document is empty")
	}
	if len(data) > MaxDocumentBytes {
		return nil, "", fmt.Errorf("the document is larger than %d bytes", MaxDocumentBytes)
	}
	if maxPages <= 0 {
		maxPages = 200
	}
	if isPDF(data) {
		doc, err := extractPDF(data, maxPages)
		return doc, "application/pdf", err
	}
	if isDOCX(data) {
		doc, err := extractDOCX(data, maxPages)
		return doc, "application/vnd.openxmlformats-officedocument.wordprocessingml.document", err
	}
	if isPlainText(data) {
		return extractText(data, maxPages)
	}
	return nil, "", fmt.Errorf("%w: %s", ErrUnsupportedDocument, detectUnsupportedFormat(data))
}

func isPDF(data []byte) bool {
	return bytes.HasPrefix(bytes.TrimSpace(data), []byte("%PDF-"))
}

func isDOCX(data []byte) bool {
	if len(data) < 4 || !bytes.HasPrefix(data, []byte("PK\x03\x04")) {
		return false
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return false
	}
	for _, f := range zr.File {
		if strings.EqualFold(f.Name, "word/document.xml") {
			return true
		}
	}
	return false
}

func extractPDF(data []byte, maxPages int) (*ExtractedDocument, error) {
	reader, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	pages := 0
	if err != nil {
		if errors.Is(err, pdf.ErrInvalidPassword) {
			return nil, errors.New("the PDF is encrypted; upload an unlocked copy")
		}
		infoPages, infoEncrypted, ok := pdfInfoInspect(data)
		if infoEncrypted {
			return nil, errors.New("the PDF is encrypted; upload an unlocked copy")
		}
		if !ok || infoPages <= 0 {
			return nil, fmt.Errorf("could not read the PDF: %w", err)
		}
		reader = nil
		pages = infoPages
	} else {
		pages = reader.NumPage()
	}
	if pages <= 0 {
		return nil, errors.New("the PDF has no pages")
	}
	scanPages := pages
	truncated := false
	if scanPages > maxPages {
		scanPages = maxPages
		truncated = true
	}

	textPages := popplerPDFPages(data, scanPages)
	hasPoppler := popplerAvailable()

	var blocks []block
	textSeen := false
	// Avoid walking hundreds of scanned image streams in pure Go when poppler
	// is installed and already confirmed there is no readable text layer.
	shouldScanPureGo := reader != nil && (len(textPages) > 0 || !hasPoppler)
	if shouldScanPureGo {
		for page := 1; page <= scanPages; page++ {
			content := reader.Page(page).Content()
			pageBlocks := blocksFromPDFPieces(content.Text, page)
			if len(pageBlocks) > 0 {
				textSeen = true
				blocks = append(blocks, pageBlocks...)
			}
		}
	}

	if len(textPages) == 0 && len(blocks) > 0 {
		textPages = pagesFromBlocks(blocks)
	}
	popplerText := joinPageText(textPages)
	readable := (textSeen || len(textPages) > 0) && hasReadableText(popplerText, scanPages)

	ocrApplied := false
	if !readable {
		if ocrPages, attempted := ocrPDFPages(data, scanPages); attempted && len(ocrPages) > 0 {
			ocrText := joinPageText(ocrPages)
			if hasReadableText(ocrText, maxInt(1, len(ocrPages))) {
				textPages = ocrPages
				popplerText = ocrText
				blocks = blocksFromPages(ocrPages)
				ocrApplied = true
				readable = true
			}
		}
	}

	if !readable {
		reasonDiag := "text=0"
		warning := "This document has no readable text. It may be a scan or a photograph."
		if textSeen || len(textPages) > 0 {
			reasonDiag = "text=unreadable_glyphs"
			warning = "This document has no readable text. It may be a scan or use unmapped math fonts."
		}
		doc := &ExtractedDocument{
			PageCount:   pages,
			Origin:      OriginEmpty,
			EmptyReason: EmptyReasonNoText,
			NeedsOCR:    true,
			Diagnostics: []string{
				fmt.Sprintf("format=pdf pages=%d", pages),
				reasonDiag,
				"empty_reason=no_text",
				"ocr_required=true",
			},
			Warnings: []string{warning},
		}
		return doc, nil
	}

	doc := analyseBlocks(blocks, pages, "pdf")
	var segments []Segment
	var segSource string
	if ocrApplied {
		segments, segSource = segmentTextDocument(textPages, doc.Sections)
		doc.Diagnostics = append(doc.Diagnostics, "ocr_applied=true", fmt.Sprintf("ocr_pages=%d", len(textPages)))
		if pages > len(textPages) {
			doc.Warnings = append(doc.Warnings, fmt.Sprintf("Scanned PDF detected. OCR read the first %d pages (cover and table of contents) of this %d-page document.", min(scanPages, DefaultOCRMaxPages), pages))
		}
	} else {
		segments, segSource = segmentPDF(data, reader, textPages)
		if truncated {
			doc.Diagnostics = append(doc.Diagnostics, fmt.Sprintf("pages_scanned=%d/%d", scanPages, pages))
			doc.Warnings = append(doc.Warnings, fmt.Sprintf("Long PDF detected. Extracted the first %d pages of this %d-page document.", scanPages, pages))
		}
	}
	doc.Segments = segments
	doc.Diagnostics = append(doc.Diagnostics, fmt.Sprintf("segments=%d segments_source=%s", len(segments), segSource))

	topics, origin := extractDirectionA(textPages, segments, doc.Topics)
	doc.Topics = topics
	doc.Origin = origin
	if origin != "" {
		doc.Diagnostics = append(doc.Diagnostics, fmt.Sprintf("topics_source=%s topics=%d", origin, len(topics)))
	} else {
		doc.Diagnostics = append(doc.Diagnostics, "topics_source=none topics=0")
	}
	doc.Diagnostics = replaceTopicCount(doc.Diagnostics, len(doc.Topics))
	doc.Digest = BuildStructuralDigest(textPages, DigestMaxChars)
	repairDocumentMeta(doc, popplerText)
	return doc, nil
}

var (
	tocEntryRE   = regexp.MustCompile(`^(\d{1,2}(?:\.\d{1,2}){0,2})\s+(.+?)\s*(?:\.\s*){2,}\s*\d{1,3}\s*$`)
	tocUnitRE    = regexp.MustCompile(`^(\d{1,2})\s+([A-Z][^.]{2,100})$`)
	tocSectionRE = regexp.MustCompile(`^\d{1,2}(?:\.\d{1,2}){1,2}\s+\S`)
)

// popplerMaxOutputBytes bounds the text that leaves pdftotext. A compressed PDF
// can expand without limit, and this process runs on a 1 GB VM.
const popplerMaxOutputBytes = 16 << 20

var (
	tocHeadingRE    = regexp.MustCompile(`(?i)^(?:table\s+of\s+)?contents?(?:\s+pages?)?$`)
	mainContentsRE  = regexp.MustCompile(`(?i)^main\s+contents?(?:\s+pages?)?$`)
	unitHeadingRE   = regexp.MustCompile(`(?i)^(?:unit|chapter)\s+(\d{1,2})\s*[:.]?\s*(.*)$`)
	moduleHeadingRE = regexp.MustCompile(`(?i)^module\s+(\d{1,2})\b`)
	bodyIntroRE     = regexp.MustCompile(`(?i)^(?:\d+\.0\s+)?(introduction|course\s+aims?|working\s+through\s+this\s+course)\b`)
	unitSectionRE   = regexp.MustCompile(`^(\d{1,2})\.(\d{1,2})(?:\.(\d{1,2}))?\s+(.+?)\s*$`)
	bodyHeadingRE   = regexp.MustCompile(`(?i)^\d+\.0\s+(introduction|objectives?|conclusion|summary)\b`)
	boilerplateRE   = regexp.MustCompile(`(?i)^(tutor-marked assignment|references?(/further reading)?|further reading|assessment|course materials?|working through this course|study units?|course guide|grading|objectives?|introduction|main contents?|conclusion|summary|contents?)\b`)
	trailingPageRE  = regexp.MustCompile(`\s*\.{2,}\s*\d{1,3}\s*$`)
	trailingNumRE   = regexp.MustCompile(`\s+\d{1,3}\s*$`)
	headingNumberRE = regexp.MustCompile(`^\d+(?:\.\d+)*\s*`)
)

func popplerPDFText(data []byte, maxPages int) string {
	pages := popplerPDFPages(data, maxPages)
	if len(pages) == 0 {
		return ""
	}
	var b strings.Builder
	for i, page := range pages {
		if i > 0 {
			b.WriteString("\f\n")
		}
		b.WriteString(page.Text)
	}
	return b.String()
}

// popplerPDFPages runs pdftotext once and splits the output on form feeds, so
// the outline parser and the structural digest share one pass over the PDF.
func popplerPDFPages(data []byte, maxPages int) []PageText {
	if maxPages < 1 {
		maxPages = 1
	}
	file, err := os.CreateTemp("", "mathua-outline-*.pdf")
	if err != nil {
		return nil
	}
	name := file.Name()
	defer os.Remove(name)
	if _, err := file.Write(data); err != nil {
		file.Close()
		return nil
	}
	if err := file.Close(); err != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "pdftotext", "-layout", "-enc", "UTF-8", "-f", "1", "-l", strconv.Itoa(maxPages), name, "-")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil
	}
	if err := cmd.Start(); err != nil {
		return nil
	}
	out, readErr := io.ReadAll(io.LimitReader(stdout, popplerMaxOutputBytes))
	waitErr := cmd.Wait()
	if readErr != nil || waitErr != nil {
		return nil
	}
	return SplitPages(string(out), maxPages)
}

// parseOutlineTopics keeps the historical text entry point and delegates to the
// page-aware parser.
func parseOutlineTopics(text string) []ExtractedTopic {
	if strings.TrimSpace(text) == "" {
		return nil
	}
	maxPages := len(strings.Split(text, "\f"))
	return parseOutlinePages(SplitPages(text, maxPages))
}

// parseOutlinePages reads every contents block in the document rather than the
// first one. Modular courseware repeats a contents list inside each unit, and
// those lists often print section numbers without dotted page numbers.
func parseOutlinePages(pages []PageText) []ExtractedTopic {
	if len(pages) == 0 {
		return nil
	}
	type outlineLine struct {
		text   string
		source string
		page   int
		indent int
	}
	var lines []outlineLine
	for _, page := range pages {
		for _, raw := range strings.Split(page.Text, "\n") {
			t := strings.TrimSpace(raw)
			if t == "" {
				continue
			}
			indent := 0
			for _, r := range raw {
				if r == ' ' {
					indent++
					continue
				}
				if r == '\t' {
					indent += 4
					continue
				}
				break
			}
			lines = append(lines, outlineLine{text: t, source: fmt.Sprintf("p.%d", page.Page), page: page.Page, indent: indent})
		}
	}

	seen := map[string]bool{}
	byNumber := map[string]string{}
	unitTitle := map[string]string{}
	var topics []ExtractedTopic

	add := func(name, parent, source string, level int) bool {
		name = cleanTopicName(name)
		if name == "" || len(name) < 3 || len(name) > 160 || isNoiseTopic(name) || outlineGeneric(name) {
			return false
		}
		key := strings.ToLower(strings.Join(strings.Fields(name), " "))
		if seen[key] {
			return false
		}
		seen[key] = true
		topics = append(topics, ExtractedTopic{
			ID:             fmt.Sprintf("t%d", len(topics)+1),
			Name:           name,
			Parent:         parent,
			Level:          level,
			SourceLocation: source,
		})
		return true
	}
	unitPrefixed := map[string]bool{}
	unitParent := func(number string) string {
		title := unitTitle[number]
		if title == "" {
			return ""
		}
		if unitPrefixed[number] {
			return fmt.Sprintf("Unit %s: %s", number, title)
		}
		return title
	}

	inContents := false
	currentUnit := ""
	pending := ""
	tocUnitOneTitle := ""
	firstEntry := false
	// seenInBlock holds the section numbers already read in the current
	// contents list. The body repeats them as headings, which is how the end
	// of the list is detected without guessing from capitalisation alone.
	seenInBlock := map[string]bool{}

	for i := 0; i < len(lines); i++ {
		t := lines[i].text
		source := lines[i].source

		if moduleHeadingRE.MatchString(t) {
			// "MODULE 1" groups the units that follow. It is not a unit of the
			// course, so it must not overwrite the title of unit one.
			currentUnit = ""
			inContents = false
			pending = ""
			continue
		}

		if m := unitHeadingRE.FindStringSubmatch(t); m != nil {
			number := m[1]
			title := cleanOutlineTitle(m[2])
			title = trailingNumRE.ReplaceAllString(title, "")
			if wrapsToNextLine(title) {
				for j := i + 1; j < len(lines); j++ {
					next := strings.TrimSpace(lines[j].text)
					if next == "" {
						continue
					}
					if len(next) < 60 && !strings.ContainsAny(next, "0123456789") && !tocHeadingRE.MatchString(next) && !strings.EqualFold(next, "CONTENTS") {
						title = strings.TrimSpace(title + " " + next)
						i = j
					}
					break
				}
			}
			if title == "" {
				// The title sits on the following line in many modular PDFs.
				currentUnit = number
				inContents = false
				pending = ""
				continue
			}
			// The contents page usually names the unit before the unit's own
			// heading does, in sentence case and with the title wrapped across
			// two lines. Keep the contents name, because the later heading is
			// truncated and reads worse as a topic.
			if existing := byNumber[number]; existing != "" {
				currentUnit = number
				unitTitle[number] = existing
				unitPrefixed[number] = true
				inContents = false
				tocUnitOneTitle = ""
				continue
			}
			currentUnit = number
			unitTitle[number] = title
			unitPrefixed[number] = true
			byNumber[number] = title
			add(title, "", source, 0)
			inContents = false
			tocUnitOneTitle = ""
			continue
		}

		if tocHeadingRE.MatchString(t) || mainContentsRE.MatchString(t) {
			inContents = true
			pending = ""
			tocUnitOneTitle = ""
			firstEntry = false
			seenInBlock = map[string]bool{}
			continue
		}

		if inContents {
			// A section number that has already been listed is the body
			// heading, not a second entry.
			if m := unitSectionRE.FindStringSubmatch(t); m != nil && !strings.HasSuffix(t, "-") {
				full := strings.Join([]string{m[1], m[2]}, ".")
				if m[3] != "" {
					full = strings.Join([]string{m[1], m[2], m[3]}, ".")
				}
				// A repeated number only marks the body when the line sits at the
				// margin. Guides sometimes print the same section number twice in
				// a contents list (two 3.6 entries), and those are still indented.
				if seenInBlock[full] && lines[i].indent <= 2 {
					inContents = false
					pending = ""
					continue
				}
			}
			if len(t) > 140 && strings.Contains(t, ". ") && !tocEntryRE.MatchString(t) {
				inContents = false
				pending = ""
				continue
			}
		}

		if bodyIntroRE.MatchString(t) {
			// Sentence case "1.0 Introduction" is the first line of a unit's
			// contents list, so it only ends the block once a section has been
			// read, and a caps heading always ends it.
			if len(seenInBlock) > 0 || capsHeading(t) {
				inContents = false
				pending = ""
				continue
			}
		}

		if bodyHeadingRE.MatchString(t) && currentUnit == "" {
			inContents = false
			pending = ""
			continue
		}

		if !inContents {
			continue
		}
		if pending != "" {
			t = pending + " " + t
			pending = ""
		}
		if !firstEntry && !strings.ContainsAny(t, "0123456789") && len(t) < 80 && !boilerplateRE.MatchString(t) {
			tocUnitOneTitle = t
			continue
		}
		if tocUnitOneTitle != "" && !strings.ContainsAny(t, "0123456789") && len(t) < 80 && !boilerplateRE.MatchString(t) {
			tocUnitOneTitle = t
			continue
		}
		if m := tocEntryRE.FindStringSubmatch(t); m != nil {
			firstEntry = true
			number, title := m[1], cleanOutlineTitle(m[2])
			if strings.HasPrefix(number, "1.") && unitTitle["1"] == "" && tocUnitOneTitle != "" {
				unitTitle["1"] = cleanOutlineTitle(tocUnitOneTitle)
				byNumber["1"] = unitTitle["1"]
				add(unitTitle["1"], "", source, 0)
			}
			parts := strings.Split(number, ".")
			parent := ""
			if len(parts) > 1 {
				if p := unitParent(parts[0]); p != "" {
					parent = p
				} else if p := byNumber[strings.Join(parts[:len(parts)-1], ".")]; p != "" {
					parent = p
				}
			} else if currentUnit != "" {
				parent = unitParent(currentUnit)
			}
			if add(title, parent, source, len(parts)-1) {
				byNumber[number] = title
			}
			seenInBlock[number] = true
			continue
		}
		// A numbered line that ends with a hyphen is a wrapped contents
		// entry, not a per-unit section heading. Let the pending-title
		// path join it with the next line and read its page number.
		if m := unitSectionRE.FindStringSubmatch(t); m != nil && !strings.HasSuffix(t, "-") {
			number := m[1] + "." + m[2]
			title := cleanOutlineTitle(m[4])
			if m[2] == "0" {
				// "1.0 Introduction" and "5.0 NUMERICAL INTEGRATION" are unit
				// headings rather than subsections, and the unit is already a
				// topic.
				continue
			}
			if title == "" || boilerplateRE.MatchString(title) {
				continue
			}
			// Section numbers restart at 3.1 inside every unit of a NOUN
			// course guide ("3.0 Main Content" precedes them), so the unit
			// being read wins over the section prefix.
			parent := ""
			if currentUnit != "" {
				parent = unitParent(currentUnit)
			}
			if parent == "" {
				if u := m[1]; u != "" {
					parent = unitParent(u)
					if parent == "" {
						parent = "Unit " + u
					}
				}
			}
			if add(title, parent, source, 1) {
				byNumber[number] = title
			}
			seenInBlock[number] = true
			continue
		}
		if tocSectionRE.MatchString(t) && !strings.HasSuffix(t, ".") {
			// A wrapped title: the page number is on the next line.
			pending = t
			continue
		}
		if m := tocUnitRE.FindStringSubmatch(t); m != nil {
			number, title := m[1], cleanOutlineTitle(m[2])
			if add(title, "", source, 0) {
				byNumber[number] = title
				unitTitle[number] = title
			}
		}
	}
	if len(topics) < 3 {
		return nil
	}
	if len(topics) > maxTopics {
		topics = topics[:maxTopics]
	}
	attachSectionSnippets(topics, pages)
	return topics
}

// wrapsToNextLine reports whether a unit title was cut at a conjunction and
// continues on the next line, as in "UNIT 1   LIMITS, CONTINUITY AND" followed
// by "DIFFERENTIABILITY".
func wrapsToNextLine(title string) bool {
	upper := strings.ToUpper(strings.TrimSpace(title))
	if strings.HasSuffix(upper, ",") || strings.HasSuffix(upper, "-") {
		return true
	}
	for _, word := range []string{"AND", "OF", "IN", "FOR", "TO"} {
		if strings.HasSuffix(upper, " "+word) {
			return true
		}
	}
	return false
}

// attachSectionSnippets gives each section a short body excerpt so a generic
// title such as "Definition" can borrow evidence from what the section says.
// It never invents text: the excerpt is copied from the document.
func attachSectionSnippets(topics []ExtractedTopic, pages []PageText) {
	if len(topics) == 0 || len(pages) == 0 {
		return
	}
	type bodyLine struct {
		text string
		page int
	}
	var lines []bodyLine
	for _, page := range pages {
		for _, raw := range strings.Split(page.Text, "\n") {
			t := strings.TrimSpace(raw)
			if t == "" {
				continue
			}
			lines = append(lines, bodyLine{text: t, page: page.Page})
		}
	}
	for i := range topics {
		topic := &topics[i]
		if topic.Level < 1 || topic.Name == "" {
			continue
		}
		startPage := pageFromLocation(topic.SourceLocation)
		found, second := -1, -1
		for j := range lines {
			if !sectionHeadingMatches(lines[j].text, topic.Name) {
				continue
			}
			if lines[j].page > startPage {
				found = j
				break
			}
			if second < 0 {
				second = j
			}
		}
		if found < 0 {
			found = second
		}
		if found < 0 {
			continue
		}
		var words []string
		for j := found + 1; j < len(lines) && len(words) < 120; j++ {
			text := strings.Join(strings.Fields(lines[j].text), " ")
			if text == "" {
				continue
			}
			if isSectionBoundary(text) {
				break
			}
			words = append(words, strings.Fields(text)...)
		}
		if len(words) > 120 {
			words = words[:120]
		}
		topic.Snippet = strings.Join(words, " ")
	}
}

func pageFromLocation(location string) int {
	location = strings.TrimPrefix(location, "p.")
	page := 0
	for _, r := range location {
		if r < '0' || r > '9' {
			break
		}
		page = page*10 + int(r-'0')
	}
	return page
}

func sectionHeadingMatches(line, name string) bool {
	line = strings.TrimSpace(headingNumberRE.ReplaceAllString(strings.TrimSpace(line), ""))
	line = cleanTopicName(line)
	if line == "" {
		return false
	}
	if strings.EqualFold(line, name) {
		return true
	}
	// A wrapped heading ends with a hyphen on the first line.
	return strings.EqualFold(strings.TrimSuffix(line, "-"), name)
}

func isSectionBoundary(line string) bool {
	if unitHeadingRE.MatchString(line) || moduleHeadingRE.MatchString(line) || bodyHeadingRE.MatchString(line) {
		return true
	}
	if unitSectionRE.MatchString(line) || tocHeadingRE.MatchString(line) {
		return true
	}
	return false
}

// capsHeading reports whether a numbered heading such as "1.0      INTRODUCTION"
// is set in capitals. Course guides print contents in sentence case and body
// headings in caps, which is how the two are told apart.
func capsHeading(line string) bool {
	line = strings.TrimSpace(line)
	line = headingNumberRE.ReplaceAllString(line, "")
	if line == "" || !strings.ContainsFunc(line, unicode.IsLetter) {
		return false
	}
	return line == strings.ToUpper(line)
}

// replaceTopicCount keeps the diagnostics honest: the glyph reader counts the
// blocks it proposed, and the outline parser then replaces them, so the count
// it printed describes something the document no longer holds.
func replaceTopicCount(diags []string, n int) []string {
	out := make([]string, 0, len(diags))
	for _, d := range diags {
		if strings.HasPrefix(d, "topics=") {
			d = fmt.Sprintf("topics=%d", n)
		}
		out = append(out, d)
	}
	return out
}

func cleanOutlineTitle(title string) string {
	title = strings.TrimSpace(title)
	title = trailingPageRE.ReplaceAllString(title, "")
	title = regexp.MustCompile(`\s+\d{1,3}$`).ReplaceAllString(title, "")
	title = strings.Trim(title, ".-–— ")
	title = strings.ReplaceAll(title, "- ", "-")
	title = softHyphenRE.ReplaceAllString(title, "$1$2")
	title = ordinalRE.ReplaceAllString(title, "$1$2")
	return strings.Join(strings.Fields(title), " ")
}

func outlineGeneric(title string) bool {
	low := strings.ToLower(strings.Trim(strings.TrimSpace(title), " .:-"))
	switch low {
	case "introduction", "objectives", "main content", "main contents", "conclusion",
		"summary", "exercise", "exercises", "references", "reference", "further reading",
		"presentation schedule", "study units", "contents", "table of contents",
		"tutor-marked assignment", "assessment", "course guide", "course materials",
		"working through this course", "grading":
		return true
	}
	return false
}

// repairDocumentMeta uses the words on the document's own clean text layer to
// undo glyph splitting such as "There fore" or "Al gebr a". It does not invent
// words: a merge is accepted only when the joined form occurs in the document.
func repairDocumentMeta(doc *ExtractedDocument, text string) {
	words := popplerWordSet(text)
	if len(words) == 0 {
		return
	}
	repair := func(f *Field) {
		if f != nil && f.Value != "" {
			f.Value = softHyphenRE.ReplaceAllString(repairSpacedText(f.Value, words), "$1$2")
			f.Value = ordinalRE.ReplaceAllString(f.Value, "$1$2")
		}
	}
	repair(&doc.Meta.Institution)
	repair(&doc.Meta.Department)
	repair(&doc.Meta.CourseCode)
	repair(&doc.Meta.Title)
	repair(&doc.Meta.Instructor)
	repair(&doc.Meta.Description)
	repair(&doc.Meta.Semester)
	repair(&doc.Meta.ExamDate)
	for i := range doc.Meta.Objectives {
		repair(&doc.Meta.Objectives[i])
	}
	for i := range doc.Meta.Assessment {
		repair(&doc.Meta.Assessment[i])
	}
	for i := range doc.Meta.Prerequisites {
		repair(&doc.Meta.Prerequisites[i])
	}
	for i := range doc.Meta.Textbooks {
		repair(&doc.Meta.Textbooks[i])
	}
	for i := range doc.Meta.References {
		repair(&doc.Meta.References[i])
	}
	for i := range doc.Meta.AssessmentItems {
		doc.Meta.AssessmentItems[i].Name = repairSpacedText(doc.Meta.AssessmentItems[i].Name, words)
	}
	for i := range doc.Meta.Schedule {
		doc.Meta.Schedule[i].Topic = repairSpacedText(doc.Meta.Schedule[i].Topic, words)
	}
	if len(doc.Meta.Objectives) == 0 {
		doc.Meta.Objectives = objectivesFromPoppler(text)
	}
	if doc.Meta.Description.Status == StatusInferred {
		if d := descriptionFromPoppler(text); d != "" {
			doc.Meta.Description = Field{Value: d, Status: StatusInferred, Source: "introduction"}
		}
	}
	repairAssessmentFromPoppler(&doc.Meta, text)
}

// descriptionFromPoppler reads the course introduction from the clean text.
// The glyph reader often starts in the middle of the paragraph where a line
// was split, which produced fragments such as "Scientific world. Therefore".
func descriptionFromPoppler(text string) string {
	lower := strings.ToLower(text)
	if !strings.Contains(lower, "what you will learn") {
		return ""
	}
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if !strings.EqualFold(strings.TrimSpace(line), "introduction") {
			continue
		}
		var parts []string
		for _, next := range lines[i+1:] {
			t := strings.TrimSpace(next)
			if t == "" {
				if len(parts) > 0 {
					break
				}
				continue
			}
			low := strings.ToLower(t)
			if strings.HasPrefix(low, "what you will learn") || strings.HasPrefix(low, "course aim") || strings.HasPrefix(low, "course objectives") {
				break
			}
			parts = append(parts, t)
			if len(strings.Join(parts, " ")) > 600 {
				break
			}
		}
		desc := strings.Join(strings.Fields(strings.Join(parts, " ")), " ")
		if len(desc) < 40 {
			continue
		}
		if len(desc) > 420 {
			desc = desc[:420]
			if cut := strings.LastIndexAny(desc, ".?!"); cut > 40 {
				desc = desc[:cut+1]
			}
		}
		return desc
	}
	return ""
}

var (
	objectivesHeadingRE = regexp.MustCompile(`(?i)^\d+(?:\.\d+)*\s*(?:course\s+|learning\s+)?objectives?$`)
	objectivesEndRE     = regexp.MustCompile(`(?i)^(?:\d+(?:\.\d+)*\s*)?(?:main content|main contents|contents|conclusion|summary|exercises?|references?|further reading)\b`)
	romanObjectiveRE    = regexp.MustCompile(`(?i)^(?:\(?[ivxlcdm]{1,6}\)?)[.)]?\s+(.+)$`)
	numberedObjectiveRE = regexp.MustCompile(`^\d+[.)]\s+(.+)$`)
)

// objectivesFromPoppler reads the objectives list from the clean text. The
// block reader often misses it on a spaced PDF because the heading and the
// roman-numeral list are separate glyph runs.
func objectivesFromPoppler(text string) []Field {
	lines := strings.Split(text, "\n")
	inSection := false
	seen := map[string]bool{}
	var out []Field
	for _, line := range lines {
		t := strings.TrimSpace(line)
		if t == "" {
			continue
		}
		low := strings.ToLower(t)
		if objectivesHeadingRE.MatchString(low) {
			inSection = true
			continue
		}
		if !inSection {
			continue
		}
		if objectivesEndRE.MatchString(low) || regexp.MustCompile(`(?i)^unit\s+\d+\b`).MatchString(t) ||
			regexp.MustCompile(`(?i)^\d+(?:\.\d+)+\s+\S`).MatchString(t) {
			break
		}
		t = strings.TrimLeft(t, "•·-*–— \t")
		item := ""
		if m := romanObjectiveRE.FindStringSubmatch(t); m != nil {
			item = m[1]
		} else if m := numberedObjectiveRE.FindStringSubmatch(t); m != nil {
			item = m[1]
		}
		if item == "" {
			continue
		}
		item = cleanField(item)
		if len(item) < 3 || len(item) > 200 || isNoiseTopic(item) {
			continue
		}
		key := strings.ToLower(item)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, Field{Value: item, Status: StatusExplicit, Source: "objectives section"})
		if len(out) >= 20 {
			break
		}
	}
	return out
}

var (
	assignmentWeightRE = regexp.MustCompile(`(?is)\bAssignments?\b.{0,320}?(\d{1,3})\s*%`)
	finalWeightRE      = regexp.MustCompile(`(?is)\bFinal Examination\b.{0,320}?(\d{1,3})\s*%`)
)

// repairAssessmentFromPoppler recovers a two-row assessment table such as
// "Assignments 30% ... Final Examination 70%" when the glyph table split the
// label from its weight.
func repairAssessmentFromPoppler(meta *CourseMeta, text string) {
	if meta == nil {
		return
	}
	add := func(name, weight string) {
		if weight == "" {
			return
		}
		for _, item := range meta.AssessmentItems {
			if strings.Contains(strings.ToLower(item.Name), strings.ToLower(name)) {
				return
			}
		}
		meta.AssessmentItems = append(meta.AssessmentItems, AssessmentItem{Name: name, Weight: weight, Status: StatusExplicit, Source: "assessment section"})
		for _, f := range meta.Assessment {
			if strings.Contains(strings.ToLower(f.Value), strings.ToLower(name)) {
				return
			}
		}
		meta.Assessment = append(meta.Assessment, Field{Value: name + " | " + weight + " of course marks", Status: StatusExplicit, Source: "assessment section"})
	}
	if m := assignmentWeightRE.FindStringSubmatch(text); m != nil {
		add("Assignments", m[1]+"%")
	}
	if m := finalWeightRE.FindStringSubmatch(text); m != nil {
		add("Final Examination", m[1]+"%")
	}
}

func popplerWordSet(text string) map[string]bool {
	words := map[string]bool{}
	for _, field := range strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && r != '-' && r != '\''
	}) {
		field = strings.ToLower(strings.Trim(field, "-'"))
		if len(field) >= 2 {
			words[field] = true
		}
	}
	return words
}

func repairSpacedText(s string, words map[string]bool) string {
	tokens := strings.Fields(s)
	for i := 0; i < len(tokens); {
		merged := false
		for n := 4; n >= 2; n-- {
			if i+n > len(tokens) {
				continue
			}
			candidate := strings.Join(tokens[i:i+n], "")
			key := strings.ToLower(strings.Trim(candidate, ".,;:()[]{}"))
			if len(key) >= 3 && words[key] {
				tokens[i] = candidate
				tokens = append(tokens[:i+1], tokens[i+n:]...)
				merged = true
				break
			}
		}
		if !merged {
			i++
		}
	}
	return strings.Join(tokens, " ")
}

func extractDOCX(data []byte, maxPages int) (*ExtractedDocument, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("the DOCX archive is invalid: %w", err)
	}
	if len(zr.File) > maxZipEntries {
		return nil, errors.New("the DOCX has too many archive entries")
	}
	var total uint64
	var document *zip.File
	for _, f := range zr.File {
		switch {
		case strings.EqualFold(f.Name, "word/vbaProject.bin"):
			return nil, errors.New("macro-enabled documents are not supported")
		case strings.EqualFold(f.Name, "word/document.xml"):
			document = f
		}
		total += f.UncompressedSize64
	}
	if total > MaxZipUncompressed {
		return nil, fmt.Errorf("the expanded DOCX is larger than %d bytes", MaxZipUncompressed)
	}
	if document == nil {
		return nil, errors.New("the DOCX has no word/document.xml")
	}
	rc, err := document.Open()
	if err != nil {
		return nil, fmt.Errorf("could not open the DOCX body: %w", err)
	}
	defer rc.Close()
	body, err := io.ReadAll(io.LimitReader(rc, maxDocxTextBytes+1))
	if err != nil {
		return nil, fmt.Errorf("could not read the DOCX body: %w", err)
	}
	if len(body) > maxDocxTextBytes {
		return nil, errors.New("the DOCX body is too large")
	}
	blocks, err := parseDOCXBlocks(body)
	if err != nil {
		return nil, err
	}
	pages := (len(blocks) + 39) / 40
	if pages < 1 {
		pages = 1
	}
	if pages > maxPages {
		return nil, fmt.Errorf("the DOCX has %d pages; the limit is %d", pages, maxPages)
	}
	doc := analyseBlocks(blocks, pages, "docx")
	textPages := pagesFromBlocks(blocks)
	if len(textPages) == 0 {
		doc.Origin = OriginEmpty
		doc.EmptyReason = EmptyReasonNoText
		doc.Diagnostics = append(doc.Diagnostics, "text=0", "empty_reason=no_text")
		return doc, nil
	}
	segments, segSource := segmentTextDocument(textPages, doc.Sections)
	doc.Segments = segments
	doc.Diagnostics = append(doc.Diagnostics, fmt.Sprintf("segments=%d segments_source=%s", len(segments), segSource))

	topics, origin := extractDirectionA(textPages, segments, doc.Topics)
	doc.Topics = topics
	doc.Origin = origin
	if origin != "" {
		doc.Diagnostics = append(doc.Diagnostics, fmt.Sprintf("topics_source=%s topics=%d", origin, len(topics)))
	} else {
		doc.Diagnostics = append(doc.Diagnostics, "topics_source=none topics=0")
	}
	doc.Diagnostics = replaceTopicCount(doc.Diagnostics, len(doc.Topics))
	doc.Digest = BuildStructuralDigest(textPages, DigestMaxChars)
	return doc, nil
}

// joinPageText rebuilds one text block from pages, with the form feed the
// outline regexes and the legacy tests expect.
func joinPageText(pages []PageText) string {
	var b strings.Builder
	for i, page := range pages {
		if i > 0 {
			b.WriteString("\f\n")
		}
		b.WriteString(page.Text)
	}
	return b.String()
}

// pagesFromBlocks groups DOCX blocks by their page so the structural digest and
// the outline parser see the same shape a PDF produces.
func pagesFromBlocks(blocks []block) []PageText {
	byPage := map[int][]string{}
	order := []int{}
	for _, blk := range blocks {
		page := blk.page
		if page < 1 {
			page = 1
		}
		if _, ok := byPage[page]; !ok {
			order = append(order, page)
		}
		if blk.kind == blockTable {
			byPage[page] = append(byPage[page], strings.Join(blk.cells, " "))
			continue
		}
		byPage[page] = append(byPage[page], blk.text)
	}
	sort.Ints(order)
	out := make([]PageText, 0, len(order))
	for _, page := range order {
		out = append(out, PageText{Page: page, Text: strings.Join(byPage[page], "\n")})
	}
	return out
}

// ---- PDF blocks -----------------------------------------------------------

type pdfPiece struct {
	text          string
	x, y, w, font float64
}

func blocksFromPDFPieces(pieces []pdf.Text, page int) []block {
	clean := make([]pdfPiece, 0, len(pieces))
	for _, p := range pieces {
		// Keep whitespace pieces: many PDFs encode word boundaries as a
		// separate space glyph with no width. Trimming here would run the
		// words together.
		text := normaliseUnicodeRaw(p.S)
		if text == "" {
			continue
		}
		clean = append(clean, pdfPiece{text: text, x: p.X, y: p.Y, w: p.W, font: p.FontSize})
	}
	if len(clean) == 0 {
		return nil
	}
	fonts := make([]float64, 0, len(clean))
	for _, p := range clean {
		if p.font > 0 {
			fonts = append(fonts, p.font)
		}
	}
	body := median(fonts)
	if body <= 0 {
		body = 10
	}
	gutter, hasColumns := pdfGutter(clean)
	if !hasColumns {
		return pdfBlocksFromGroup(clean, page, body)
	}
	var full, left, right []pdfPiece
	for _, p := range clean {
		switch {
		case p.font >= body+2.5 && p.w > 0 && p.w >= 0.35*(maxPDFX(clean)-minPDFX(clean)):
			full = append(full, p)
		case p.x < gutter:
			left = append(left, p)
		default:
			right = append(right, p)
		}
	}
	out := pdfBlocksFromGroup(full, page, body)
	out = append(out, pdfBlocksFromGroup(left, page, body)...)
	out = append(out, pdfBlocksFromGroup(right, page, body)...)
	return out
}

func pdfGutter(pieces []pdfPiece) (float64, bool) {
	xs := make([]float64, 0, len(pieces))
	for _, p := range pieces {
		xs = append(xs, p.x)
	}
	sort.Float64s(xs)
	bestGap := 0.0
	bestAt := 0.0
	for i := 1; i < len(xs); i++ {
		gap := xs[i] - xs[i-1]
		if gap > bestGap {
			bestGap = gap
			bestAt = (xs[i] + xs[i-1]) / 2
		}
	}
	if bestGap < 40 {
		return 0, false
	}
	left, right := 0, 0
	leftRows, rightRows := map[int]bool{}, map[int]bool{}
	for _, p := range pieces {
		y := int(math.Round(p.y))
		if p.x < bestAt {
			left++
			leftRows[y] = true
		} else {
			right++
			rightRows[y] = true
		}
	}
	// A table also produces a wide gap between cells, but a table has only a
	// handful of rows on the right. A real two-column page has text on both
	// sides of the gutter on many distinct lines.
	if left < 5 || right < 5 || len(leftRows) < 5 || len(rightRows) < 5 {
		return 0, false
	}
	if maxPDFX(pieces)-minPDFX(pieces) < 260 {
		return 0, false
	}
	return bestAt, true
}

func minPDFX(pieces []pdfPiece) float64 {
	m := math.MaxFloat64
	for _, p := range pieces {
		if p.x < m {
			m = p.x
		}
	}
	if m == math.MaxFloat64 {
		return 0
	}
	return m
}

func maxPDFX(pieces []pdfPiece) float64 {
	m := 0.0
	for _, p := range pieces {
		if p.x+p.w > m {
			m = p.x + p.w
		}
	}
	return m
}

func pdfBlocksFromGroup(pieces []pdfPiece, page int, body float64) []block {
	if len(pieces) == 0 {
		return nil
	}
	sort.SliceStable(pieces, func(i, j int) bool {
		if math.Abs(pieces[i].y-pieces[j].y) > 2.2 {
			return pieces[i].y > pieces[j].y
		}
		return pieces[i].x < pieces[j].x
	})
	var out []block
	for i := 0; i < len(pieces); {
		line := []pdfPiece{pieces[i]}
		j := i + 1
		for j < len(pieces) && math.Abs(pieces[j].y-pieces[i].y) <= 2.2 {
			line = append(line, pieces[j])
			j++
		}
		i = j
		sort.SliceStable(line, func(a, b int) bool { return line[a].x < line[b].x })
		var cells []string
		var text strings.Builder
		var maxFont float64
		var lastRight, prevX float64
		for k, p := range line {
			if p.font > maxFont {
				maxFont = p.font
			}
			if k > 0 {
				gap := p.x - lastRight
				if gap > 24 {
					cells = append(cells, strings.TrimSpace(text.String()))
					text.Reset()
				} else {
					needsSpace := false
					if p.w > 0 {
						// A real width lets us distinguish a word space from
						// glyph advance.
						needsSpace = gap > 0.2*p.font
					} else if p.x-prevX > 1.2*p.font {
						// Some readers report zero width. The stream then
						// carries its own space glyphs, so only a jump wider
						// than a glyph advance is a word boundary.
						needsSpace = true
					}
					if needsSpace && text.Len() > 0 && !strings.HasSuffix(text.String(), " ") && !strings.HasPrefix(p.text, " ") {
						text.WriteString(" ")
					}
				}
			}
			// Some PDFs emit a zero-width newline glyph after most
			// characters. It is not a line break: the Y coordinate is
			// unchanged and the real line break comes from the grouped
			// row. Keeping it splits words into fragments such as
			// "Th e re".
			text.WriteString(strings.Map(func(r rune) rune {
				switch r {
				case '\n', '\r', '\t':
					return -1
				}
				return r
			}, p.text))
			lastRight = p.x + p.w
			prevX = p.x
		}
		if s := strings.TrimSpace(text.String()); s != "" {
			cells = append(cells, s)
		}
		if len(cells) == 0 {
			continue
		}
		src := fmt.Sprintf("page %d", page)
		if len(cells) > 1 {
			out = append(out, block{kind: blockTable, cells: cells, page: page, source: src, font: maxFont})
			continue
		}
		lineText := strings.TrimSpace(cells[0])
		kind := blockParagraph
		level := 0
		if maxFont >= body+5.5 && len(strings.Fields(lineText)) <= 12 {
			kind, level = blockHeading, 1
		} else if maxFont >= body+2.5 && len(strings.Fields(lineText)) <= 14 {
			kind, level = blockHeading, 2
		} else if isAllCapsHeading(lineText) && !isCourseCodeLine(lineText) {
			kind, level = blockHeading, 2
		} else if bulletMarker(lineText) != "" {
			kind = blockList
			level = 1 + int(math.Max(0, line[0].x-minPDFX(pieces))/30)
		}
		out = append(out, block{kind: kind, text: lineText, level: level, page: page, source: src, font: maxFont})
	}
	return out
}

func median(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	v := append([]float64(nil), values...)
	sort.Float64s(v)
	return v[len(v)/2]
}

func isAllCapsHeading(s string) bool {
	letters := 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			letters++
			if unicode.IsLower(r) {
				return false
			}
		}
	}
	return letters >= 3 && len(strings.Fields(s)) <= 9
}

// ---- DOCX blocks ----------------------------------------------------------

func parseDOCXBlocks(data []byte) ([]block, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	var out []block
	var current strings.Builder
	var cell strings.Builder
	var cells []string
	var style string
	var listLevel int
	var isList bool
	var inParagraph, inTable, inRow, inCell bool
	page := 1

	flushParagraph := func() {
		text := strings.TrimSpace(current.String())
		if text == "" {
			current.Reset()
			style, isList, listLevel = "", false, 0
			return
		}
		src := fmt.Sprintf("section %d", len(out)+1)
		level := headingLevel(style)
		kind := blockParagraph
		switch {
		case level > 0:
			kind = blockHeading
		case isList || bulletMarker(text) != "":
			kind = blockList
			if listLevel < 1 {
				listLevel = 1
			}
		}
		out = append(out, block{kind: kind, text: text, level: level, page: page, source: src})
		current.Reset()
		style, isList, listLevel = "", false, 0
	}

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("could not parse the DOCX body: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "p":
				inParagraph = true
				current.Reset()
				style, isList, listLevel = "", false, 0
			case "pStyle":
				for _, a := range t.Attr {
					if a.Name.Local == "val" {
						style = a.Value
					}
				}
			case "numPr":
				isList = true
			case "ilvl":
				for _, a := range t.Attr {
					if a.Name.Local == "val" {
						if n, err := strconv.Atoi(a.Value); err == nil {
							listLevel = n + 1
						}
					}
				}
			case "outlineLvl":
				for _, a := range t.Attr {
					if a.Name.Local == "val" {
						if n, err := strconv.Atoi(a.Value); err == nil {
							level := n + 1
							if level > 3 {
								level = 3
							}
							style = fmt.Sprintf("Heading%d", level)
						}
					}
				}
			case "tbl":
				inTable = true
			case "tr":
				inRow = true
				cells = nil
			case "tc":
				inCell = true
				cell.Reset()
			case "tab":
				if inParagraph {
					current.WriteString(" ")
				}
			case "br":
				if inParagraph {
					for _, a := range t.Attr {
						if a.Name.Local == "type" && a.Value == "page" {
							page++
						}
					}
					current.WriteString("\n")
				}
			}
		case xml.CharData:
			if inParagraph {
				current.Write(t)
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "p":
				if inParagraph {
					if inTable && inCell {
						if cell.Len() > 0 {
							cell.WriteString("\n")
						}
						cell.WriteString(strings.TrimSpace(current.String()))
						current.Reset()
					} else {
						flushParagraph()
					}
					inParagraph = false
				}
			case "tc":
				if inCell {
					cells = append(cells, strings.TrimSpace(cell.String()))
					cell.Reset()
					inCell = false
				}
			case "tr":
				if inRow {
					if len(cells) > 0 {
						out = append(out, block{kind: blockTable, cells: cells, page: page, source: fmt.Sprintf("section %d", len(out)+1)})
					}
					cells = nil
					inRow = false
				}
			case "tbl":
				inTable = false
			}
		}
	}
	if len(out) == 0 {
		return nil, errors.New("the DOCX contains no text")
	}
	return out, nil
}

func headingLevel(style string) int {
	s := strings.ToLower(strings.ReplaceAll(style, " ", ""))
	switch {
	case strings.Contains(s, "heading1") || s == "title":
		return 1
	case strings.Contains(s, "heading2") || s == "subtitle":
		return 2
	case strings.Contains(s, "heading3"):
		return 3
	default:
		return 0
	}
}

// ---- Analysis -------------------------------------------------------------

func analyseBlocks(blocks []block, pageCount int, source string) *ExtractedDocument {
	blocks = joinHyphenatedBlocks(blocks)
	blocks = filterRepeatedBlocks(blocks, pageCount)
	meta, titleIndex := extractMetaBlocks(blocks)
	topics := extractTopicsBlocks(blocks, titleIndex)
	sections := sectionsFromBlocks(blocks)
	doc := &ExtractedDocument{
		Meta:      meta,
		Topics:    topics,
		Sections:  sections,
		PageCount: pageCount,
	}
	doc.Diagnostics = []string{
		fmt.Sprintf("format=%s", source),
		fmt.Sprintf("pages=%d", pageCount),
		fmt.Sprintf("blocks=%d", len(blocks)),
		fmt.Sprintf("topics=%d", len(topics)),
	}
	if len(meta.Objectives) == 0 {
		doc.Warnings = append(doc.Warnings, "no explicit learning outcomes were found")
	}
	if len(meta.AssessmentItems) == 0 {
		doc.Warnings = append(doc.Warnings, "no structured assessment table was found")
	}
	return doc
}

// joinHyphenatedBlocks repairs a word split across two PDF lines with a
// trailing hyphen. Only a paragraph that continues with a lowercase word is
// joined: "well-known" at the end of a line is not a broken word.
func joinHyphenatedBlocks(blocks []block) []block {
	out := make([]block, 0, len(blocks))
	for _, b := range blocks {
		if len(out) > 0 {
			prev := &out[len(out)-1]
			if prev.kind == blockParagraph && b.kind == blockParagraph && prev.page == b.page &&
				strings.HasSuffix(prev.text, "-") && !strings.HasSuffix(prev.text, "--") &&
				len(prev.text) > 1 && startsWithLower(b.text) {
				prev.text = strings.TrimSuffix(prev.text, "-") + b.text
				continue
			}
		}
		out = append(out, b)
	}
	return out
}

func startsWithLower(s string) bool {
	for _, r := range s {
		return unicode.IsLower(r)
	}
	return false
}

func filterRepeatedBlocks(blocks []block, pages int) []block {
	if pages < 2 {
		return blocks
	}
	count := map[string]int{}
	for _, b := range blocks {
		if b.kind == blockTable || b.text == "" {
			continue
		}
		key := strings.ToLower(strings.Join(strings.Fields(b.text), " "))
		if len(key) <= 100 {
			count[key]++
		}
	}
	out := make([]block, 0, len(blocks))
	for _, b := range blocks {
		key := strings.ToLower(strings.Join(strings.Fields(b.text), " "))
		if b.kind != blockTable && count[key] >= 2 && looksLikeHeaderFooter(b.text) {
			continue
		}
		out = append(out, b)
	}
	return out
}

func looksLikeHeaderFooter(s string) bool {
	low := strings.ToLower(s)
	return containsAny(low, "©", "copyright", "all rights reserved", "proud member", "opencourseware", "page ", "http://", "https://", "www.", "for information about citing", "11/28/26", "8:08 am")
}

func sectionsFromBlocks(blocks []block) []Section {
	out := make([]Section, 0, len(blocks))
	for _, b := range blocks {
		text := b.text
		if b.kind == blockTable {
			text = strings.Join(b.cells, " | ")
		}
		s := Section{Level: b.level, Page: b.page, Text: text}
		if b.kind == blockHeading {
			s.Heading = b.text
		}
		out = append(out, s)
	}
	return out
}

var (
	courseCodeRE = regexp.MustCompile(`\b(?:\d{1,2}\.\d{2,3}[A-Z]?|[A-Z]{2,6}[- ]?\d{1,4}[A-Z]?)\b`)
	semesterRE   = regexp.MustCompile(`(?i)\b(fall|spring|summer|winter|autumn|iap)\s+(?:session\s+)?(20\d{2})\b`)
	dateRE       = regexp.MustCompile(`(?i)\b(january|february|march|april|may|june|july|august|september|october|november|december)\s+\d{1,2}(?:st|nd|rd|th)?(?:,?\s+20\d{2})?|\b\d{4}-\d{2}-\d{2}\b|\b\d{1,2}/\d{1,2}/20\d{2}\b`)
	weekRE       = regexp.MustCompile(`(?i)^(week|lecture|class|session)\s*(\d+)\s*[:.\-–]\s*(.+)$`)
	datePrefixRE = regexp.MustCompile(`(?i)^((?:jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)[a-z]*\.?\s+\d{1,2}(?:st|nd|rd|th)?(?:,?\s+20\d{2})?)\s*[:.\-–]\s*(.+)$`)
	weightRE     = regexp.MustCompile(`\b(\d{1,3}(?:\.\d+)?)\s*%`)
)

func extractMetaBlocks(blocks []block) (CourseMeta, int) {
	meta := CourseMeta{
		Institution: Field{Status: StatusMissing},
		Department:  Field{Status: StatusMissing},
		CourseCode:  Field{Status: StatusMissing},
		Title:       Field{Status: StatusMissing},
		Instructor:  Field{Status: StatusMissing},
		Description: Field{Status: StatusMissing},
		Semester:    Field{Status: StatusMissing},
		ExamDate:    Field{Status: StatusMissing},
	}
	titleIndex := -1
	for i, b := range blocks {
		low := strings.ToLower(b.text)
		if b.kind == blockTable {
			if len(b.cells) > 0 {
				low = strings.ToLower(strings.Join(b.cells, " "))
			}
		}
		if meta.Institution.Status == StatusMissing && len(b.text) < 140 && (strings.Contains(low, "university") || strings.Contains(low, "college") || strings.Contains(low, "institute")) && !looksLikeHeaderFooter(b.text) {
			meta.Institution = Field{Value: cleanField(b.text), Status: StatusExplicit, Source: b.source}
		}
		if meta.Department.Status == StatusMissing && strings.Contains(low, "department of") {
			meta.Department = Field{Value: cleanField(b.text), Status: StatusExplicit, Source: b.source}
		}
		if meta.CourseCode.Status == StatusMissing {
			if code := courseCodeRE.FindString(b.text); code != "" && !strings.Contains(code, ".") == false || code != "" {
				if !isLikelyNoiseCode(code) {
					meta.CourseCode = Field{Value: code, Status: StatusExplicit, Source: b.source}
				}
			}
		}
		if meta.Semester.Status == StatusMissing {
			if m := semesterRE.FindStringSubmatch(b.text); m != nil {
				term := strings.Title(strings.ToLower(m[1]))
				meta.Semester = Field{Value: term + " " + m[2], Status: StatusExplicit, Source: b.source}
			}
		}
		if meta.Instructor.Status == StatusMissing {
			if strings.Contains(low, "instructor") || strings.Contains(low, "professor") || strings.Contains(low, "lecturer") {
				if after := afterColon(b.text); after != "" && !strings.Contains(after, "@") {
					meta.Instructor = Field{Value: cleanField(after), Status: StatusExplicit, Source: b.source}
				} else if i+1 < len(blocks) && !strings.Contains(blocks[i+1].text, "@") && len(blocks[i+1].text) < 80 {
					meta.Instructor = Field{Value: cleanField(blocks[i+1].text), Status: StatusExplicit, Source: blocks[i+1].source}
				}
			}
		}
	}
	meta.Title, titleIndex = titleFromBlocks(blocks)
	meta.Description = descriptionFromBlocks(blocks, titleIndex)
	meta.Objectives = fieldsFromSection(blocks, []string{"learning outcome", "learning objective", "course objective", "objectives", "goals", "upon successful completion"})
	meta.Prerequisites = fieldsFromSection(blocks, []string{"prerequisite", "required background", "preparation"})
	meta.Assessment, meta.AssessmentItems = assessmentFromBlocks(blocks)
	meta.Textbooks = fieldsFromSection(blocks, []string{"textbook", "required text", "recommended text", "reading list"})
	meta.References = fieldsFromSection(blocks, []string{"reference", "bibliography"})
	meta.Schedule = scheduleFromBlocks(blocks)
	for _, item := range meta.AssessmentItems {
		if strings.Contains(strings.ToLower(item.Name), "final") && item.Date != "" {
			meta.ExamDate = Field{Value: item.Date, Status: StatusExplicit, Source: item.Source}
			break
		}
	}
	if meta.ExamDate.Status == StatusMissing {
		for _, item := range meta.AssessmentItems {
			if containsAny(strings.ToLower(item.Name), "exam") && item.Date != "" {
				meta.ExamDate = Field{Value: item.Date, Status: StatusExplicit, Source: item.Source}
				break
			}
		}
	}
	if meta.ExamDate.Status == StatusMissing {
		for _, b := range blocks {
			low := strings.ToLower(b.text)
			if containsAny(low, "final exam", "exam date", "final examination", "midterm exam") {
				if d := dateRE.FindString(b.text); d != "" {
					meta.ExamDate = Field{Value: normaliseDate(d), Status: StatusExplicit, Source: b.source}
					break
				}
			}
		}
	}
	if meta.DailyMinutes == 0 {
		meta.DailyMinutes = 30
	}
	return meta, titleIndex
}

func isLikelyNoiseCode(code string) bool {
	if code == "" {
		return true
	}
	if strings.Contains(code, ".") {
		return false
	}
	if _, err := strconv.Atoi(strings.TrimRight(code, "ABCDEFGHIJKLMNOPQRSTUVWXYZ")); err == nil {
		return true
	}
	return false
}

func titleFromBlocks(blocks []block) (Field, int) {
	for i, b := range blocks {
		if strings.Contains(strings.ToLower(b.text), "course title") {
			if after := afterColon(b.text); after != "" {
				return Field{Value: cleanField(after), Status: StatusExplicit, Source: b.source}, i
			}
			if i+1 < len(blocks) {
				return Field{Value: cleanField(blocks[i+1].text), Status: StatusExplicit, Source: blocks[i+1].source}, i + 1
			}
		}
	}
	best := -1
	bestFont := 0.0
	for i, b := range blocks {
		if i > 20 {
			break
		}
		if b.kind != blockHeading || isAdministrativeHeading(b.text) || isContainerHeading(b.text) {
			continue
		}
		if b.font > bestFont || (best < 0 && b.level == 1) {
			best, bestFont = i, b.font
		}
	}
	if best >= 0 {
		return Field{Value: cleanField(blocks[best].text), Status: StatusInferred, Source: blocks[best].source}, best
	}
	for i, b := range blocks {
		if i > 10 {
			break
		}
		if b.kind == blockParagraph && len(b.text) > 8 && len(b.text) < 120 && !isAdministrativeHeading(b.text) && !looksLikeSentence(b.text) {
			return Field{Value: cleanField(b.text), Status: StatusInferred, Source: b.source}, i
		}
	}
	return Field{Status: StatusMissing}, -1
}

func descriptionFromBlocks(blocks []block, titleIndex int) Field {
	for i, b := range blocks {
		low := strings.ToLower(b.text)
		if strings.Contains(low, "course description") || low == "description" || low == "course overview" || low == "overview" {
			var parts []string
			for j := i + 1; j < len(blocks); j++ {
				if blocks[j].kind == blockHeading {
					break
				}
				if blocks[j].kind == blockTable {
					continue
				}
				if s := strings.TrimSpace(blocks[j].text); s != "" && !isNoiseTopic(s) {
					parts = append(parts, s)
				}
				if len(parts) >= 3 {
					break
				}
			}
			if len(parts) > 0 {
				return Field{Value: strings.Join(parts, " "), Status: StatusExplicit, Source: b.source}
			}
		}
	}
	for i := titleIndex + 1; i >= 0 && i < len(blocks); i++ {
		if blocks[i].kind != blockParagraph || isNoiseTopic(blocks[i].text) || isAdministrativeHeading(blocks[i].text) {
			continue
		}
		if len(blocks[i].text) >= 60 && looksLikeSentence(blocks[i].text) {
			return Field{Value: cleanField(blocks[i].text), Status: StatusInferred, Source: blocks[i].source}
		}
	}
	return Field{Status: StatusMissing}
}

func fieldsFromSection(blocks []block, headings []string) []Field {
	var out []Field
	in := false
	for _, b := range blocks {
		low := strings.ToLower(b.text)
		if b.kind == blockHeading && containsAny(low, headings...) && len(b.text) < 120 {
			in = true
			if after := afterColon(b.text); after != "" && !isNoiseTopic(after) {
				out = append(out, Field{Value: cleanField(after), Status: StatusExplicit, Source: b.source})
			}
			continue
		}
		if !in {
			continue
		}
		if b.kind == blockHeading {
			break
		}
		if b.kind == blockTable {
			for _, row := range b.cells {
				if !isNoiseTopic(row) {
					out = append(out, Field{Value: cleanField(row), Status: StatusExplicit, Source: b.source})
				}
			}
			continue
		}
		if b.kind == blockList || b.kind == blockParagraph {
			if s := cleanField(strings.TrimPrefix(strings.TrimPrefix(b.text, "- "), "* ")); s != "" && !isNoiseTopic(s) {
				out = append(out, Field{Value: s, Status: StatusExplicit, Source: b.source})
			}
		}
		if len(out) >= 20 {
			break
		}
	}
	return out
}

func assessmentFromBlocks(blocks []block) ([]Field, []AssessmentItem) {
	var fields []Field
	var items []AssessmentItem
	for _, b := range blocks {
		if b.kind == blockTable {
			header := map[string]int{}
			for i, c := range b.cells {
				low := strings.ToLower(c)
				switch {
				case containsAny(low, "assessment", "component", "item", "task"):
					header["name"] = i
				case containsAny(low, "weight", "percent", "%"):
					header["weight"] = i
				case containsAny(low, "date", "due", "deadline"):
					header["date"] = i
				}
			}
			if isGradeScaleRow(b.cells) {
				continue
			}
			if len(header) >= 2 || weightRE.MatchString(strings.Join(b.cells, " ")) {
				name := ""
				if i, ok := header["name"]; ok && i < len(b.cells) {
					name = strings.TrimSpace(b.cells[i])
				}
				if name == "" {
					for _, c := range b.cells {
						if !weightRE.MatchString(c) && dateRE.FindString(c) == "" && len(c) > 2 {
							name = strings.TrimSpace(c)
							break
						}
					}
				}
				weight := ""
				if m := weightRE.FindString(strings.Join(b.cells, " ")); m != "" {
					weight = m
				}
				date := ""
				for _, c := range b.cells {
					if d := dateRE.FindString(c); d != "" {
						date = normaliseDate(d)
						break
					}
				}
				if name != "" && (weight != "" || date != "") {
					items = append(items, AssessmentItem{Name: name, Weight: weight, Date: date, Status: StatusExplicit, Source: b.source})
					fields = append(fields, Field{Value: strings.Join(b.cells, " | "), Status: StatusExplicit, Source: b.source})
				}
			}
			continue
		}
		low := strings.ToLower(b.text)
		if containsAny(low, "assessment", "grading", "evaluation", "final exam", "midterm", "quiz", "homework", "problem set") {
			if weightRE.MatchString(b.text) || dateRE.MatchString(b.text) {
				name := strings.TrimSpace(strings.TrimSuffix(b.text, weightRE.FindString(b.text)))
				date := ""
				if d := dateRE.FindString(b.text); d != "" {
					date = normaliseDate(d)
				}
				items = append(items, AssessmentItem{Name: name, Weight: weightRE.FindString(b.text), Date: date, Status: StatusExplicit, Source: b.source})
				fields = append(fields, Field{Value: b.text, Status: StatusExplicit, Source: b.source})
			}
		}
	}
	return fields, items
}

func scheduleFromBlocks(blocks []block) []ScheduleItem {
	var out []ScheduleItem
	// A table is emitted as one block per row, so the header columns must
	// persist across the rows that follow. A schedule table needs an explicit
	// week or date column; otherwise a staff or assessment table with a
	// "topic" header would be read as a timetable. Any non-table block ends
	// the table so a later unrelated table cannot inherit its columns.
	weekCol, topicCol, dateCol := -1, -1, -1
	tableActive := false
	for _, b := range blocks {
		if b.kind == blockTable {
			w, t, d := -1, -1, -1
			for i, c := range b.cells {
				low := strings.ToLower(c)
				switch {
				case containsAny(low, "week", "session", "lecture", "class"):
					w = i
				case containsAny(low, "topic", "content", "subject", "theme"):
					t = i
				case containsAny(low, "date", "day"):
					d = i
				}
			}
			if t >= 0 && (w >= 0 || d >= 0) {
				weekCol, topicCol, dateCol = w, t, d
				tableActive = true
				continue
			}
			if !tableActive || topicCol < 0 || topicCol >= len(b.cells) {
				continue
			}
			topic := strings.TrimSpace(b.cells[topicCol])
			week := ""
			if weekCol >= 0 && weekCol < len(b.cells) {
				week = strings.TrimSpace(b.cells[weekCol])
			}
			date := ""
			if dateCol >= 0 && dateCol < len(b.cells) {
				date = normaliseDate(strings.TrimSpace(b.cells[dateCol]))
			}
			if topic != "" && !isNoiseTopic(topic) {
				out = append(out, ScheduleItem{Week: week, Topic: cleanTopicName(topic), Date: date, Source: b.source})
			}
			continue
		}
		weekCol, topicCol, dateCol = -1, -1, -1
		tableActive = false
		if s, ok := parseScheduleLine(b.text, b.source); ok {
			out = append(out, s)
		}
	}
	return out
}

func parseScheduleLine(text, source string) (ScheduleItem, bool) {
	if m := weekRE.FindStringSubmatch(strings.TrimSpace(text)); m != nil {
		topic := cleanTopicName(m[3])
		if topic != "" && !isNoiseTopic(topic) {
			return ScheduleItem{Week: m[1] + " " + m[2], Topic: topic, Source: source}, true
		}
	}
	if m := datePrefixRE.FindStringSubmatch(strings.TrimSpace(text)); m != nil {
		topic := cleanTopicName(m[2])
		if topic != "" && !isNoiseTopic(topic) {
			return ScheduleItem{Date: normaliseDate(m[1]), Topic: topic, Source: source}, true
		}
	}
	return ScheduleItem{}, false
}

func extractTopicsBlocks(blocks []block, titleIndex int) []ExtractedTopic {
	seen := map[string]bool{}
	var topics []ExtractedTopic
	headingStack := map[int]string{}
	sectionKind := "topics"
	inTopicSection := false
	add := func(name, parent, src string, level int) {
		name = cleanTopicName(name)
		if name == "" || len(name) < 3 || len(name) > 160 || isNoiseTopic(name) {
			return
		}
		key := strings.ToLower(strings.Join(strings.Fields(name), " "))
		if seen[key] {
			return
		}
		seen[key] = true
		topics = append(topics, ExtractedTopic{ID: fmt.Sprintf("t%d", len(topics)+1), Name: name, Parent: parent, Level: level, SourceLocation: src})
	}
	for i, b := range blocks {
		if b.kind == blockHeading {
			heading := cleanTopicName(b.text)
			low := strings.ToLower(heading)
			switch {
			case isObjectivesHeading(low):
				sectionKind = "objectives"
				inTopicSection = false
			case isAssessmentHeading(low):
				sectionKind = "assessment"
				inTopicSection = false
			case isScheduleHeading(low):
				// A schedule is a container, not an administrative section.
				// Its table rows carry the topics for each week.
				sectionKind = "topics"
				inTopicSection = true
				headingStack = map[int]string{}
			case isAdminSectionHeading(low):
				sectionKind = "admin"
				inTopicSection = false
			case isContainerHeading(low):
				sectionKind = "topics"
				inTopicSection = true
				headingStack = map[int]string{}
			default:
				sectionKind = "topics"
				inTopicSection = true
				if i != titleIndex {
					parent := nearestParent(headingStack, b.level)
					add(heading, parent, b.source, b.level)
					if b.level > 0 {
						headingStack[b.level] = heading
					}
				}
			}
			continue
		}
		if b.kind == blockTable {
			if sectionKind == "assessment" || isTableHeaderRow(b.cells) {
				continue
			}
			// A table under topics or schedule can carry one topic per row.
			if inTopicSection || sectionKind == "topics" {
				for _, row := range b.cells {
					if s, ok := parseScheduleLine(row, b.source); ok {
						add(s.Topic, "", b.source, 1)
					} else if !isNoiseTopic(row) && len(row) < 120 {
						add(row, "", b.source, 1)
					}
				}
			}
			continue
		}
		if !inTopicSection || sectionKind == "objectives" || sectionKind == "assessment" || sectionKind == "admin" {
			continue
		}
		text := b.text
		if b.kind == blockParagraph && !strings.Contains(strings.ToLower(text), "week") && !strings.Contains(strings.ToLower(text), "lecture") && bulletMarker(text) == "" {
			// Paragraphs are descriptions unless they are a schedule entry.
			continue
		}
		if s, ok := parseScheduleLine(text, b.source); ok {
			add(s.Topic, "", b.source, 1)
			continue
		}
		parent := nearestParent(headingStack, 3)
		add(strings.TrimSpace(text), parent, b.source, b.level)
	}
	if len(topics) == 0 {
		for i, b := range blocks {
			if i == titleIndex || b.kind == blockTable {
				continue
			}
			if b.kind == blockHeading && !isAdministrativeHeading(b.text) && !isContainerHeading(b.text) {
				add(b.text, "", b.source, b.level)
			}
			if b.kind == blockList {
				add(b.text, "", b.source, 1)
			}
		}
	}
	if len(topics) > maxTopics {
		topics = topics[:maxTopics]
	}
	return topics
}

func nearestParent(stack map[int]string, level int) string {
	if level <= 0 {
		return ""
	}
	for l := level - 1; l >= 1; l-- {
		if p := stack[l]; p != "" {
			return p
		}
	}
	return ""
}

func isObjectivesHeading(low string) bool {
	return containsAny(low, "learning outcome", "learning objective", "course objective", "objectives", "goals", "upon successful completion")
}

func isAssessmentHeading(low string) bool {
	return containsAny(low, "assessment", "grading", "evaluation", "marks", "weights")
}

func isScheduleHeading(low string) bool {
	return containsAny(low, "schedule", "calendar", "timetable", "weekly plan", "course plan")
}

func isAdminSectionHeading(low string) bool {
	return containsAny(low, "instructor", "office hour", "contact", "attendance", "policy", "plagiarism", "academic integrity", "disability", "accommodation", "schedule", "calendar", "textbook", "reading", "reference", "bibliography", "prerequisite", "description", "overview", "course meeting", "credit")
}

func isContainerHeading(low string) bool {
	return containsAny(low, "topics", "course content", "syllabus", "course outline", "outline", "course schedule", "weekly schedule", "schedule", "calendar", "course description", "description", "course overview", "overview", "learning outcome", "learning objective", "objectives", "assessment", "grading", "textbook", "reading", "reference", "bibliography", "prerequisite", "instructor", "office hour", "course meeting", "course information")
}

func isAdministrativeHeading(s string) bool {
	low := strings.ToLower(strings.TrimSpace(s))
	return isAdminSectionHeading(low) || isContainerHeading(low) || containsAny(low, "university", "college", "department", "course title", "course code", "semester", "syllabus")
}

var gradeLetterRE = regexp.MustCompile(`^[A-Fa-f][+-]?$`)
var gradeScaleRE = regexp.MustCompile(`^\d{1,3}(?:\.\d+)?\s*-\s*\d{1,3}(?:\.\d+)?\s*%$`)

// isGradeScaleRow keeps a letter-grade table out of the assessment model. A
// grade scale is not an assessment component, and a row such as
// "A | 88.0 - 100%" would otherwise look like a weighted item.
func isGradeScaleRow(cells []string) bool {
	if len(cells) == 0 {
		return false
	}
	if gradeLetterRE.MatchString(strings.TrimSpace(cells[0])) {
		return true
	}
	for _, c := range cells {
		if gradeScaleRE.MatchString(strings.TrimSpace(c)) {
			return true
		}
	}
	return false
}

// isTableHeaderRow recognises the label row of a schedule or assessment table
// so the labels do not become topics.
func isTableHeaderRow(cells []string) bool {
	hits := 0
	for _, c := range cells {
		switch strings.ToLower(strings.TrimSpace(c)) {
		case "week", "topic", "topics", "date", "due", "deadline", "component", "weight", "assessment", "item", "subject", "content", "reading", "assignment", "points":
			hits++
		}
	}
	return hits >= 2
}

// isCourseCodeLine recognises a standalone course code such as "MATH 350" or
// "18.06". An all-caps code looks like a heading but is metadata.
func isCourseCodeLine(s string) bool {
	s = strings.TrimSpace(s)
	code := courseCodeRE.FindString(s)
	if code == "" {
		return false
	}
	rest := strings.TrimSpace(strings.Replace(s, code, "", 1))
	rest = strings.Trim(rest, ":-. ")
	return rest == "" || strings.EqualFold(rest, "course")
}

func isNoiseTopic(s string) bool {
	s = strings.TrimSpace(s)
	low := strings.ToLower(s)
	if len(s) < 3 || len(s) > 180 {
		return true
	}
	if !strings.ContainsFunc(s, func(r rune) bool { return unicode.IsLetter(r) }) {
		return true
	}
	switch low {
	case "study", "cds", "marks", "course", "contents", "unit", "module",
		"foreword", "overview", "synopsis", "preface", "acknowledgements", "acknowledgment",
		"editorial", "index", "appendix", "appendices", "term", "courses":
		return true
	}
	if pageFurnitureRE.MatchString(s) || moduleLevelRE.MatchString(s) {
		return true
	}
	if containsAny(low,
		"isbn", "doi", "http", "www.", "@", "©", "copyright", "all rights reserved",
		"proud member", "opencourseware", "for information about citing", "publisher", "press",
		"office hour", "room ", "building", "campus", "email", "phone", "fax",
		"instructor", "professor", "lecturer", "teaching assistant", "ta ",
		"course meeting", "meeting times", "credit", "prerequisite", "corequisite",
		"grading", "assessment", "evaluation", "rubric", "weight", "percentage",
		"homework", "problem set", "assignment", "quiz", "midterm", "final exam",
		"attendance", "participation", "policy", "plagiarism", "academic integrity",
		"disability", "accommodation", "textbook", "reading list", "reference", "bibliography",
		"matlab", "python", "software", "calculator", "latex", "activities", "percentages",
		"how to succeed", "collaboration", "course description", "learning outcome",
		"learning objective", "course objective", "course content", "course outline",
		"table of contents", "syllabus", "schedule", "calendar", "course title",
		"course code", "university", "college", "department", "semester",
		"school of", "course guide", "course developer", "course writer", "content editor",
		"course coordinator", "programme coordinator", "study units", "assignment file",
		"national open university", "headquarters", "lagos", "nigeria", "dr.", "prof.",
	) {
		return true
	}
	if regexp.MustCompile(`^\d+$`).MatchString(s) || regexp.MustCompile(`^\d{1,2}/\d{1,2}/\d{2,4}$`).MatchString(s) {
		return true
	}
	if regexp.MustCompile(`^\d{1,2}:\d{2}`).MatchString(s) || regexp.MustCompile(`^[a-f][+-]?\s*\d`).MatchString(low) {
		return true
	}
	if regexp.MustCompile(`^\d{1,3}(?:\.\d+)?\s*%$`).MatchString(s) {
		return true
	}
	if dateRE.FindString(s) == s || monthDateOnly.MatchString(s) || timestampRE.MatchString(s) {
		return true
	}
	return false
}

// titleLikeTopics keeps the fallback topics that read as headings. It exists
// because the glyph-level reader emits one topic per printed line, which on a
// syllabus produces staff names, prose and page numbers alongside the real
// headings.
func titleLikeTopics(topics []ExtractedTopic) []ExtractedTopic {
	kept := topics[:0]
	for _, t := range topics {
		name := strings.TrimSpace(t.Name)
		if !looksLikeTitle(name) {
			continue
		}
		t.Name = name
		kept = append(kept, t)
	}
	return kept
}

var titlePunctuationRE = regexp.MustCompile(`[.;:!?]$`)

// maxLineTopics is the point where the fallback stops believing it has found a
// structure. A real outline names tens of sections; a document whose every
// line looks like a heading is a timetable, a handbook or a catalogue, and
// mapping it would invent a course that does not exist.
const maxLineTopics = 60

// fontArtefactRunes are the tail characters a broken font map leaves behind,
// such as the ohm sign that ends almost every Cambridge timetable line.
func fontArtefactTail(s string) bool {
	runes := []rune(s)
	last := runes[len(runes)-1]
	switch last {
	case '\u03A9', '\u2126', '\u00AE', '\u00A9', '\u2122', '\uFFFD':
		return true
	}
	return last >= '\uFB00' && last <= '\uFB06'
}

func looksLikeTitle(s string) bool {
	if len(s) < 3 || len(s) > 80 || titlePunctuationRE.MatchString(s) || strings.HasSuffix(s, ",") || strings.HasSuffix(s, "-") {
		return false
	}
	if fontArtefactTail(s) {
		return false
	}
	words := strings.Fields(s)
	if len(words) > 9 {
		return false
	}
	first := []rune(words[0])[0]
	if !unicode.IsUpper(first) && !unicode.IsDigit(first) {
		return false
	}
	// A heading is not a sentence: too many lowercase function words means the
	// line is prose that happened to start with a capital.
	lower := 0
	for _, w := range words {
		if w == "the" || w == "and" || w == "you" || w == "we" || w == "is" || w == "are" || w == "will" || w == "this" || w == "that" {
			lower++
		}
	}
	return lower <= 1
}

var pageFurnitureRE = regexp.MustCompile(`(?i)^page\s+\d+\s*(?:of\s+\d+)?$`)
var moduleLevelRE = regexp.MustCompile(`(?i)^module\s+level\b`)

var monthDateOnly = regexp.MustCompile(`(?i)^(january|february|march|april|may|june|july|august|september|october|november|december)\s+\d{1,2}(?:st|nd|rd|th)?(?:,?\s+20\d{2})?$`)
var timestampRE = regexp.MustCompile(`(?i)^\d{1,2}/\d{1,2}/\d{2},\s+\d{1,2}:\d{2}\s*(am|pm)$`)

func cleanTopicName(s string) string {
	s = normaliseUnicode(strings.TrimSpace(s))
	s = strings.Trim(s, "-*•· \t")
	s = strings.TrimSuffix(strings.TrimSpace(s), ":")
	s = strings.TrimSpace(s)
	// Strip common syllabus prefixes while keeping the mathematical topic.
	for _, re := range []*regexp.Regexp{
		regexp.MustCompile(`(?i)^(week|lecture|class|session|unit|topic|chapter|part)\s*\d+\s*[:.\-–]\s*`),
		regexp.MustCompile(`(?i)^(week|lecture|class|session|unit|topic|chapter|part)\s+\d+\s+`),
		regexp.MustCompile(`^\d+(\.\d+)*[.)]?\s+`),
		regexp.MustCompile(`^\(\d+\)\s*`),
	} {
		s = re.ReplaceAllString(s, "")
	}
	// Drop a table-of-contents page number and its dot leaders.
	s = regexp.MustCompile(`\s*(?:\.\s*){2,}\d{1,3}\s*$`).ReplaceAllString(s, "")
	s = strings.TrimSpace(strings.Trim(s, "-–—:."))
	s = softHyphenRE.ReplaceAllString(s, "$1$2")
	s = ordinalRE.ReplaceAllString(s, "$1$2")
	return strings.Join(strings.Fields(s), " ")
}

var (
	softHyphenRE = regexp.MustCompile(`\b([A-Za-z]{3,})-([A-Za-z]{1,4})\b`)
	ordinalRE    = regexp.MustCompile(`\b(\d{1,2})\s+(st|nd|rd|th)\b`)
)

func cleanField(s string) string {
	s = normaliseUnicode(strings.TrimSpace(s))
	s = strings.Trim(s, "{}-–—:;, \t")
	s = softHyphenRE.ReplaceAllString(s, "$1$2")
	s = ordinalRE.ReplaceAllString(s, "$1$2")
	return strings.Join(strings.Fields(s), " ")
}

func looksLikeSentence(s string) bool {
	return strings.Contains(s, ". ") || strings.HasSuffix(s, ".")
}

func normaliseUnicode(s string) string {
	return strings.TrimSpace(normaliseUnicodeRaw(s))
}

// normaliseUnicodeRaw folds typographic variants but keeps surrounding
// whitespace. PDF pieces use it because a space glyph is meaningful.
func normaliseUnicodeRaw(s string) string {
	replacer := strings.NewReplacer(
		"ﬁ", "fi", "ﬂ", "fl", "ﬀ", "ff", "ﬃ", "ffi", "ﬄ", "ffl",
		"\u00a0", " ", "\u2010", "-", "\u2011", "-", "\u2012", "-", "\u2013", "-", "\u2014", "-",
		"\u2212", "-", "“", "\"", "”", "\"", "‘", "'", "’", "'",
	)
	return replacer.Replace(s)
}

func afterColon(s string) string {
	parts := strings.SplitN(s, ":", 2)
	if len(parts) != 2 {
		return ""
	}
	return strings.TrimSpace(parts[1])
}

func bulletMarker(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "- ") || strings.HasPrefix(s, "* ") || strings.HasPrefix(s, "• ") || strings.HasPrefix(s, "· ") || strings.HasPrefix(s, "– ") {
		return s[:2]
	}
	if len(s) > 3 {
		i := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i > 0 && i < len(s)-1 && (s[i] == '.' || s[i] == ')') && s[i+1] == ' ' {
			return s[:i+2]
		}
	}
	return ""
}

func containsAny(s string, needles ...string) bool {
	for _, n := range needles {
		if strings.Contains(s, n) {
			return true
		}
	}
	return false
}

func normaliseDate(s string) string {
	s = strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(s, "st"), "nd"), "rd"), "th"))
	for _, layout := range []string{"January 2, 2006", "Jan 2, 2006", "January 2 2006", "2 January 2006", "2006-01-02", "1/2/2006"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Format("2006-01-02")
		}
	}
	return s
}
