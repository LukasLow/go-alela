//go:build alela

package routes

import (
	"bytes"
	"encoding/json"
	"errors"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/LukasLow/go-alela/pkg/security"
	"github.com/LukasLow/go-alela/pkg/session"
)

type sample struct {
	Name, Email string
	UploadBytes int
}

var labSessions = sync.OnceValues(func() (*security.Sessions, error) {
	return security.SecureSessions(session.Options{TTL: 30 * time.Minute, MaxSessions: 256})
})

var sampleSchema = security.Schema[sample]{
	Rules: []security.Rule{
		{Name: "name", Required: true, MaxRunes: 80},
		{Name: "email", Kind: security.Email, Required: true, MaxRunes: 254},
		{Name: "secret", Required: true, Secret: true, MaxRunes: 96},
		{Name: "upload", Kind: security.File, UploadTypes: []string{"image/png", "image/jpeg"}},
	},
	Decode: func(f security.Fields) sample {
		file, _ := f.File("upload")
		return sample{Name: f.Text("name"), Email: f.Text("email"), UploadBytes: file.Size()}
	},
}

var logoutSchema = security.Schema[struct{}]{Decode: func(security.Fields) struct{} { return struct{}{} }}

func labSession(w http.ResponseWriter, r *http.Request, action func(http.ResponseWriter, *http.Request, *session.Session)) {
	manager, err := labSessions()
	if err != nil {
		security.WriteError(w, err)
		return
	}
	manager.Middleware(http.HandlerFunc(func(out http.ResponseWriter, request *http.Request) {
		current, _ := session.From(request)
		action(out, request, current)
	})).ServeHTTP(w, r)
}

func showLab(w http.ResponseWriter, r *http.Request, s *session.Session) {
	renderLab(w, r, s, nil)
}

func saveSample(w http.ResponseWriter, r *http.Request, s *session.Session) {
	input, err := security.ParseForm(r, sampleSchema, security.FormLimits{Multipart: true})
	if err != nil {
		var invalid *security.FormState
		if errors.As(err, &invalid) {
			if acceptsJSON(r) {
				security.WriteValidationJSON(w, invalid)
			} else {
				renderLab(w, r, s, invalid)
			}
			return
		}
		security.WriteError(w, err)
		return
	}
	if err := s.Rotate(); err != nil {
		security.WriteError(w, err)
		return
	}
	s.Set("name", input.Name)
	s.Set("email", input.Email)
	s.Set("size", strconv.Itoa(input.UploadBytes))
	security.RotateCSRF(w)
	finishLab(w, r)
}

func logoutLab(w http.ResponseWriter, r *http.Request, s *session.Session) {
	if _, err := security.ParseForm(r, logoutSchema, security.FormLimits{}); err != nil {
		security.WriteError(w, err)
		return
	}
	s.Logout()
	security.ClearCSRF(w)
	finishLab(w, r)
}

func acceptsJSON(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept"), "application/json")
}

func finishLab(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if acceptsJSON(r) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]string{"redirect": "/"})
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

type labView struct {
	CSRF, Name, Email, Size string
	Values                  map[string]string
	Errors                  map[string][]string
	LogoutOnly              bool
}

func renderLab(w http.ResponseWriter, r *http.Request, s *session.Session, invalid *security.FormState) {
	token, err := security.CSRFToken(w, r)
	if err != nil {
		security.WriteError(w, err)
		return
	}
	model := labView{CSRF: token, Name: s.Get("name"), Email: s.Get("email"), Size: s.Get("size"), LogoutOnly: r.URL.Path == "/logout"}
	status := http.StatusOK
	if invalid != nil {
		model.Values, model.Errors = invalid.Values, invalid.Errors
		status = http.StatusUnprocessableEntity
	}
	var body bytes.Buffer
	if err := labPage.Execute(&body, model); err != nil {
		security.WriteError(w, err)
		return
	}
	w.Header().Set("X-Robots-Tag", "noindex")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "private, no-store")
	w.WriteHeader(status)
	_, _ = w.Write(body.Bytes())
}

var labPage = template.Must(template.New("lab").Parse(`<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta name="description" content="Try protected forms, uploads and sessions locally with Alela.">
  <title>Alela Security Lab</title>
  <link rel="icon" href="/static/favicon.svg">
  <link rel="stylesheet" href="/static/lab.css">
</head>
<body>
  <a class="skip" href="#main">Skip to content</a>
  <main id="main">
    <header>
      <p class="brand">Alela</p>
      {{if .LogoutOnly}}<h1>End the demo session</h1>{{else}}<h1>Security Lab</h1>{{end}}
      <p>Try protected forms and browser sessions with fictional data.</p>
    </header>
    {{if .Name}}
    <section class="summary" aria-labelledby="summary-heading">
      <h2 id="summary-heading">Current session</h2>
      <dl>
        <div><dt>Name</dt><dd id="saved-name">{{.Name}}</dd></div>
        <div><dt>Email</dt><dd>{{.Email}}</dd></div>
        <div><dt>Uploaded</dt><dd>{{.Size}} bytes</dd></div>
      </dl>
    </section>
    {{end}}
    {{if not .LogoutOnly}}
    <section class="panel" aria-labelledby="sample-heading">
      <h2 id="sample-heading">Save a sample profile</h2>
      {{if .Errors}}<p class="error" role="alert">Review the marked fields and try again.</p>{{end}}
      <form id="sample" method="post" action="/" enctype="multipart/form-data">
        <input type="hidden" name="_csrf" value="{{.CSRF}}">
        <div class="fields">
          <div class="field">
            <label for="name">Name</label>
            <input id="name" name="name" placeholder="River" value="{{index .Values "name"}}" required maxlength="80" aria-describedby="name-error"{{if index .Errors "name"}} aria-invalid="true"{{end}}>
            <p class="error" id="name-error">{{range index .Errors "name"}}{{.}}{{end}}</p>
          </div>
          <div class="field">
            <label for="email">Email</label>
            <input type="email" id="email" name="email" placeholder="river@example.test" value="{{index .Values "email"}}" required maxlength="254" aria-describedby="email-error"{{if index .Errors "email"}} aria-invalid="true"{{end}}>
            <p class="error" id="email-error">{{range index .Errors "email"}}{{.}}{{end}}</p>
          </div>
        </div>
        <div class="field">
          <label for="secret">Throwaway word</label>
          <input type="password" id="secret" name="secret" required maxlength="96" autocomplete="off" aria-describedby="secret-help secret-error"{{if index .Errors "secret"}} aria-invalid="true"{{end}}>
          <p class="help" id="secret-help">Use a fictional word. The demo discards it after validation.</p>
          <p class="error" id="secret-error">{{range index .Errors "secret"}}{{.}}{{end}}</p>
        </div>
        <div class="field">
          <label for="upload">Image <span>(optional)</span></label>
          <input type="file" id="upload" name="upload" accept="image/png,image/jpeg" aria-describedby="upload-help upload-error"{{if index .Errors "upload"}} aria-invalid="true"{{end}}>
          <p class="help" id="upload-help">PNG or JPEG, up to 32 KiB. Only the byte count is saved.</p>
          <p class="error" id="upload-error">{{range index .Errors "upload"}}{{.}}{{end}}</p>
        </div>
        <button type="submit">Save sample</button>
      </form>
    </section>
    {{end}}
    <form id="logout" method="post" action="/logout">
      <input type="hidden" name="_csrf" value="{{.CSRF}}">
      {{if .LogoutOnly}}<a href="/">Back to the lab</a>{{end}}
      <button class="secondary" type="submit">Clear session</button>
    </form>
  </main>
</body>
</html>`))
