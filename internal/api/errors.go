package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

// Error is a non-2xx response from the API.
type Error struct {
	Status     int
	Message    string
	RetryAfter string
	Body       []byte
}

func (e *Error) Error() string {
	msg := e.Message
	if msg == "" {
		msg = http.StatusText(e.Status)
	}
	return fmt.Sprintf("API error %d: %s", e.Status, msg)
}

// NetworkError wraps a transport failure (DNS, TLS, timeout, refused).
type NetworkError struct {
	URL string
	Err error
}

func (e *NetworkError) Error() string {
	return fmt.Sprintf("cannot reach %s: %v", e.URL, e.Err)
}

func (e *NetworkError) Unwrap() error { return e.Err }

// IsStatus reports whether err is an *Error with the given status.
func IsStatus(err error, status int) bool {
	var ae *Error
	return errors.As(err, &ae) && ae.Status == status
}

func newError(r *Response) *Error {
	return &Error{
		Status:     r.Status,
		Message:    ExtractMessage(r.Body),
		RetryAfter: r.Header.Get("Retry-After"),
		Body:       r.Body,
	}
}

// ExtractMessage pulls a human readable message out of an error body. The
// User API uses several shapes: {"error":["code"]}, {"error":"..."},
// {"message":"..."}, {"info":["..."]}.
func ExtractMessage(body []byte) string {
	var v map[string]any
	if err := json.Unmarshal(body, &v); err != nil {
		s := strings.TrimSpace(string(body))
		if len(s) > 200 {
			s = s[:200] + "..."
		}
		if strings.HasPrefix(s, "<") {
			return ""
		}
		return s
	}
	for _, k := range []string{"error", "errors", "message", "msg", "info", "detail"} {
		if s := flattenMessage(v[k]); s != "" {
			return s
		}
	}
	return ""
}

func flattenMessage(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case []any:
		parts := make([]string, 0, len(t))
		for _, x := range t {
			if s := flattenMessage(x); s != "" {
				parts = append(parts, s)
			}
		}
		return strings.Join(parts, "; ")
	case map[string]any:
		if s := flattenMessage(t["message"]); s != "" {
			return s
		}
	}
	return ""
}

var sensitiveKey = regexp.MustCompile(`(?i)(token|password|passwd|secret|refresh|authorization|api[_-]?key|^code$|^otp$|mfa|epp|cookie)`)

// RedactHeader hides credential header values while keeping the scheme.
func RedactHeader(name, value string) string {
	if !sensitiveKey.MatchString(name) {
		return value
	}
	if scheme, _, ok := strings.Cut(value, " "); ok {
		return scheme + " " + mask
	}
	return mask
}

const mask = "***REDACTED***"

var tokenLike = regexp.MustCompile(`(hbuat_|hcmcp_at_|hcmcp_rt_|eyJ)[A-Za-z0-9._\-]+`)

// RedactJSON masks the values of sensitive keys in a JSON document and any
// token-looking string. Non-JSON input only gets token masking.
func RedactJSON(data []byte) string {
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return tokenLike.ReplaceAllString(string(data), mask)
	}
	out, err := json.Marshal(redactValue(v))
	if err != nil {
		return mask
	}
	return string(out)
}

// RedactString masks token-looking substrings.
func RedactString(s string) string {
	return tokenLike.ReplaceAllString(s, mask)
}

func redactValue(v any) any {
	switch t := v.(type) {
	case map[string]any:
		m := make(map[string]any, len(t))
		for k, val := range t {
			if sensitiveKey.MatchString(k) {
				if _, isObj := val.(map[string]any); !isObj {
					m[k] = mask
					continue
				}
			}
			m[k] = redactValue(val)
		}
		return m
	case []any:
		out := make([]any, len(t))
		for i, x := range t {
			out[i] = redactValue(x)
		}
		return out
	case string:
		return tokenLike.ReplaceAllString(t, mask)
	}
	return v
}
