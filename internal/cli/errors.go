package cli

import (
	"errors"
	"net/http"
	"strings"

	"github.com/hitechcloudvn/hitechcloud-cli/internal/aihub"
	"github.com/hitechcloudvn/hitechcloud-cli/internal/api"
)

// Exit codes. They are part of the public interface; see README.
const (
	ExitOK          = 0
	ExitError       = 1 // generic failure or API error
	ExitUsage       = 2 // invalid command line or missing confirmation
	ExitAuth        = 3 // not logged in, 401 or 403
	ExitNotFound    = 4 // 404
	ExitRateLimited = 5 // 429 or 503 after retries
	ExitNetwork     = 6 // cannot reach the server
)

// ErrNotLoggedIn is returned when no credentials are available.
var ErrNotLoggedIn = errors.New("not logged in: run `hitechcloud login` or set " + EnvToken)

// ErrAborted is returned when the user declines a confirmation.
var ErrAborted = errors.New("aborted")

// UsageError marks command-line mistakes (exit code 2).
type UsageError struct{ Err error }

func (e *UsageError) Error() string { return e.Err.Error() }
func (e *UsageError) Unwrap() error { return e.Err }

// ExitCode maps an error to a process exit code.
func ExitCode(err error) int {
	if err == nil {
		return ExitOK
	}
	var ue *UsageError
	if errors.As(err, &ue) || isCobraUsage(err) {
		return ExitUsage
	}
	if errors.Is(err, ErrNotLoggedIn) {
		return ExitAuth
	}
	var ne *api.NetworkError
	var un *aihub.UnavailableError
	if errors.As(err, &ne) || errors.As(err, &un) {
		return ExitNetwork
	}
	var ae *api.Error
	if errors.As(err, &ae) {
		switch ae.Status {
		case http.StatusUnauthorized, http.StatusForbidden:
			return ExitAuth
		case http.StatusNotFound:
			return ExitNotFound
		case http.StatusTooManyRequests, http.StatusServiceUnavailable:
			return ExitRateLimited
		}
	}
	return ExitError
}

func isCobraUsage(err error) bool {
	msg := err.Error()
	for _, p := range []string{"unknown command", "unknown flag", "unknown shorthand flag", "accepts ", "requires at least", "required flag", "invalid argument"} {
		if strings.Contains(msg, p) {
			return true
		}
	}
	return false
}

// friendly adds a hint to common errors.
func friendly(err error) string {
	msg := err.Error()
	var ae *api.Error
	if errors.As(err, &ae) {
		switch ae.Status {
		case http.StatusUnauthorized:
			return msg + " (token invalid or expired: run `hitechcloud login`)"
		case http.StatusForbidden:
			return msg + " (the token lacks permission for this action)"
		case http.StatusTooManyRequests:
			hint := " (rate limited"
			if ae.RetryAfter != "" {
				hint += ", retry after " + ae.RetryAfter + "s"
			}
			return msg + hint + ")"
		case http.StatusNotFound:
			return msg + " (not found, or the endpoint is not available at this API URL; see --env / --api-url)"
		}
	}
	var ne *api.NetworkError
	if errors.As(err, &ne) {
		return msg + " (check your network, or the API URL with --api-url / " + EnvAPIURL + ")"
	}
	return msg
}
