package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The two wire formats are different enough that a parser written against one
// silently drops the other. Chrome still posts the legacy object; Safari and
// newer Chromium post the Reporting API array.
func TestParseCSPReports_LegacyBody(t *testing.T) {
	body := `{"csp-report":{"document-uri":"https://mathua.com/graph","violated-directive":"script-src","effective-directive":"script-src-elem","blocked-uri":"inline","source-file":"https://mathua.com/graph","line-number":12,"disposition":"report"}}`
	got := parseCSPReports([]byte(body))
	if len(got) != 1 {
		t.Fatalf("reports = %d, want 1", len(got))
	}
	if got[0].Directive != "script-src-elem" {
		t.Errorf("directive = %q, want the effective directive", got[0].Directive)
	}
	if got[0].Document != "https://mathua.com/graph" || got[0].Line != 12 || got[0].Disposition != "report" {
		t.Errorf("parsed report lost a field: %+v", got[0])
	}
}

func TestParseCSPReports_ReportingAPIArray(t *testing.T) {
	body := `[{"type":"csp-violation","body":{"documentURL":"https://mathua.com/learn","effectiveDirective":"style-src-elem","blockedURL":"https://fonts.example/x.css","sourceFile":"https://mathua.com/learn","lineNumber":3,"disposition":"report"}},{"type":"deprecation","body":{}}]`
	got := parseCSPReports([]byte(body))
	if len(got) != 1 {
		t.Fatalf("reports = %d, want only the csp-violation entry", len(got))
	}
	if got[0].Directive != "style-src-elem" || got[0].Blocked != "https://fonts.example/x.css" || got[0].Line != 3 {
		t.Errorf("parsed report = %+v", got[0])
	}
}

func TestParseCSPReports_RejectsGarbageWithoutPanicking(t *testing.T) {
	for _, body := range []string{"", "   ", "not json", `{"csp-report":`, `[{"type":"csp-violation"}]}`, "\x00"} {
		if got := parseCSPReports([]byte(body)); len(got) != 0 {
			t.Errorf("parseCSPReports(%q) = %d reports, want 0", body, len(got))
		}
	}
}

// A public logging endpoint is a write primitive. The cap is what stops it from
// becoming an unbounded one, and 204 is deliberate: an error status invites a
// retry of the same oversized body.
func TestHandleCSPReport_CapsBodyAndAlwaysAccepts(t *testing.T) {
	big := `{"csp-report":{"blocked-uri":"` + strings.Repeat("a", cspReportMaxBody) + `"}}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, cspReportPath, strings.NewReader(big))
	handleCSPReport(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Errorf("status = %d, want 204", rec.Code)
	}
}

func TestHandleCSPReport_RejectsGet(t *testing.T) {
	rec := httptest.NewRecorder()
	handleCSPReport(rec, httptest.NewRequest(http.MethodGet, cspReportPath, nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", rec.Code)
	}
	if rec.Header().Get("Allow") != http.MethodPost {
		t.Errorf("Allow = %q, want POST", rec.Header().Get("Allow"))
	}
}

// The policy without a destination is a report window that collects nothing,
// which is the state the audit found. Both directives have to name the route.
func TestReportOnlyCSP_NamesTheEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/graph", nil)
	req.Host = "mathua.com"
	req.Header.Set("X-Forwarded-Proto", "https")
	ReportOnlyCSP(rec, req, "default-src 'self'")

	policy := rec.Header().Get("Content-Security-Policy-Report-Only")
	if !strings.Contains(policy, "report-uri "+cspReportPath) {
		t.Errorf("policy has no report-uri: %q", policy)
	}
	if got := rec.Header().Get("Reporting-Endpoints"); got != `csp-endpoint="https://mathua.com/api/csp-report"` {
		t.Errorf("Reporting-Endpoints = %q", got)
	}
	if got := rec.Header().Get("Report-To"); !strings.Contains(got, `"url":"https://mathua.com/api/csp-report"`) {
		t.Errorf("Report-To = %q", got)
	}
}

func TestCSPReportingEndpoint_RefusesUnusableHost(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Host = "evil.example/\"x"
	if got := cspReportingEndpoint(req); got != "" {
		t.Errorf("endpoint = %q, want empty for a host that cannot be a URL", got)
	}
}

func TestClipCSP_BoundsAttackerControlledFields(t *testing.T) {
	long := strings.Repeat("x", cspReportMaxField+50)
	got := clipCSP(long)
	if len(got) != cspReportMaxField+3 || !strings.HasSuffix(got, "...") {
		t.Errorf("clipCSP length = %d, want %d", len(got), cspReportMaxField+3)
	}
}
