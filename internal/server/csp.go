package server

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
)

// A violation report is a few hundred bytes. A megabyte of it is not a browser
// telling us about our own page, it is somebody writing to our log.
const cspReportMaxBody = 16 << 10

// How much of a field is kept. The values are attacker-controlled, so they are
// quoted with %q when logged, and truncated before they get there.
const cspReportMaxField = 300

// cspReportPath is both the route the browser posts to and the path named in
// the policy's report-uri directive.
const cspReportPath = "/api/csp-report"

// cspViolation is one report, normalised from either wire format. The legacy
// `csp-report` body uses kebab-case keys inside an object. The Reporting API
// sends an array whose entries carry a `body` with camelCase keys.
type cspViolation struct {
	Document    string
	Directive   string
	Blocked     string
	SourceFile  string
	Line        int
	Disposition string
}

type legacyCSPEnvelope struct {
	Report struct {
		Document       string `json:"document-uri"`
		Directive      string `json:"violated-directive"`
		Effective      string `json:"effective-directive"`
		Blocked        string `json:"blocked-uri"`
		SourceFile     string `json:"source-file"`
		Line           int    `json:"line-number"`
		Disposition    string `json:"disposition"`
		OriginalPolicy string `json:"original-policy"`
		StatusCode     int    `json:"status-code"`
	} `json:"csp-report"`
}

type reportingEntry struct {
	Type string `json:"type"`
	Body struct {
		Document    string `json:"documentURL"`
		Directive   string `json:"effectiveDirective"`
		Blocked     string `json:"blockedURL"`
		SourceFile  string `json:"sourceFile"`
		Line        int    `json:"lineNumber"`
		Disposition string `json:"disposition"`
	} `json:"body"`
}

// handleCSPReport accepts report-only CSP violations from the browsers that load
// the app. It exists so the report-only policy has somewhere to report: a
// policy without a destination collects nothing, and flipping to enforcing
// without that evidence would be a guess.
//
// It stores nothing. Each report becomes one structured log line, truncated and
// quoted, because a table would need a migration and a retention policy for
// data whose only use is to answer "which directive fires, on which page".
func handleCSPReport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, cspReportMaxBody))
	if err != nil {
		// MaxBytesReader returns this error once the cap is passed. Either way
		// the report is unusable, and 204 keeps the browser from retrying.
		w.WriteHeader(http.StatusNoContent)
		return
	}
	for _, v := range parseCSPReports(body) {
		log.Printf("csp: directive=%q blocked=%q document=%q source=%q line=%d disposition=%q",
			clipCSP(v.Directive), clipCSP(v.Blocked), clipCSP(v.Document),
			clipCSP(v.SourceFile), v.Line, clipCSP(v.Disposition))
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseCSPReports(body []byte) []cspViolation {
	trimmed := strings.TrimSpace(string(body))
	if trimmed == "" {
		return nil
	}
	var out []cspViolation
	if trimmed[0] == '[' {
		var entries []reportingEntry
		if err := json.Unmarshal([]byte(trimmed), &entries); err != nil {
			return nil
		}
		for _, e := range entries {
			if e.Type != "csp-violation" {
				continue
			}
			out = append(out, cspViolation{
				Document:    e.Body.Document,
				Directive:   e.Body.Directive,
				Blocked:     e.Body.Blocked,
				SourceFile:  e.Body.SourceFile,
				Line:        e.Body.Line,
				Disposition: e.Body.Disposition,
			})
		}
		return out
	}
	var legacy legacyCSPEnvelope
	if err := json.Unmarshal([]byte(trimmed), &legacy); err != nil {
		return nil
	}
	directive := legacy.Report.Effective
	if directive == "" {
		directive = legacy.Report.Directive
	}
	out = append(out, cspViolation{
		Document:    legacy.Report.Document,
		Directive:   directive,
		Blocked:     legacy.Report.Blocked,
		SourceFile:  legacy.Report.SourceFile,
		Line:        legacy.Report.Line,
		Disposition: legacy.Report.Disposition,
	})
	return out
}

func clipCSP(value string) string {
	value = strings.TrimSpace(value)
	if len(value) <= cspReportMaxField {
		return value
	}
	return value[:cspReportMaxField] + "..."
}

// ReportOnlyCSP writes the report-only policy together with both ways of naming
// its destination. `report-uri` is the legacy directive the browsers still send
// to, `Reporting-Endpoints` is where the Reporting API looks. A policy with
// neither collects nothing, which is how the report-only window could run for
// months and produce no evidence either way.
func ReportOnlyCSP(w http.ResponseWriter, r *http.Request, policy string) {
	w.Header().Set("Content-Security-Policy-Report-Only", policy+"; report-uri "+cspReportPath)
	endpoint := cspReportingEndpoint(r)
	if endpoint == "" {
		return
	}
	w.Header().Set("Reporting-Endpoints", `csp-endpoint="`+endpoint+`"`)
	w.Header().Set("Report-To", `{"group":"csp-endpoint","max_age":86400,"endpoints":[{"url":"`+endpoint+`"}]}`)
}

// cspReportingEndpoint builds the absolute URL the Reporting API needs. A
// relative URL is allowed for the legacy report-uri directive, but not here.
func cspReportingEndpoint(r *http.Request) string {
	scheme := "https"
	if r.TLS == nil && !strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "http"
	}
	host := r.Host
	if host == "" {
		return ""
	}
	for _, ch := range host {
		allowed := ch == '.' || ch == '-' || ch == ':' || ch == '[' || ch == ']' ||
			(ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9')
		if !allowed {
			return ""
		}
	}
	return fmt.Sprintf("%s://%s%s", scheme, host, cspReportPath)
}
