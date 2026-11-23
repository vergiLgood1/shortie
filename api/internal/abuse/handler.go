package abuse

import (
	"encoding/json"
	"errors"
	"html/template"
	"net/http"
	"strings"
)

type handler struct {
	svc  *Service
	page *template.Template
}

// NewHandler serves the report page and the report endpoint. The page is a
// plain form so it works without JavaScript; the endpoint also accepts JSON for
// scripted reports.
func NewHandler(svc *Service) http.Handler {
	h := &handler{svc: svc, page: template.Must(template.New("report").Parse(reportPage))}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /report", h.form)
	mux.HandleFunc("POST /api/v1/report", h.submit)
	return mux
}

func (h *handler) form(w http.ResponseWriter, r *http.Request) {
	setPageHeaders(w)
	w.WriteHeader(http.StatusOK)
	_ = h.page.Execute(w, nil)
}

func (h *handler) submit(w http.ResponseWriter, r *http.Request) {
	jsonRequest := strings.HasPrefix(r.Header.Get("Content-Type"), "application/json")

	in, ok := readReport(w, r, jsonRequest)
	if !ok {
		return
	}

	err := h.svc.Report(r.Context(), in)
	switch {
	case errors.Is(err, ErrInvalidInput):
		if jsonRequest {
			writeJSONError(w, http.StatusBadRequest, "invalid_report", "slug and a reason of 3 to 1000 characters are required")
			return
		}
		h.message(w, http.StatusBadRequest, "Report not sent", "Fill in the link slug and a reason of at least 3 characters.")
		return
	case errors.Is(err, ErrNotFound):
		if jsonRequest {
			writeJSONError(w, http.StatusNotFound, "not_found", "link not found")
			return
		}
		h.message(w, http.StatusNotFound, "Link not found", "This short link does not exist or has been disabled.")
		return
	case err != nil:
		if jsonRequest {
			writeJSONError(w, http.StatusInternalServerError, "internal", "could not store the report")
			return
		}
		h.message(w, http.StatusInternalServerError, "Report not stored", "Something went wrong. Please try again later.")
		return
	}

	if jsonRequest {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"status":"accepted"}`))
		return
	}
	h.message(w, http.StatusOK, "Report received", "Thanks. A human reads every report before acting on it.")
}

func readReport(w http.ResponseWriter, r *http.Request, jsonRequest bool) (ReportInput, bool) {
	if jsonRequest {
		var body struct {
			Slug          string `json:"slug"`
			Reason        string `json:"reason"`
			ReporterEmail string `json:"reporter_email"`
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
			return ReportInput{}, false
		}
		return ReportInput{Slug: body.Slug, Reason: body.Reason, ReporterEmail: body.ReporterEmail}, true
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := r.ParseForm(); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_form", "could not read the form")
		return ReportInput{}, false
	}
	return ReportInput{
		Slug:          r.PostFormValue("slug"),
		Reason:        r.PostFormValue("reason"),
		ReporterEmail: r.PostFormValue("reporter_email"),
	}, true
}

func (h *handler) message(w http.ResponseWriter, status int, title, body string) {
	setPageHeaders(w)
	w.WriteHeader(status)
	_ = h.page.Execute(w, map[string]string{"Title": title, "Body": body})
}

func setPageHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'self'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "same-origin")
}

func writeJSONError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{"code": code, "message": message},
	})
}

const reportPage = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Report a link</title>
</head>
<body>
<main>
<h1>{{if .Title}}{{.Title}}{{else}}Report a link{{end}}</h1>
{{if .Body}}<p>{{.Body}}</p>{{else}}
<p>Shortie is a small independent URL shortener. If a link points to malware,
phishing, or anything else that should not be public, say so here.</p>
<form method="post" action="/api/v1/report">
<p><label for="slug">Short link slug</label><br>
<input id="slug" name="slug" required minlength="1" maxlength="32" autocomplete="off"></p>
<p><label for="reason">What is wrong with it</label><br>
<textarea id="reason" name="reason" required minlength="3" maxlength="1000" rows="5"></textarea></p>
<p><label for="reporter_email">Your email (optional, only if we need to follow up)</label><br>
<input id="reporter_email" name="reporter_email" type="email" maxlength="254" autocomplete="email"></p>
<button type="submit">Send report</button>
</form>
{{end}}
<p><a href="/">Back to Shortie</a></p>
</main>
</body>
</html>
`
