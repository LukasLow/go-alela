package security

import (
	"net/http"
	"strings"

	"github.com/LukasLow/go-alela/pkg/session"
)

// Authorize checks a server-established session principal against an
// application policy. A missing or blank principal returns a 401 Failure, and
// a rejected or absent policy returns a 403 Failure. A nil session is anonymous.
// Store the principal only after authentication. Check resource ownership against
// server data and recheck mutable permissions inside the write transaction.
func Authorize(current *session.Session, principalKey string, allows func(principal string) bool) (string, error) {
	if current == nil {
		return "", newFailure(http.StatusUnauthorized, "security/unauthorized", "Authentication is required.")
	}
	principal := current.Get(principalKey)
	if strings.TrimSpace(principal) == "" {
		return "", newFailure(http.StatusUnauthorized, "security/unauthorized", "Authentication is required.")
	}
	if allows == nil || !allows(principal) {
		return "", newFailure(http.StatusForbidden, "security/forbidden", "Access is forbidden.")
	}
	return principal, nil
}
