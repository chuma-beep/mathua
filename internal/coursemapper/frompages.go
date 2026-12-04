package coursemapper

import (
	"fmt"
	"strings"

	"github.com/chuma-beep/mathua/internal/extract"
)

// Source names the versioned extraction a map was built from. Every topic the
// library importer emits carries this version and the page or section it came
// from, so a later extraction can be compared with the one a learner accepted
// instead of silently replacing it.
type Source struct {
	DocumentID        string
	DocumentName      string
	ContentType       string
	ExtractionVersion int
	Algorithm         string
}

// Citation renders the page or section reference a topic came from, with the
// extraction version attached. It is written into SourceLocation, which is
// plain text, so the citation survives storage without a schema change.
func Citation(page extract.Page) string {
	place := ""
	switch {
	case page.Number > 0:
		place = fmt.Sprintf("p.%d", page.Number)
	case page.Ordinal > 0:
		place = fmt.Sprintf("section %d", page.Ordinal)
	default:
		place = "document"
	}
	if strings.TrimSpace(page.Heading) != "" {
		return place + " \u00b7 " + strings.TrimSpace(page.Heading)
	}
	return place
}

// citedLocation is the stored form: the citation plus the extraction version.
func (s Source) citedLocation(page extract.Page) string {
	citation := Citation(page)
	if s.ExtractionVersion > 0 {
		return fmt.Sprintf("%s \u00b7 v%d", citation, s.ExtractionVersion)
	}
	return citation
}

const maxImportedTopicName = 120

// sectionLevel keeps a heading distinct from body text without inventing a
// hierarchy the extraction did not record.
func sectionLevel(heading string) int {
	if heading == "" {
		return 0
	}
	return 1
}

// FromExtraction turns the pages of a stored extraction into the parsed shape
// the deterministic mapper already consumes. It performs no I/O and no model
// call: the same pages always produce the same document, so a map is
// reproducible from its recorded version.
func FromExtraction(src Source, pages []extract.Page) (*ExtractedDocument, error) {
	if len(pages) == 0 {
		return nil, ErrNoTopics
	}
	doc := &ExtractedDocument{
		PageCount: 0,
		Topics:    make([]ExtractedTopic, 0, len(pages)),
		Sections:  make([]Section, 0, len(pages)),
	}
	digestPages := make([]PageText, 0, len(pages))
	for _, page := range pages {
		text := strings.TrimSpace(page.Text)
		heading := strings.TrimSpace(page.Heading)
		if text == "" && heading == "" {
			continue
		}
		pageBody := text
		if heading != "" && !strings.Contains(text, heading) {
			pageBody = heading + "\n" + text
		}
		digestPages = append(digestPages, PageText{Page: page.Number, Text: pageBody})
		doc.Sections = append(doc.Sections, Section{
			Heading: heading,
			Level:   sectionLevel(heading),
			Page:    page.Number,
			Text:    text,
		})
		if page.Number > doc.PageCount {
			doc.PageCount = page.Number
		}
		if len(doc.Topics) >= maxTopics {
			doc.Diagnostics = append(doc.Diagnostics,
				fmt.Sprintf("Only the first %d topics were imported from this file.", maxTopics))
			continue
		}
		name := heading
		if name == "" {
			name = firstLine(text)
		}
		name = truncateName(name)
		if name == "" {
			continue
		}
		doc.Topics = append(doc.Topics, ExtractedTopic{
			ID:             fmt.Sprintf("t%d", len(doc.Topics)+1),
			Name:           name,
			SourceLocation: src.citedLocation(page),
		})
	}
	if len(doc.Topics) == 0 {
		return nil, ErrNoTopics
	}
	doc.Digest = BuildStructuralDigest(digestPages, DigestMaxChars)
	segments, segSource := segmentTextDocument(digestPages, doc.Sections)
	doc.Segments = segments
	doc.Diagnostics = append(doc.Diagnostics, fmt.Sprintf("segments=%d segments_source=%s", len(segments), segSource))

	explicitHeadingPages := 0
	for _, page := range pages {
		if strings.TrimSpace(page.Heading) != "" {
			explicitHeadingPages++
		}
	}

	if outline := parseOutlinePages(digestPages); len(outline) >= 3 {
		doc.Topics = attachPagesAndSnippets(outline, digestPages)
		doc.Origin = OriginOutline
		doc.Diagnostics = append(doc.Diagnostics,
			fmt.Sprintf("topics_source=outline topics=%d", len(doc.Topics)))
	} else if schedule := parseScheduleTopics(digestPages); len(schedule) >= 3 {
		doc.Topics = attachPagesAndSnippets(schedule, digestPages)
		doc.Origin = OriginSchedule
		doc.Diagnostics = append(doc.Diagnostics,
			fmt.Sprintf("topics_source=schedule topics=%d", len(doc.Topics)))
	} else if len(digestPages) >= 5 && explicitHeadingPages == 0 {
		if nested := extractNestedSegmentTopics(segments); len(nested) >= 3 && hasPaperSegments(segments) {
			doc.Topics = attachPagesAndSnippets(nested, digestPages)
			doc.Origin = OriginOutline
			doc.Diagnostics = append(doc.Diagnostics,
				fmt.Sprintf("topics_source=segments topics=%d", len(doc.Topics)))
		} else {
			// Multi-page PDFs extracted without explicit headings (such as full
			// courseware books or lecture notes) have running page headers and
			// author blocks on line 1 of every page. Handing those raw first lines
			// to Direction A turns page chrome into fake syllabus topics; clearing
			// them lets Direction B (mentions scan) recover the actual concepts.
			doc.Topics = nil
			doc.Origin = ""
			doc.Diagnostics = append(doc.Diagnostics, "topics_source=none topics=0")
		}
	} else {
		doc.Origin = OriginOutline
	}
	if doc.PageCount == 0 {
		doc.PageCount = len(doc.Sections)
	}
	title := strings.TrimSpace(doc.Sections[0].Heading)
	if title == "" {
		title = strings.TrimSuffix(src.DocumentName, extensionOf(src.DocumentName))
	}
	doc.Meta.Title = Field{Value: title, Status: "explicit", Source: src.citedLocation(pages[0])}
	if src.ContentType != "" {
		doc.Meta.Description = Field{Value: "", Status: "missing"}
	}
	if len(digestPages) >= 3 {
		repairDocumentMeta(doc, joinPageText(digestPages))
	}
	if src.ExtractionVersion > 0 {
		doc.Diagnostics = append(doc.Diagnostics,
			fmt.Sprintf("Built from extraction v%d (%s).", src.ExtractionVersion, src.Algorithm))
	}
	return doc, nil
}

func firstLine(text string) string {
	for _, line := range strings.Split(text, "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func truncateName(name string) string {
	name = strings.Join(strings.Fields(name), " ")
	if len(name) <= maxImportedTopicName {
		return name
	}
	cut := name[:maxImportedTopicName]
	if idx := strings.LastIndex(cut, " "); idx > 0 {
		cut = cut[:idx]
	}
	return strings.TrimSpace(cut)
}

func extensionOf(name string) string {
	idx := strings.LastIndex(name, ".")
	if idx <= 0 || idx == len(name)-1 {
		return ""
	}
	return name[idx:]
}
