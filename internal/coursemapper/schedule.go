package coursemapper

import (
	"regexp"
	"strconv"
	"strings"
)

// A university syllabus rarely has a contents page. It has a dated schedule:
// "January 12 Introduction to limits", or a table with the date in one column
// and the topic in the next. parseOutlinePages looks for numbered units and
// finds nothing there, so the document used to fall back to one topic per
// printed line. This parser reads the schedule shape instead.
var (
	weekdayLeadRE  = regexp.MustCompile(`(?i)^(?:mon|tue|wed|thu|fri|sat|sun)[a-z]*\.?,?\s*`)
	monthLeadRE    = regexp.MustCompile(`(?i)^(?:jan|feb|mar|apr|may|jun|jul|aug|sep|sept|oct|nov|dec)[a-z]*\.?\s+\d{1,2}(?:st|nd|rd|th)?(?:\s*,?\s*\d{4})?\s*`)
	dayLeadRE      = regexp.MustCompile(`^\d{1,2}[/-]\d{1,2}(?:[/-]\d{2,4})?\s*`)
	scheduleStopRE = regexp.MustCompile(`(?i)^(?:grading|assessment|course policies|policies|academic integrity|office hours|resources|materials|learning outcomes|prerequisites)\b`)
	// A lecture table prints the date in the last column instead: "2  Functions  Jan 27 Wed".
	trailingDateRE = regexp.MustCompile(`(?i)^(?:(\d{1,2})\s+)?(.+?)\s+(?:jan|feb|mar|apr|may|jun|jul|aug|sep|sept|oct|nov|dec)[a-z]*\.?\s+\d{1,2}(?:\s+(?:mon|tue|wed|thu|fri|sat|sun))?\s*$`)
)

// scheduleNoise are rows that name an event rather than something to learn.
var scheduleNoise = map[string]bool{
	"final exam": true, "final": true, "midterm": true, "midterm exam": true,
	"exam": true, "quiz": true, "review": true, "review session": true,
	"holiday": true, "no class": true, "break": true, "spring break": true,
	"thanksgiving": true, "reading day": true, "tbd": true, "tba": true,
	"class overview": true, "orientation": true,
}

// parseScheduleTopics returns the dated rows of a syllabus as topics. It is a
// fallback: extractPDF only asks for it when the contents parser found nothing,
// so a real course guide always keeps its unit structure.
func parseScheduleTopics(pages []PageText) []ExtractedTopic {
	type line struct {
		text string
		page int
	}
	var lines []line
	for _, page := range pages {
		for _, raw := range strings.Split(page.Text, "\n") {
			text := strings.Join(strings.Fields(raw), " ")
			if text != "" {
				lines = append(lines, line{text: text, page: page.Page})
			}
		}
	}
	if len(lines) == 0 {
		return nil
	}
	// No heading gate: lecture tables are titled "Hour by hour syllabus",
	// "Calendar", or nothing at all, and a later unrelated heading reset the
	// scan past the table. Date-shaped rows are distinctive enough on their own.
	var topics []ExtractedTopic
	seen := map[string]bool{}
	for i := 0; i < len(lines); i++ {
		// Only stop once the schedule has actually produced rows: the heading
		// itself is often followed by a policy paragraph before the table.
		if len(topics) >= 3 && scheduleStopRE.MatchString(lines[i].text) {
			break
		}
		if m := trailingDateRE.FindStringSubmatch(lines[i].text); m != nil {
			topic := cleanScheduleTopic(m[2])
			if topic != "" && !scheduleSkip(topic) && !seen[strings.ToLower(topic)] {
				seen[strings.ToLower(topic)] = true
				topics = append(topics, ExtractedTopic{Name: topic, SourceLocation: "p." + strconv.Itoa(lines[i].page)})
				if len(topics) >= maxTopics {
					break
				}
			}
			continue
		}
		rest, ok := stripDate(lines[i].text)
		if !ok {
			continue
		}
		topic := cleanScheduleTopic(rest)
		if topic == "" {
			// A date cell on its own line: the topic is the row beneath it.
			if i+1 < len(lines) {
				if _, next := stripDate(lines[i+1].text); !next {
					topic = cleanScheduleTopic(lines[i+1].text)
					i++
				}
			}
		}
		if topic == "" || scheduleSkip(topic) {
			continue
		}
		if len(topic) < 3 || len(topic) > 160 {
			continue
		}
		key := strings.ToLower(topic)
		if seen[key] {
			continue
		}
		seen[key] = true
		topics = append(topics, ExtractedTopic{
			Name:           topic,
			SourceLocation: "p." + strconv.Itoa(lines[i].page),
		})
		if len(topics) >= maxTopics {
			break
		}
	}
	if len(topics) < 3 {
		return nil
	}
	return topics
}

// stripDate removes a leading date and weekday from a schedule line and returns
// what follows. It reports false when the line does not start with a date.
func stripDate(text string) (string, bool) {
	rest := text
	matched := false
	if loc := weekdayLeadRE.FindStringIndex(rest); loc != nil {
		after := rest[loc[1]:]
		if stripped, ok := monthDay(after); ok {
			rest, matched = stripped, true
		}
	}
	if after, ok := monthDay(rest); ok {
		rest = after
		matched = true
	}
	if !matched {
		if loc := dayLeadRE.FindStringIndex(rest); loc != nil {
			rest = rest[loc[1]:]
			matched = true
		}
	}
	if !matched {
		return "", false
	}
	rest = strings.TrimSpace(rest)
	// A weekday column can follow the date ("Jan 25 Mon Functions").
	if loc := weekdayLeadRE.FindStringIndex(rest); loc != nil {
		rest = strings.TrimSpace(rest[loc[1]:])
	}
	rest = strings.TrimLeft(rest, "-–—:|, ")
	return rest, true
}

// monthDay consumes a "January 12" style date and returns what follows.
func monthDay(text string) (string, bool) {
	loc := monthLeadRE.FindStringIndex(text)
	if loc == nil || loc[0] != 0 {
		return text, false
	}
	return strings.TrimSpace(text[loc[1]:]), true
}

// scheduleSkip reports whether a row names an event rather than a topic,
// matching either the whole row or its first word so "Midterm: March 5" and
// "Review session" are both dropped.
func scheduleSkip(topic string) bool {
	low := strings.ToLower(strings.Trim(topic, " .:;-"))
	if scheduleNoise[low] || strings.Contains(low, "no class") || strings.HasSuffix(low, " day") {
		return true
	}
	first, _, _ := strings.Cut(low, " ")
	first = strings.TrimRight(first, ":,;")
	return scheduleNoise[first]
}

func cleanScheduleTopic(text string) string {
	text = strings.TrimSpace(text)
	text = strings.TrimLeft(text, "-–—:|, ")
	text = strings.TrimRight(text, " .,;:")
	text = strings.Join(strings.Fields(text), " ")
	if text == "" {
		return ""
	}
	if _, ok := stripDate(text); ok {
		return ""
	}
	return text
}
