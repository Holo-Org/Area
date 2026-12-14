package api

import (
	"encoding/json"
	"log/slog"
	"mime"
	"net/http"
)

// ReportsPath is where browsers send the reports of a Content-Security-Policy
// that names it, in either of the two formats browsers use: the legacy
// report-uri one, and the Reporting API's that report-to sends.
const ReportsPath = "/csp-reports"

// MaxReportBytes caps a report's body, which carries one policy and short
// excerpts; a larger body is answered 413.
const MaxReportBytes = 16 << 10

type violation struct {
	Document    string
	Blocked     string
	Directive   string
	Disposition string
	Source      string
	Line        int
	Column      int
	Sample      string
}

type legacyReport struct {
	Body struct {
		DocumentURI        string `json:"document-uri"`
		BlockedURI         string `json:"blocked-uri"`
		EffectiveDirective string `json:"effective-directive"`
		ViolatedDirective  string `json:"violated-directive"`
		Disposition        string `json:"disposition"`
		SourceFile         string `json:"source-file"`
		LineNumber         int    `json:"line-number"`
		ColumnNumber       int    `json:"column-number"`
		ScriptSample       string `json:"script-sample"`
	} `json:"csp-report"`
}

type reportingAPIReport struct {
	Type string `json:"type"`
	Body struct {
		DocumentURL        string `json:"documentURL"`
		BlockedURL         string `json:"blockedURL"`
		EffectiveDirective string `json:"effectiveDirective"`
		Disposition        string `json:"disposition"`
		SourceFile         string `json:"sourceFile"`
		LineNumber         int    `json:"lineNumber"`
		ColumnNumber       int    `json:"columnNumber"`
		Sample             string `json:"sample"`
	} `json:"body"`
}

// cspReports logs each violation a browser reports and answers 204. The body is
// whatever a page's visitor sends, so it is only ever logged as data, through
// the structured logger.
func cspReports(log *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		var violations []violation
		switch mediaType {
		case "application/csp-report":
			var report legacyReport
			if err := json.NewDecoder(r.Body).Decode(&report); err != nil {
				http.Error(w, "malformed report", http.StatusBadRequest)
				return
			}
			b := report.Body
			directive := b.EffectiveDirective
			if directive == "" {
				directive = b.ViolatedDirective
			}
			violations = append(violations, violation{
				b.DocumentURI, b.BlockedURI, directive, b.Disposition,
				b.SourceFile, b.LineNumber, b.ColumnNumber, b.ScriptSample,
			})
		case "application/reports+json":
			var reports []reportingAPIReport
			if err := json.NewDecoder(r.Body).Decode(&reports); err != nil {
				http.Error(w, "malformed report", http.StatusBadRequest)
				return
			}
			for _, report := range reports {
				if report.Type != "csp-violation" {
					continue
				}
				b := report.Body
				violations = append(violations, violation{
					b.DocumentURL, b.BlockedURL, b.EffectiveDirective, b.Disposition,
					b.SourceFile, b.LineNumber, b.ColumnNumber, b.Sample,
				})
			}
		default:
			http.Error(w, "unsupported report type", http.StatusUnsupportedMediaType)
			return
		}

		for _, v := range violations {
			log.Warn("csp violation",
				"request_id", RequestID(r.Context()),
				"document", v.Document,
				"blocked", v.Blocked,
				"directive", v.Directive,
				"disposition", v.Disposition,
				"source", v.Source,
				"line", v.Line,
				"column", v.Column,
				"sample", v.Sample,
			)
		}
		w.WriteHeader(http.StatusNoContent)
	})
}
