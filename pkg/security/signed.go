package security

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// MinSecretLen is the minimum signing secret length in bytes.
const MinSecretLen = 32

const signedVersion = "v1"
const signedKeyContext = "alela/signed/v1"

var (
	// ErrNoSigningKeys reports that a signer was configured without a secret.
	ErrNoSigningKeys = errors.New("security/signed-key: at least one secret is required")
	// ErrSignedMalformed reports invalid token syntax or encoding.
	ErrSignedMalformed = errors.New("security/signed-malformed: token is malformed")
	// ErrSignedBadSignature reports that the token did not verify for this purpose.
	ErrSignedBadSignature = errors.New("security/signed-bad-signature: signature does not match")
	// ErrSignedExpired reports that a correctly signed token reached its expiry.
	ErrSignedExpired = errors.New("security/signed-expired: token has expired")
)

// SigningKeyError reports the index and length of a signing secret that is too short.
type SigningKeyError struct {
	Index  int
	Length int
}

func (e *SigningKeyError) Error() string {
	return fmt.Sprintf("security/signed-key: secret #%d is %d bytes; at least %d required", e.Index, e.Length, MinSecretLen)
}

// Signer signs and verifies readable, expiring, purpose-bound tokens.
// Build one with NewSigner or EphemeralSigner before using it.
type Signer struct {
	keys [][sha256.Size]byte
}

// Format prints only the number of derived keys.
func (s Signer) Format(f fmt.State, _ rune) {
	fmt.Fprintf(f, "Signer{keys: %d}", len(s.keys))
}

// NewSigner derives keys from secrets supplied newest first. The first secret
// signs tokens, and every configured secret can verify tokens.
func NewSigner(secrets ...[]byte) (*Signer, error) {
	if len(secrets) == 0 {
		return nil, ErrNoSigningKeys
	}
	keys := make([][sha256.Size]byte, 0, len(secrets))
	for index, secret := range secrets {
		if len(secret) < MinSecretLen {
			return nil, &SigningKeyError{Index: index, Length: len(secret)}
		}
		keys = append(keys, signedMAC(secret, []byte(signedKeyContext)))
	}
	return &Signer{keys: keys}, nil
}

// SingleSigner builds a signer from one secret.
func SingleSigner(secret []byte) (*Signer, error) {
	return NewSigner(secret)
}

// EphemeralSigner builds a signer with a fresh process-local secret.
func EphemeralSigner() (*Signer, error) {
	var secret [MinSecretLen]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return nil, err
	}
	return SingleSigner(secret[:])
}

// Sign signs payload for purpose until ttl has elapsed. Lifetime has whole
// second precision. A nonpositive duration produces an already-expired token.
func (s *Signer) Sign(purpose string, payload []byte, ttl time.Duration) string {
	expires := signedUnixNow()
	if ttl > 0 {
		expires += uint64(ttl / time.Second)
	}
	return s.SignUntil(purpose, payload, expires)
}

// SignUntil signs payload for purpose with the given exclusive Unix expiry.
func (s *Signer) SignUntil(purpose string, payload []byte, expires uint64) string {
	if s == nil || len(s.keys) == 0 {
		panic("security/signed-key: signer is uninitialized")
	}
	mac := signedMAC(s.keys[0][:], signedInput(purpose, expires, payload))
	return signedVersion + "." + strconv.FormatUint(expires, 10) + "." +
		base64.RawURLEncoding.EncodeToString(payload) + "." + base64.RawURLEncoding.EncodeToString(mac[:])
}

// Verify validates a token for purpose against the current system clock.
func (s *Signer) Verify(purpose, token string) ([]byte, error) {
	return s.VerifyAt(purpose, token, signedUnixNow())
}

// VerifyAt validates a token for purpose at the given Unix time in seconds.
func (s *Signer) VerifyAt(purpose, token string, now uint64) ([]byte, error) {
	parts := strings.SplitN(token, ".", 5)
	if len(parts) != 4 || parts[0] != signedVersion {
		return nil, ErrSignedMalformed
	}
	expires, ok := signedExpiry(parts[1])
	if !ok || len(parts[3]) != base64.RawURLEncoding.EncodedLen(sha256.Size) {
		return nil, ErrSignedMalformed
	}
	payload, payloadErr := decodeSignedField(parts[2])
	mac, macErr := decodeSignedField(parts[3])
	if payloadErr != nil || macErr != nil || len(mac) != sha256.Size {
		return nil, ErrSignedMalformed
	}
	if s == nil {
		return nil, ErrSignedBadSignature
	}

	input := signedInput(purpose, expires, payload)
	valid := false
	for _, key := range s.keys {
		expected := signedMAC(key[:], input)
		matches := hmac.Equal(expected[:], mac)
		valid = valid || matches
	}
	if !valid {
		return nil, ErrSignedBadSignature
	}
	if now >= expires {
		return nil, ErrSignedExpired
	}
	return payload, nil
}

func signedMAC(key, input []byte) [sha256.Size]byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write(input)
	return [sha256.Size]byte(mac.Sum(nil))
}

func signedInput(purpose string, expires uint64, payload []byte) []byte {
	input := make([]byte, 0, len(signedVersion)+24+len(purpose)+len(payload))
	input = append(input, signedVersion...)
	input = binary.BigEndian.AppendUint64(input, uint64(len(purpose)))
	input = append(input, purpose...)
	input = binary.BigEndian.AppendUint64(input, expires)
	input = binary.BigEndian.AppendUint64(input, uint64(len(payload)))
	return append(input, payload...)
}

func signedExpiry(text string) (uint64, bool) {
	if text == "" || len(text) > 1 && text[0] == '0' {
		return 0, false
	}
	for i := range len(text) {
		if text[i] < '0' || text[i] > '9' {
			return 0, false
		}
	}
	expires, err := strconv.ParseUint(text, 10, 64)
	return expires, err == nil
}

func decodeSignedField(text string) ([]byte, error) {
	// Go's decoder skips line breaks even in strict mode.
	if strings.ContainsAny(text, "\r\n") {
		return nil, ErrSignedMalformed
	}
	return base64.RawURLEncoding.Strict().DecodeString(text)
}

func signedUnixNow() uint64 {
	return uint64(max(0, time.Now().Unix()))
}
