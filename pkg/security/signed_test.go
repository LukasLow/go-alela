package security

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

const alphaSecret = "secret-key-alpha-0123456789abcdef"
const bravoSecret = "secret-key-bravo-fedcba9876543210"

func TestSignedRustWireFormat(t *testing.T) {
	longKey := make([]byte, 96)
	for i := range longKey {
		longKey[i] = byte(i)
	}

	// Fixed fixtures computed independently from the Rust wire definition.
	// Use a binary payload and a multi-byte purpose to test byte-count framing.
	for _, test := range []struct {
		purpose string
		secret  []byte
		payload []byte
		expiry  uint64
		token   string
	}{
		{
			"Counter|/posts|s1", []byte(alphaSecret), []byte(`{"n":42}`), 2000,
			"v1.2000.eyJuIjo0Mn0.bf1NJon9h44WHuuRmErO9vDUwRYfXBCqMWfDXBcXWLM",
		},
		{
			"empty", []byte(alphaSecret), nil, 2000,
			"v1.2000..3F7i0n49dKegmC7foFpMv27hmGitPOt26olx-WLEK3k",
		},
		{
			"é|東京", longKey, []byte{0, 255, 128, 'A'}, ^uint64(0),
			"v1.18446744073709551615.AP-AQQ.7VGo3pHi1tcHP89wYZ0kzJmdtyEo6HCr0W6WZa7gOME",
		},
	} {
		t.Run(test.purpose, func(t *testing.T) {
			signer, err := SingleSigner(test.secret)
			if err != nil {
				t.Fatal(err)
			}
			if got := signer.SignUntil(test.purpose, test.payload, test.expiry); got != test.token {
				t.Fatalf("signed %q, want %q", got, test.token)
			}
			got, err := signer.VerifyAt(test.purpose, test.token, test.expiry-1)
			if err != nil || !bytes.Equal(got, test.payload) {
				t.Fatalf("verify = %x, %v", got, err)
			}
		})
	}
}

func TestSignedValidationAndRotation(t *testing.T) {
	alpha, err := SingleSigner([]byte(alphaSecret))
	if err != nil {
		t.Fatal(err)
	}
	bravo, err := SingleSigner([]byte(bravoSecret))
	if err != nil {
		t.Fatal(err)
	}
	rotated, err := NewSigner([]byte(bravoSecret), []byte(alphaSecret))
	if err != nil {
		t.Fatal(err)
	}
	old := alpha.SignUntil("state", []byte("a"), 2000)
	newToken := rotated.SignUntil("state", []byte("a"), 2000)
	if newToken != bravo.SignUntil("state", []byte("a"), 2000) {
		t.Fatal("rotation did not sign with the newest secret")
	}
	if got, err := rotated.VerifyAt("state", old, 1999); string(got) != "a" || err != nil {
		t.Fatalf("previous key failed: %q, %v", got, err)
	}

	parts := strings.Split(old, ".")
	for _, test := range []struct {
		purpose string
		token   string
		now     uint64
		want    error
	}{
		{"state", old, 2000, ErrSignedExpired},
		{"different", old, 2000, ErrSignedBadSignature},
		{"state", "v1.1." + parts[2] + "." + parts[3], 2000, ErrSignedBadSignature},
		{"state", "v1.2000.Yg." + parts[3], 1999, ErrSignedBadSignature},
		{"state", "v1.02000.YQ." + parts[3], 1999, ErrSignedMalformed},
		{"state", "v1.+2000.YQ." + parts[3], 1999, ErrSignedMalformed},
		{"state", "v1.18446744073709551616.YQ." + parts[3], 1999, ErrSignedMalformed},
		{"state", "v1.2000.YR." + parts[3], 1999, ErrSignedMalformed},
		{"state", "v1.2000.Y\nQ." + parts[3], 1999, ErrSignedMalformed},
		{"state", "v1.2000.YQ==." + parts[3], 1999, ErrSignedMalformed},
		{"state", "v1.2000.YQ.AAAA", 1999, ErrSignedMalformed},
		{"state", old + ".extra", 1999, ErrSignedMalformed},
		{"state", "v2" + old[2:], 1999, ErrSignedMalformed},
	} {
		if _, err := rotated.VerifyAt(test.purpose, test.token, test.now); !errors.Is(err, test.want) {
			t.Errorf("%q at %d: verify error = %v, want %v", test.token, test.now, err, test.want)
		}
	}
	if _, err := bravo.VerifyAt("state", old, 1999); !errors.Is(err, ErrSignedBadSignature) {
		t.Fatalf("retired key unexpectedly verified: %v", err)
	}
}

func TestSigningKeyValidationAndClock(t *testing.T) {
	if _, err := NewSigner(); !errors.Is(err, ErrNoSigningKeys) {
		t.Fatalf("no keys: %v", err)
	}
	_, err := NewSigner([]byte(alphaSecret), []byte("short"))
	var keyError *SigningKeyError
	if !errors.As(err, &keyError) || keyError.Index != 1 || keyError.Length != 5 {
		t.Fatalf("short key: %v", err)
	}
	signer, err := EphemeralSigner()
	if err != nil {
		t.Fatal(err)
	}
	for _, format := range []string{"%v", "%#v", "%d", "%x", "%s"} {
		if text := fmt.Sprintf(format, *signer); text != "Signer{keys: 1}" {
			t.Fatalf("format %q did not redact keys", format)
		}
	}
	token := signer.Sign("state", []byte("hello"), time.Minute)
	if got, err := signer.Verify("state", token); err != nil || string(got) != "hello" {
		t.Fatalf("clock-based verify = %q, %v", got, err)
	}
	token = signer.Sign("state", nil, 0)
	if _, err := signer.Verify("state", token); !errors.Is(err, ErrSignedExpired) {
		t.Fatalf("zero TTL = %v", err)
	}
}
