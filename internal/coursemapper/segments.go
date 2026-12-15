package coursemapper

import (
	"bytes"
	"context"
	"encoding/xml"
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

	"github.com/ledongthuc/pdf"
)

// Stage 2: Segmentation.
//
// Segmentation splits a document into contiguous {Heading, Level, Page, EndPage, Text}
// segments. It tries sources from highest structural confidence to lowest and
// stops at the first source yielding at least three segments:
//
//   1. PDF bookmarks (/Outlines in pure Go, or mutool outline if installed)
//   2. PDF heading geometry (pdftotext -bbox, font height >= 1.15 * body median)
//   3. Contents block (parseOutlinePages with printed page ranges)
//   4. Heading-shaped lines anywhere (including nested Paper / Unit blocks)
//   5. Whole document (always available)

var (
	paperLevel1RE      = regexp.MustCompile(`(?i)^(?:paper\s+[a-z0-9]+|part\s+[ivxlcdm0-9]+|module\s+\d+|unit\s+\d+|chapter\s+\d+|section\s+\d+)\b`)
	numberedTitleRE    = regexp.MustCompile(`^(?:(?:\d{1,2}(?:\.\d{1,2}){0,2}|[A-Z]\d?)[.)]?\s+|(?:Unit|Module|Chapter|Week|Lecture|Paper|Part|Section)\s+[A-Za-z0-9]+[:.\s-]*)`)
	contentsPageNumRE  = regexp.MustCompile(`(?:\.{2,}|\s{2,})(\d{1,4})\s*$`)
	romanOrNumPrefixRE = regexp.MustCompile(`^(?:\d{1,2}(?:\.\d{1,2}){0,2}[.)]?|[IVXLCDM]+[.)])\s+`)
)

// segmentPDF runs Stage 2 for PDF documents and returns segments plus the
// winning segment source name.
func segmentPDF(data []byte, reader *pdf.Reader, pages []PageText) ([]Segment, string) {
	if len(pages) == 0 {
		return nil, "none"
	}
	cleanPages := stripRepeatedMarginLines(pages)

	// R2.1: PDF bookmarks (/Outlines).
	if segs := extractPDFBookmarkSegments(reader, cleanPages); len(segs) >= 3 {
		return segs, "bookmarks"
	}
	if segs := extractMutoolBookmarkSegments(data, cleanPages); len(segs) >= 3 {
		return segs, "bookmarks"
	}

	// R2.2: Heading geometry via pdftotext -bbox.
	if segs := extractPDFGeometrySegments(data, cleanPages); len(segs) >= 3 {
		return segs, "geometry"
	}

	// R2.3: Contents block with page ranges.
	if segs := segmentsFromOutline(cleanPages); len(segs) >= 3 {
		return segs, "outline"
	}

	// R2.4: Heading-shaped lines anywhere (nested Paper/Unit blocks supported).
	if segs := segmentsFromHeadingLines(cleanPages); len(segs) >= 3 {
		return segs, "headings"
	}

	// R2.5: Whole document fallback.
	return wholeDocumentSegment(cleanPages), "whole_document"
}

// segmentTextDocument runs Stage 2 for plain text, Markdown or DOCX pages.
func segmentTextDocument(pages []PageText, sections []Section) ([]Segment, string) {
	if len(pages) == 0 {
		return nil, "none"
	}
	cleanPages := stripRepeatedMarginLines(pages)

	// Markdown / DOCX explicit heading sections.
	if len(sections) >= 3 {
		segs := make([]Segment, 0, len(sections))
		for _, sec := range sections {
			if strings.TrimSpace(sec.Heading) == "" && strings.TrimSpace(sec.Text) == "" {
				continue
			}
			text, truncated := truncateSegmentText(sec.Text)
			endPage := sec.EndPage
			if endPage < sec.Page {
				endPage = sec.Page
			}
			segs = append(segs, Segment{
				Heading:   sec.Heading,
				Level:     sec.Level,
				Page:      maxInt(1, sec.Page),
				EndPage:   maxInt(1, endPage),
				Text:      text,
				Truncated: truncated || sec.Truncated,
			})
		}
		if len(segs) >= 3 {
			return segs, "headings"
		}
	}

	if segs := segmentsFromOutline(cleanPages); len(segs) >= 3 {
		return segs, "outline"
	}
	if segs := segmentsFromHeadingLines(cleanPages); len(segs) >= 3 {
		return segs, "headings"
	}
	return wholeDocumentSegment(cleanPages), "whole_document"
}

type bookmarkEntry struct {
	Title string
	Level int
	Page  int
}

// extractPDFBookmarkSegments reads the PDF /Outlines tree in pure Go via
// ledongthuc/pdf, so bookmarks work on every machine without external binaries.
func extractPDFBookmarkSegments(reader *pdf.Reader, pages []PageText) []Segment {
	if reader == nil || len(pages) == 0 {
		return nil
	}
	var entries []bookmarkEntry
	defer func() {
		if r := recover(); r != nil {
			entries = nil
		}
	}()
	outline := reader.Outline()
	var walk func(node pdf.Outline, level int)
	walk = func(node pdf.Outline, level int) {
		title := strings.Join(strings.Fields(normaliseUnicode(node.Title)), " ")
		if title != "" && level > 0 && !isNoiseTopic(title) && !outlineGeneric(title) {
			entries = append(entries, bookmarkEntry{
				Title: title,
				Level: minInt(level, 3),
				Page:  0,
			})
		}
		for _, child := range node.Child {
			if len(entries) >= maxTopics {
				return
			}
			walk(child, level+1)
		}
	}
	walk(outline, 0)
	if len(entries) < 3 {
		return nil
	}
	// Resolve page numbers by matching each bookmark title in the document text.
	lastPage := 1
	for i := range entries {
		if p := findHeadingPage(entries[i].Title, pages, lastPage); p > 0 {
			entries[i].Page = p
			lastPage = p
		} else {
			entries[i].Page = lastPage
		}
	}
	return segmentsFromBookmarks(entries, pages)
}

// extractMutoolBookmarkSegments calls mutool show <file> outline when mutool is
// installed on PATH. When mutool is absent this returns nil immediately.
func extractMutoolBookmarkSegments(data []byte, pages []PageText) []Segment {
	if len(data) == 0 || len(pages) == 0 {
		return nil
	}
	if _, err := exec.LookPath("mutool"); err != nil {
		return nil
	}
	file, err := os.CreateTemp("", "mathua-mutool-*.pdf")
	if err != nil {
		return nil
	}
	name := file.Name()
	defer os.Remove(name)
	if _, err := file.Write(data); err != nil {
		file.Close()
		return nil
	}
	_ = file.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "mutool", "show", name, "outline")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil
	}
	if err := cmd.Start(); err != nil {
		return nil
	}
	out, readErr := io.ReadAll(io.LimitReader(stdout, 2<<20))
	waitErr := cmd.Wait()
	if readErr != nil || waitErr != nil || len(out) == 0 {
		return nil
	}
	entries := parseMutoolOutline(string(out))
	if len(entries) < 3 {
		return nil
	}
	return segmentsFromBookmarks(entries, pages)
}

var mutoolLineRE = regexp.MustCompile(`^(\s*)[|+` + "`" + `\-]*\s*"([^"]+)"\s+#page=(\d+)`)

func parseMutoolOutline(raw string) []bookmarkEntry {
	var out []bookmarkEntry
	for _, line := range strings.Split(raw, "\n") {
		m := mutoolLineRE.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		title := strings.Join(strings.Fields(normaliseUnicode(m[2])), " ")
		if title == "" || isNoiseTopic(title) || outlineGeneric(title) {
			continue
		}
		page, _ := strconv.Atoi(m[3])
		if page < 1 {
			page = 1
		}
		level := 1 + len(m[1])/2
		if level > 3 {
			level = 3
		}
		out = append(out, bookmarkEntry{Title: title, Level: level, Page: page})
		if len(out) >= maxTopics {
			break
		}
	}
	return out
}

func segmentsFromBookmarks(entries []bookmarkEntry, pages []PageText) []Segment {
	maxPage := pages[len(pages)-1].Page
	segs := make([]Segment, 0, len(entries))
	for i, e := range entries {
		start := maxInt(1, minInt(e.Page, maxPage))
		end := maxPage
		if i+1 < len(entries) {
			nextStart := maxInt(start, minInt(entries[i+1].Page, maxPage))
			if nextStart > start {
				end = nextStart - 1
			} else {
				end = start
			}
		}
		text, truncated := slicePagesText(pages, start, end)
		segs = append(segs, Segment{
			Heading:   e.Title,
			Level:     e.Level,
			Page:      start,
			EndPage:   end,
			Text:      text,
			Truncated: truncated,
		})
	}
	return segs
}

type bboxLine struct {
	Page   int
	YMin   float64
	Height float64
	Text   string
}

// extractPDFGeometrySegments uses pdftotext -bbox (poppler-utils) to measure
// rendered line height per page. Lines with height >= 1.15 * median body height
// and length < 90 characters become segment headings (R2.2).
func extractPDFGeometrySegments(data []byte, pages []PageText) []Segment {
	if len(data) == 0 || len(pages) == 0 {
		return nil
	}
	if _, err := exec.LookPath("pdftotext"); err != nil {
		return nil
	}
	file, err := os.CreateTemp("", "mathua-bbox-*.pdf")
	if err != nil {
		return nil
	}
	name := file.Name()
	defer os.Remove(name)
	if _, err := file.Write(data); err != nil {
		file.Close()
		return nil
	}
	_ = file.Close()

	maxPage := pages[len(pages)-1].Page
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "pdftotext", "-bbox", "-enc", "UTF-8", "-f", "1", "-l", strconv.Itoa(maxPage), name, "-")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil
	}
	if err := cmd.Start(); err != nil {
		return nil
	}
	raw, readErr := io.ReadAll(io.LimitReader(stdout, popplerMaxOutputBytes))
	waitErr := cmd.Wait()
	if readErr != nil || waitErr != nil || len(raw) == 0 {
		return nil
	}
	lines := parseBBoxLines(raw)
	if len(lines) == 0 {
		return nil
	}
	return segmentsFromGeometryLines(lines, pages)
}

func parseBBoxLines(raw []byte) []bboxLine {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	dec.Strict = false
	var out []bboxLine
	pageNum := 0
	type word struct {
		xMin, xMax, yMin, yMax float64
		text                   string
	}
	var pageWords []word
	flushPage := func() {
		if len(pageWords) == 0 {
			return
		}
		// Group words with similar yMin (within 2.5 pt) into visual lines,
		// splitting horizontally whenever a wide column gutter separates cells
		// so multi-column headings are never glued together.
		sort.SliceStable(pageWords, func(i, j int) bool {
			if math.Abs(pageWords[i].yMin-pageWords[j].yMin) > 2.5 {
				return pageWords[i].yMin < pageWords[j].yMin
			}
			return pageWords[i].xMin < pageWords[j].xMin
		})
		var group []word
		emit := func() {
			if len(group) == 0 {
				return
			}
			var parts []string
			maxH := 0.0
			minY := group[0].yMin
			for _, w := range group {
				if h := w.yMax - w.yMin; h > maxH {
					maxH = h
				}
				if w.yMin < minY {
					minY = w.yMin
				}
				parts = append(parts, w.text)
			}
			text := strings.Join(strings.Fields(strings.Join(parts, " ")), " ")
			if text != "" && maxH > 0 {
				out = append(out, bboxLine{Page: pageNum, YMin: minY, Height: maxH, Text: text})
			}
			group = nil
		}
		for _, w := range pageWords {
			if len(group) > 0 {
				prev := group[len(group)-1]
				prevH := prev.yMax - prev.yMin
				gutter := math.Max(18.0, 1.8*prevH)
				sameRow := math.Abs(w.yMin-group[0].yMin) <= 2.5
				wideGap := prev.xMax > 0 && w.xMin-prev.xMax > gutter
				if !sameRow || wideGap {
					emit()
				}
			}
			group = append(group, w)
		}
		emit()
		pageWords = nil
	}

	var curWord *word
	var curText strings.Builder
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "page":
				flushPage()
				pageNum++
			case "word":
				w := &word{}
				for _, a := range t.Attr {
					switch a.Name.Local {
					case "xMin":
						w.xMin, _ = strconv.ParseFloat(a.Value, 64)
					case "xMax":
						w.xMax, _ = strconv.ParseFloat(a.Value, 64)
					case "yMin":
						w.yMin, _ = strconv.ParseFloat(a.Value, 64)
					case "yMax":
						w.yMax, _ = strconv.ParseFloat(a.Value, 64)
					}
				}
				curWord = w
				curText.Reset()
			}
		case xml.CharData:
			if curWord != nil {
				curText.Write(t)
			}
		case xml.EndElement:
			if t.Name.Local == "word" && curWord != nil {
				curWord.text = strings.TrimSpace(curText.String())
				if curWord.text != "" {
					pageWords = append(pageWords, *curWord)
				}
				curWord = nil
				curText.Reset()
			} else if t.Name.Local == "page" {
				flushPage()
			}
		}
	}
	flushPage()
	return out
}

func segmentsFromGeometryLines(lines []bboxLine, pages []PageText) []Segment {
	heights := make([]float64, 0, len(lines))
	for _, l := range lines {
		if l.Height > 0 {
			heights = append(heights, l.Height)
		}
	}
	bodyMedian := median(heights)
	if bodyMedian <= 0 {
		return nil
	}
	threshold := bodyMedian * 1.15
	largeThreshold := bodyMedian * 1.35

	// Strip repeated margin templates across pages before picking headings.
	templateCounts := map[string]int{}
	byPageSeen := map[int]map[string]bool{}
	for _, l := range lines {
		if byPageSeen[l.Page] == nil {
			byPageSeen[l.Page] = map[string]bool{}
		}
		tpl := marginTemplate(l.Text)
		if tpl != "" && !byPageSeen[l.Page][tpl] {
			byPageSeen[l.Page][tpl] = true
			templateCounts[tpl]++
		}
	}
	repeatLimit := maxInt(4, len(pages)*40/100)

	type headingHit struct {
		Title string
		Level int
		Page  int
		Idx   int
	}
	var hits []headingHit
	for i, l := range lines {
		if l.Height < threshold || len(l.Text) >= 90 || len(l.Text) < 3 {
			continue
		}
		if templateCounts[marginTemplate(l.Text)] >= repeatLimit {
			continue
		}
		t := cleanTopicName(l.Text)
		if t == "" || isNoiseTopic(t) || outlineGeneric(t) || !looksLikeTitle(t) {
			continue
		}
		level := 2
		if l.Height >= largeThreshold || paperLevel1RE.MatchString(t) {
			level = 1
		}
		hits = append(hits, headingHit{Title: t, Level: level, Page: l.Page, Idx: i})
	}
	if len(hits) < 3 || len(hits) > maxLineTopics*2 {
		return nil
	}

	segs := make([]Segment, 0, len(hits))
	for i, h := range hits {
		endIdx := len(lines)
		endPage := pages[len(pages)-1].Page
		if i+1 < len(hits) {
			endIdx = hits[i+1].Idx
			endPage = hits[i+1].Page
		}
		var b strings.Builder
		for j := h.Idx + 1; j < endIdx; j++ {
			if b.Len() > 0 {
				b.WriteByte('\n')
			}
			b.WriteString(lines[j].Text)
			if b.Len() > maxSegmentTextChars+256 {
				break
			}
		}
		text, truncated := truncateSegmentText(b.String())
		segs = append(segs, Segment{
			Heading:   h.Title,
			Level:     h.Level,
			Page:      maxInt(1, h.Page),
			EndPage:   maxInt(h.Page, endPage),
			Text:      text,
			Truncated: truncated,
		})
	}
	return segs
}

// segmentsFromOutline turns a parsed contents block into page-ranged segments (R2.3).
func segmentsFromOutline(pages []PageText) []Segment {
	outline := parseOutlinePages(pages)
	if len(outline) < 3 {
		return nil
	}
	// Collect printed page numbers from contents entries when present.
	printedPages := extractOutlinePageNumbers(pages)
	maxPage := pages[len(pages)-1].Page

	// Group top-level units (or all outline entries if flat).
	var anchors []bookmarkEntry
	for _, t := range outline {
		if t.Level == 0 {
			page := printedPages[strings.ToLower(t.Name)]
			if page <= 0 {
				page = findHeadingPage(t.Name, pages, 1)
			}
			if page <= 0 {
				page = maxInt(1, t.Page)
			}
			anchors = append(anchors, bookmarkEntry{Title: t.Name, Level: 1, Page: minInt(page, maxPage)})
		}
	}
	if len(anchors) < 3 {
		anchors = anchors[:0]
		for _, t := range outline {
			page := printedPages[strings.ToLower(t.Name)]
			if page <= 0 {
				page = maxInt(1, t.Page)
			}
			anchors = append(anchors, bookmarkEntry{Title: t.Name, Level: t.Level + 1, Page: minInt(page, maxPage)})
		}
	}
	if len(anchors) < 3 {
		return nil
	}
	return segmentsFromBookmarks(anchors, pages)
}

func extractOutlinePageNumbers(pages []PageText) map[string]int {
	out := map[string]int{}
	for _, p := range pages {
		for _, raw := range strings.Split(p.Text, "\n") {
			t := strings.TrimSpace(raw)
			m := contentsPageNumRE.FindStringSubmatch(t)
			if m == nil {
				continue
			}
			n, err := strconv.Atoi(m[1])
			if err != nil || n < 1 {
				continue
			}
			title := strings.TrimSpace(t[:len(t)-len(m[0])])
			title = headingNumberRE.ReplaceAllString(title, "")
			title = cleanOutlineTitle(title)
			if title != "" {
				out[strings.ToLower(title)] = n
			}
		}
	}
	return out
}

// segmentsFromHeadingLines scans pages for heading-shaped lines anywhere in the
// document, including Oxford/Cambridge nested paper blocks (R2.4, R3.3).
// Exceeding maxLineTopics drops cleanly to nil so wholeDocumentSegment takes over.
func segmentsFromHeadingLines(pages []PageText) []Segment {
	type lineRec struct {
		page int
		text string
	}
	var all []lineRec
	for _, p := range pages {
		for _, raw := range strings.Split(p.Text, "\n") {
			for _, cell := range splitLayoutColumns(raw) {
				if cell != "" {
					all = append(all, lineRec{page: p.Page, text: cell})
				}
			}
		}
	}
	if len(all) == 0 {
		return nil
	}

	type hit struct {
		title string
		level int
		page  int
		idx   int
	}
	var hits []hit
	seen := map[string]bool{}
	for i, l := range all {
		t := l.text
		if len(t) < 3 || len(t) > 90 || fontArtefactTail(t) {
			continue
		}
		isPaper := paperLevel1RE.MatchString(t)
		isNumbered := numberedTitleRE.MatchString(t)
		clean := cleanTopicName(t)
		if clean == "" || isNoiseTopic(clean) || outlineGeneric(clean) {
			continue
		}
		if !isPaper && !isNumbered {
			// Accept short standalone heading-shaped titles (such as "Group Theory",
			// "Number Theory", "Graph Theory" beneath a Paper heading).
			if !looksLikeTitle(clean) || len(strings.Fields(clean)) > 8 {
				continue
			}
			// Require either an existing Paper/Unit parent or a body line following it.
			if len(hits) == 0 && (i+1 >= len(all) || len(all[i+1].text) < 40) {
				continue
			}
		} else if !looksLikeTitle(clean) {
			continue
		}
		key := strings.ToLower(clean)
		if seen[key] {
			continue
		}
		seen[key] = true
		level := 2
		if isPaper {
			level = 1
		}
		hits = append(hits, hit{title: clean, level: level, page: l.page, idx: i})
	}
	if len(hits) < 3 || len(hits) > maxLineTopics {
		return nil
	}

	segs := make([]Segment, 0, len(hits))
	for i, h := range hits {
		endIdx := len(all)
		endPage := pages[len(pages)-1].Page
		if i+1 < len(hits) {
			endIdx = hits[i+1].idx
			endPage = hits[i+1].page
		}
		var b strings.Builder
		for j := h.idx + 1; j < endIdx; j++ {
			if b.Len() > 0 {
				b.WriteByte('\n')
			}
			b.WriteString(all[j].text)
			if b.Len() > maxSegmentTextChars+256 {
				break
			}
		}
		text, truncated := truncateSegmentText(b.String())
		segs = append(segs, Segment{
			Heading:   h.title,
			Level:     h.level,
			Page:      maxInt(1, h.page),
			EndPage:   maxInt(h.page, endPage),
			Text:      text,
			Truncated: truncated,
		})
	}
	return segs
}

// wholeDocumentSegment returns a single segment covering the entire document (R2.5).
func wholeDocumentSegment(pages []PageText) []Segment {
	if len(pages) == 0 {
		return nil
	}
	text, truncated := slicePagesText(pages, pages[0].Page, pages[len(pages)-1].Page)
	if strings.TrimSpace(text) == "" {
		return nil
	}
	return []Segment{{
		Heading:   "",
		Level:     0,
		Page:      pages[0].Page,
		EndPage:   pages[len(pages)-1].Page,
		Text:      text,
		Truncated: truncated,
	}}
}

func slicePagesText(pages []PageText, startPage, endPage int) (string, bool) {
	var b strings.Builder
	for _, p := range pages {
		if p.Page < startPage || p.Page > endPage {
			continue
		}
		t := strings.TrimSpace(p.Text)
		if t == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString(t)
		if b.Len() > maxSegmentTextChars+256 {
			break
		}
	}
	return truncateSegmentText(b.String())
}

func findHeadingPage(title string, pages []PageText, fromPage int) int {
	needle := strings.ToLower(strings.Join(strings.Fields(title), " "))
	if len(needle) < 3 {
		return 0
	}
	for _, p := range pages {
		if p.Page < fromPage {
			continue
		}
		for _, line := range strings.Split(p.Text, "\n") {
			norm := strings.ToLower(strings.Join(strings.Fields(line), " "))
			if strings.Contains(norm, needle) {
				return p.Page
			}
		}
	}
	return 0
}

// extractDirectionA runs Direction A (outline, schedule, structured blocks,
// nested paper blocks) across segments and pages, returning topics and the
// winning origin (outline or schedule) when valid topics are found.
func extractDirectionA(pages []PageText, segments []Segment, fallbackTopics []ExtractedTopic) ([]ExtractedTopic, string) {
	// 1. Outline blocks (global + per-unit contents).
	if outline := parseOutlinePages(pages); len(outline) >= 3 {
		return attachPagesAndSnippets(outline, pages), OriginOutline
	}

	// 2. Schedule rows across pages.
	if schedule := parseScheduleTopics(pages); len(schedule) >= 3 {
		return attachPagesAndSnippets(schedule, pages), OriginSchedule
	}

	// 3. Nested paper blocks (R3.3: Oxford-style Paper ASO -> Group Theory -> synopsis).
	if hasPaperSegments(segments) {
		if nested := extractNestedSegmentTopics(segments); len(nested) >= 3 {
			return attachPagesAndSnippets(nested, pages), OriginOutline
		}
	}

	// 4. Structured block topics from PDF/DOCX layout analysis (preserves
	// two-column gutter splitting, DOCX tables and metadata filtering).
	if len(fallbackTopics) > 0 {
		kept := titleLikeTopics(fallbackTopics)
		if len(kept) >= 1 && len(kept) <= maxLineTopics {
			return attachPagesAndSnippets(kept, pages), OriginOutline
		}
	}

	// 5. General bookmark/heading segments when block analysis yielded nothing.
	if nested := extractNestedSegmentTopics(segments); len(nested) >= 3 {
		return attachPagesAndSnippets(nested, pages), OriginOutline
	}

	return nil, ""
}

func hasPaperSegments(segments []Segment) bool {
	count := 0
	for i, s := range segments {
		if s.Level > 1 || !isRealHeading(s.Heading) {
			continue
		}
		// A paper is either named like one, or it owns a block of headings
		// beneath it. Requiring the word "Paper" made every document that
		// names its parts differently invisible to the nested reader.
		if paperLevel1RE.MatchString(s.Heading) || ownsChildSegment(segments, i) {
			count++
		}
	}
	return count >= 2
}

// ownsChildSegment reports whether the segment at index i is followed by a
// deeper heading before the next sibling. That is what makes it a parent.
func ownsChildSegment(segments []Segment, i int) bool {
	depth := segments[i].Level
	for _, s := range segments[i+1:] {
		if s.Level > depth {
			return true
		}
		if s.Level <= depth {
			return false
		}
	}
	return false
}

// proseCueRE matches the labels that start a worked example, a definition or
// a solution. A line that begins with one of these and then keeps talking is
// prose, not a heading.
var proseCueRE = regexp.MustCompile(`(?i)^(example|definition|solution|note|remark|answer|exercise|problem|question|proof|theorem|lemma|corollary|hint|activity|task|worked example)\b`)

// headingFunctionWords are the grammatical words that crowd a sentence and do
// not crowd a heading. Two or more in a long line mean the line is prose.
var headingFunctionWords = map[string]bool{
	"when": true, "where": true, "which": true, "while": true, "we": true,
	"our": true, "you": true, "your": true, "it": true, "its": true,
	"is": true, "are": true, "was": true, "were": true, "be": true,
	"been": true, "have": true, "has": true, "had": true, "can": true,
	"could": true, "will": true, "would": true, "should": true, "may": true,
	"might": true, "must": true, "if": true, "then": true, "than": true,
	"there": true, "here": true, "they": true, "them": true, "their": true,
	"he": true, "she": true, "his": true, "her": true, "us": true, "me": true,
	"my": true,
}

// isRealHeading keeps a heading-shaped line that is actually a heading. Notes
// written as sentences have the shape of one, and a page of them would
// otherwise claim an outline the document does not have.
func isRealHeading(h string) bool {
	h = strings.TrimSpace(h)
	if h == "" || !looksLikeTitle(h) {
		return false
	}
	if proseCueRE.MatchString(h) && (strings.Contains(h, ":") || len(strings.Fields(h)) >= 4) {
		return false
	}
	words := strings.Fields(strings.ToLower(h))
	if len(words) < 6 {
		return true
	}
	prose := 0
	for _, w := range words {
		if headingFunctionWords[strings.Trim(w, ".,:;()?!\"'")] {
			prose++
		}
	}
	return prose < 2
}

// extractNestedSegmentTopics turns structured segments (bookmarks, geometry or
// nested paper headings) into Direction A topics (R3.3, R3.4). A level-1
// heading owns level-2 headings beneath it until the next level-1 heading.
func extractNestedSegmentTopics(segments []Segment) []ExtractedTopic {
	if len(segments) < 3 {
		return nil
	}
	// Only treat segments as Direction A outline topics when they carry
	// real headings. Prose written as sentences has the shape of a heading
	// line, and a page of notes would otherwise claim an outline it does not
	// have.
	realHeadings := 0
	hasPaper := false
	for i, s := range segments {
		if !isRealHeading(s.Heading) {
			continue
		}
		realHeadings++
		if s.Level <= 1 && (ownsChildSegment(segments, i) || paperLevel1RE.MatchString(s.Heading)) {
			hasPaper = true
		}
	}
	if realHeadings < 3 {
		return nil
	}

	var out []ExtractedTopic
	seen := map[string]bool{}
	currentL1 := ""
	currentL2 := ""

	addTopic := func(name, parent, snippet string, level, page int) {
		name = cleanTopicName(name)
		if name == "" || len(name) < 3 || len(name) > 160 || isNoiseTopic(name) || outlineGeneric(name) || !looksLikeTitle(name) {
			return
		}
		key := strings.ToLower(strings.Join(strings.Fields(name), " "))
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, ExtractedTopic{
			ID:             fmt.Sprintf("t%d", len(out)+1),
			Name:           name,
			Parent:         parent,
			Level:          level,
			Page:           page,
			SourceLocation: fmt.Sprintf("p.%d", maxInt(1, page)),
			Snippet:        snippet,
		})
	}

	for _, seg := range segments {
		h := strings.TrimSpace(seg.Heading)
		if h == "" || !isRealHeading(h) {
			continue
		}
		snippet := firstWords(seg.Text, 120)
		if seg.Level <= 1 {
			currentL1 = h
			currentL2 = ""
			if !hasPaper {
				addTopic(h, "", snippet, 0, seg.Page)
			}
			// Under a level-1 paper heading, also read short synopsis topic lines
			// if the segment itself contains bullet/semicolon topic headings.
			for _, sub := range extractSynopsisSubtopics(seg.Text) {
				addTopic(sub, currentL1, snippet, 1, seg.Page)
			}
			continue
		}
		if seg.Level == 2 {
			currentL2 = h
			addTopic(h, currentL1, snippet, 1, seg.Page)
			for _, sub := range extractSynopsisSubtopics(seg.Text) {
				addTopic(sub, currentL2, snippet, 2, seg.Page)
			}
			continue
		}
		parent := currentL2
		if parent == "" {
			parent = currentL1
		}
		addTopic(h, parent, snippet, 2, seg.Page)
	}
	if len(out) < 3 || len(out) > maxTopics {
		return nil
	}
	return out
}

// extractSynopsisSubtopics reads explicit bulleted or short numbered synopsis
// lines inside a nested paper/subject segment (Oxford Part A style).
func extractSynopsisSubtopics(text string) []string {
	var out []string
	for _, raw := range strings.Split(text, "\n") {
		t := strings.TrimSpace(raw)
		if t == "" {
			continue
		}
		isBullet := strings.HasPrefix(t, "- ") || strings.HasPrefix(t, "* ") || strings.HasPrefix(t, "• ")
		if !isBullet && !romanOrNumPrefixRE.MatchString(t) {
			continue
		}
		t = strings.TrimLeft(t, "•*- \t")
		t = romanOrNumPrefixRE.ReplaceAllString(t, "")
		t = strings.TrimSpace(t)
		if len(t) < 4 || len(t) > 90 || !looksLikeTitle(t) || isNoiseTopic(t) || outlineGeneric(t) {
			continue
		}
		out = append(out, t)
		if len(out) >= 12 {
			break
		}
	}
	return out
}

func attachPagesAndSnippets(topics []ExtractedTopic, pages []PageText) []ExtractedTopic {
	if len(topics) == 0 {
		return nil
	}
	out := append([]ExtractedTopic(nil), topics...)
	for i := range out {
		if out[i].ID == "" {
			out[i].ID = fmt.Sprintf("t%d", i+1)
		}
		if out[i].Page == 0 && strings.HasPrefix(out[i].SourceLocation, "p.") {
			if n, err := strconv.Atoi(strings.TrimPrefix(out[i].SourceLocation, "p.")); err == nil && n > 0 {
				out[i].Page = n
			}
		}
	}
	attachSectionSnippets(out, pages)
	return out
}

func firstWords(text string, limit int) string {
	words := strings.Fields(text)
	if len(words) <= limit {
		return strings.Join(words, " ")
	}
	return strings.Join(words[:limit], " ")
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

var layoutColumnGapRE = regexp.MustCompile(`\s{4,}`)

// splitLayoutColumns splits a pdftotext -layout row on wide column gutters
// (4+ consecutive spaces) when at least two chunks hold alphabetic text,
// preventing side-by-side timetable or multi-column headings from gluing into
// one string while preserving trailing page numbers on TOC lines.
func splitLayoutColumns(raw string) []string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	parts := layoutColumnGapRE.Split(trimmed, -1)
	if len(parts) < 2 {
		return []string{strings.Join(strings.Fields(trimmed), " ")}
	}
	alphaCells := 0
	cleaned := make([]string, 0, len(parts))
	for _, p := range parts {
		c := strings.Join(strings.Fields(p), " ")
		if c == "" {
			continue
		}
		cleaned = append(cleaned, c)
		if hasLetterWord(c) {
			alphaCells++
		}
	}
	if alphaCells < 2 {
		return []string{strings.Join(strings.Fields(trimmed), " ")}
	}
	return cleaned
}

func hasLetterWord(s string) bool {
	letters := 0
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			letters++
			if letters >= 3 {
				return true
			}
		}
	}
	return false
}
