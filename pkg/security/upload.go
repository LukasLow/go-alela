package security

import (
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"path"
	"strings"
)

// Upload is one bounded file part. Each name is display data, never a path for storage.
type Upload struct {
	filename string
	detected string
	claimed  string
	data     []byte
}

func (u Upload) Filename() string    { return u.filename }
func (u Upload) ContentType() string { return u.detected }
func (u Upload) Size() int           { return len(u.data) }

// Bytes returns a copy owned by the caller.
func (u Upload) Bytes() []byte { return append([]byte(nil), u.data...) }

func makeUpload(filename, contentType string, data []byte) Upload {
	filename = path.Base(strings.ReplaceAll(filename, "\\", "/"))
	var name strings.Builder
	for _, r := range filename {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == '.' {
			name.WriteRune(r)
		} else if r == ' ' {
			name.WriteByte('_')
		}
		if name.Len() == 120 {
			break
		}
	}
	safe := strings.Trim(name.String(), ".")
	if safe == "" {
		safe = "upload"
	}
	claimed, _, _ := mime.ParseMediaType(contentType)
	detected, _, _ := mime.ParseMediaType(http.DetectContentType(data))
	return Upload{filename: safe, detected: detected, claimed: claimed, data: data}
}

func (u Upload) allowed(types []string) bool {
	if u.claimed != "" && u.claimed != "application/octet-stream" && u.claimed != u.detected {
		return false
	}
	for _, media := range types {
		if media == u.detected || strings.HasSuffix(media, "/*") && strings.HasPrefix(u.detected, strings.TrimSuffix(media, "*")) {
			return true
		}
	}
	return false
}

func multipartError(err error) error {
	switch {
	case err == io.EOF:
		return nil
	case errors.Is(err, multipart.ErrMessageTooLarge):
		return bodyTooLarge()
	default:
		return invalidForm()
	}
}
