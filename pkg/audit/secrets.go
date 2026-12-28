package audit

import (
	"bytes"
	"errors"
	"io"
	"os"
	"regexp"
)

var (
	envName    = regexp.MustCompile(`^[A-Za-z_][A-Za-z_0-9]*$`)
	credential = regexp.MustCompile(`-----BEGIN (?:OPENSSH |RSA |EC |DSA |ENCRYPTED )?PRIVATE KEY-----[\r\n]+[A-Za-z0-9+/=]{32,}|\bgh[pousr]_[A-Za-z0-9]{36}\b|\bgithub_pat_[A-Za-z0-9_]{50,}\b|\bxox[baprs]-[0-9]{8,}-[0-9]{8,}-[A-Za-z0-9-]{15,}\b|\b(?:sk|rk)_live_[A-Za-z0-9]{20,}\b`)
)

type secretSet [][]byte

func environment(names []string) (secretSet, error) {
	secrets := make(secretSet, 0, len(names))
	for _, name := range names {
		if !envName.MatchString(name) {
			return nil, errors.New("audit: invalid secret environment variable name")
		}
		value, ok := os.LookupEnv(name)
		if !ok || value == "" {
			return nil, errors.New("audit: a requested secret environment variable is unset or empty")
		}
		secrets = append(secrets, []byte(value))
	}
	return secrets, nil
}

func (s secretSet) matches(data []byte) bool {
	for _, secret := range s {
		if bytes.Contains(data, secret) {
			return true
		}
	}
	return false
}

// CheckArtifact searches a generated binary for the requested environment
// values. It reports a generic failure and never prints any matching value.
func CheckArtifact(path string, secretEnv []string) error {
	if len(secretEnv) == 0 {
		return nil
	}
	secrets, err := environment(secretEnv)
	if err != nil {
		return err
	}
	file, err := os.Open(path)
	if err != nil {
		return errors.New("audit: could not open the release artifact")
	}
	defer file.Close()
	found, err := secrets.in(file)
	if err != nil {
		return errors.New("audit: could not read the release artifact")
	}
	if found {
		return errors.New("audit: a configured secret was found in the release artifact")
	}
	return nil
}

func (s secretSet) in(r io.Reader) (bool, error) {
	if len(s) == 0 {
		return false, nil
	}
	overlap := 0
	for _, secret := range s {
		overlap = max(overlap, len(secret)-1)
	}
	buffer := make([]byte, 32*1024+overlap)
	carry := 0
	for {
		n, err := r.Read(buffer[carry:])
		end := carry + n
		if s.matches(buffer[:end]) {
			return true, nil
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				return false, nil
			}
			return false, err
		}
		carry = min(end, overlap)
		copy(buffer[:carry], buffer[end-carry:end])
	}
}

// Redact applies the audit's diagnostic policy to failures that occur while
// staging release inputs, before a checker has been constructed.
func (o Options) Redact(err error) error {
	if err == nil {
		return nil
	}
	secrets, envErr := environment(o.SecretEnv)
	if envErr != nil {
		return envErr
	}
	return redact(err, secrets)
}
