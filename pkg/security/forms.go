package security

import (
	"bytes"
	"encoding/json"
	"errors"
	"mime"
	"mime/multipart"
	"net/http"
	"net/mail"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// FieldKind configures the type a validated field exposes.
type FieldKind uint8

const (
	Text FieldKind = iota
	Email
	Integer
	Checkbox
	File
)

// Rule declares accepted data for one field.
type Rule struct {
	Name        string
	Kind        FieldKind
	Required    bool
	Secret      bool
	MinRunes    int
	MaxRunes    int
	Pattern     *regexp.Regexp
	Choices     []string
	UploadTypes []string
}

// FormLimits caps the raw body and each decoded item.
type FormLimits struct {
	Multipart     bool
	MaxBodyBytes  int64
	MaxFieldBytes int64
	MaxFileBytes  int64
	MaxFields     int
	MaxFiles      int
}

// Schema converts validated fields to an application-owned type.
type Schema[T any] struct {
	Rules  []Rule
	Decode func(Fields) T
}

// Fields exposes values that have passed their declared rules. An optional
// field that was omitted yields its zero value.
type Fields struct {
	text map[string]string
	ints map[string]int64
	bool map[string]bool
	file map[string]Upload
}

func (f Fields) Text(name string) string  { return f.text[name] }
func (f Fields) Int(name string) int64    { return f.ints[name] }
func (f Fields) Checked(name string) bool { return f.bool[name] }
func (f Fields) File(name string) (Upload, bool) {
	upload, ok := f.file[name]
	return upload, ok
}

// FormState exposes values safe to redisplay and errors for accessible forms.
// Secret and file fields never populate Values.
type FormState struct {
	Values map[string]string   `json:"values"`
	Errors map[string][]string `json:"errors"`
}

func (*FormState) Error() string { return "form/validation-failed" }

// WriteValidationJSON replies with a structured 422 response.
func WriteValidationJSON(w http.ResponseWriter, state *FormState) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusUnprocessableEntity)
	_ = json.NewEncoder(w).Encode(state)
}

type payload struct {
	text map[string][]string
	file map[string][]Upload
}

// ParseForm requires a same-origin POST and valid CSRF token, bounds all reads,
// and runs the field rules before passing typed values to Schema.Decode.
// Client-side field failures are returned as *FormState.
func ParseForm[T any](r *http.Request, schema Schema[T], limits FormLimits) (T, error) {
	var zero T
	if r.Method != http.MethodPost {
		return zero, newFailure(http.StatusMethodNotAllowed, "form/method", "Expected POST.")
	}
	if err := sameOrigin(r, true); err != nil {
		return zero, err
	}
	if schema.Decode == nil || !validRules(schema.Rules) {
		return zero, errors.New("security: invalid form schema")
	}
	if len(r.Header.Values("Content-Type")) != 1 {
		return zero, unsupportedForm()
	}
	media, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/x-www-form-urlencoded" && (media != "multipart/form-data" || !limits.Multipart) {
		return zero, unsupportedForm()
	}
	limits = normalizedFormLimits(limits)
	if media == "application/x-www-form-urlencoded" {
		if charset := params["charset"]; charset != "" && !strings.EqualFold(charset, "utf-8") {
			return zero, unsupportedForm()
		}
		limits.MaxBodyBytes = min(limits.MaxBodyBytes, DefaultMaxBodyBytes)
	}
	if r.ContentLength > limits.MaxBodyBytes {
		return zero, bodyTooLarge()
	}
	cookie, header, csrf := csrfCookieAndHeader(r)
	if csrf != nil {
		return zero, csrf
	}
	if r.Body == nil {
		return zero, invalidForm()
	}
	body, err := readLimited(r.Body, limits.MaxBodyBytes)
	if err != nil {
		return zero, err
	}
	fields := payload{map[string][]string{}, map[string][]Upload{}}
	if media == "multipart/form-data" {
		err = fields.readMultipart(body, params["boundary"], limits)
	} else {
		err = fields.readURLEncoded(body, limits)
	}
	if err != nil {
		return zero, err
	}
	if err := verifyCSRFField(cookie, header, fields.text[CSRFField]); err != nil {
		return zero, err
	}
	validated, invalid := validateFields(schema.Rules, fields)
	if len(invalid.Errors) > 0 {
		return zero, invalid
	}
	return schema.Decode(validated), nil
}

func validRules(rules []Rule) bool {
	seen := map[string]bool{}
	for _, r := range rules {
		if r.Name == "" || r.Name == CSRFField || seen[r.Name] || r.Kind > File ||
			r.MinRunes < 0 || r.MaxRunes < 0 || r.MaxRunes > 0 && r.MinRunes > r.MaxRunes ||
			r.Kind == File && len(r.UploadTypes) == 0 {
			return false
		}
		seen[r.Name] = true
	}
	return true
}

func normalizedFormLimits(l FormLimits) FormLimits {
	if l.MaxBodyBytes <= 0 {
		l.MaxBodyBytes = DefaultMaxBodyBytes
	}
	if l.MaxFieldBytes <= 0 {
		l.MaxFieldBytes = 8 << 10
	}
	if l.MaxFileBytes <= 0 {
		l.MaxFileBytes = 32 << 10
	}
	if l.MaxFields <= 0 {
		l.MaxFields = 32
	}
	if l.MaxFiles <= 0 {
		l.MaxFiles = 1
	}
	return l
}

func unsupportedForm() *Failure {
	return newFailure(http.StatusUnsupportedMediaType, "security/unsupported-media-type", "Unsupported form content type.")
}

func invalidForm() *Failure {
	return newFailure(http.StatusBadRequest, "form/bad-request", "Malformed form data.")
}

func (p *payload) readURLEncoded(body []byte, l FormLimits) error {
	count := 0
	for encoded := range strings.SplitSeq(string(body), "&") {
		if encoded == "" {
			continue
		}
		count++
		if count > l.MaxFields {
			return bodyTooLarge()
		}
		key, value, _ := strings.Cut(encoded, "=")
		name, kerr := url.QueryUnescape(key)
		text, verr := url.QueryUnescape(value)
		if kerr != nil || verr != nil || name == "" || !utf8.ValidString(name) || !utf8.ValidString(text) {
			return invalidForm()
		}
		if int64(len(name)) > l.MaxFieldBytes || int64(len(text)) > l.MaxFieldBytes {
			return bodyTooLarge()
		}
		p.text[name] = append(p.text[name], text)
	}
	return nil
}

func (p *payload) readMultipart(body []byte, boundary string, l FormLimits) error {
	if boundary == "" || len(boundary) > 70 {
		return invalidForm()
	}
	reader := multipart.NewReader(bytes.NewReader(body), boundary)
	for fields, files := 0, 0; ; {
		part, err := reader.NextRawPart()
		if err != nil {
			return multipartError(err)
		}
		disposition, params, err := mime.ParseMediaType(part.Header.Get("Content-Disposition"))
		if err != nil || disposition != "form-data" || len(part.Header.Values("Content-Disposition")) != 1 ||
			len(part.Header.Values("Content-Type")) > 1 || len(part.Header.Values("Content-Transfer-Encoding")) != 0 {
			return invalidForm()
		}
		name := params["name"]
		if name == "" || !utf8.ValidString(name) {
			return invalidForm()
		}
		if int64(len(name)) > l.MaxFieldBytes {
			return bodyTooLarge()
		}
		if filename, file := params["filename"]; file {
			if name == CSRFField {
				return csrfError()
			}
			files++
			if files > l.MaxFiles {
				return bodyTooLarge()
			}
			data, err := readLimited(part, l.MaxFileBytes)
			if err != nil {
				return err
			}
			if filename != "" || len(data) > 0 {
				p.file[name] = append(p.file[name], makeUpload(filename, part.Header.Get("Content-Type"), data))
			}
		} else {
			fields++
			if fields > l.MaxFields {
				return bodyTooLarge()
			}
			data, err := readLimited(part, l.MaxFieldBytes)
			if err != nil {
				return err
			}
			if !utf8.Valid(data) {
				return invalidForm()
			}
			p.text[name] = append(p.text[name], string(data))
		}
	}
}

func validateFields(rules []Rule, raw payload) (Fields, *FormState) {
	typed := Fields{map[string]string{}, map[string]int64{}, map[string]bool{}, map[string]Upload{}}
	state := &FormState{Values: map[string]string{}, Errors: map[string][]string{}}
	for _, rule := range rules {
		texts := raw.text[rule.Name]
		files := raw.file[rule.Name]
		if len(texts)+len(files) > 1 || rule.Kind == File && len(texts) > 0 || rule.Kind != File && len(files) > 0 {
			state.Errors[rule.Name] = []string{"Send one value of the expected type."}
			continue
		}
		text := ""
		if len(texts) == 1 {
			text = texts[0]
			if !rule.Secret {
				state.Values[rule.Name] = text
			}
		}
		if message := validateField(rule, text, files, typed); message != "" {
			state.Errors[rule.Name] = []string{message}
		}
	}
	return typed, state
}

func validateField(rule Rule, text string, files []Upload, fields Fields) string {
	if rule.Kind == File {
		if len(files) == 0 {
			if rule.Required {
				return "Choose a file."
			}
			return ""
		}
		upload := files[0]
		if !upload.allowed(rule.UploadTypes) {
			return "File type is not allowed."
		}
		fields.file[rule.Name] = upload
		return ""
	}
	if rule.Kind == Checkbox {
		switch text {
		case "on", "true", "1":
			fields.bool[rule.Name] = true
		case "", "false", "0":
			if rule.Required {
				return "Select this checkbox."
			}
		default:
			return "Enter a checkbox value."
		}
		return ""
	}
	if strings.TrimSpace(text) == "" {
		if rule.Required {
			return "Enter a value."
		}
		return ""
	}
	runes := utf8.RuneCountInString(text)
	if runes < rule.MinRunes || rule.MaxRunes > 0 && runes > rule.MaxRunes {
		return "Check this value’s length."
	}
	if rule.Pattern != nil && !rule.Pattern.MatchString(text) {
		return "Check this value’s format."
	}
	if len(rule.Choices) > 0 {
		allowed := false
		for _, choice := range rule.Choices {
			allowed = allowed || choice == text
		}
		if !allowed {
			return "Choose an allowed value."
		}
	}
	switch rule.Kind {
	case Integer:
		value, err := strconv.ParseInt(text, 10, 64)
		if err != nil {
			return "Enter an integer."
		}
		fields.ints[rule.Name] = value
	case Email:
		address, err := mail.ParseAddress(text)
		if err != nil || address.Address != text || !strings.Contains(strings.SplitN(text, "@", 2)[1], ".") {
			return "Enter a valid email address."
		}
		fields.text[rule.Name] = text
	case Text:
		fields.text[rule.Name] = text
	}
	return ""
}
