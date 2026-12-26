package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

// LoginResult is the outcome of POST /login.
type LoginResult struct {
	Token   string
	Refresh string
	// MFARequired is set when the server asks for a second factor.
	MFARequired bool
	// MFAToken is an intermediate token some servers return with the MFA
	// challenge; it is sent back with the code.
	MFAToken string
	Message  string
}

// ErrMFARequired is returned by Login when a second factor is needed.
var ErrMFARequired = errors.New("two-factor authentication code required")

var mfaHint = regexp.MustCompile(`(?i)(mfa|2fa|two[_ -]?factor|otp|totp|second[_ -]?factor|verification[_ -]?code|authenticator)`)

// Login exchanges email and password (and optionally a 2FA code) for a JWT.
// How the second factor is requested is decided by the server response: if
// the response carries an MFA hint, MFARequired is set and the caller should
// ask the user for a code and call Login again with it.
func (c *Client) Login(ctx context.Context, username, password, code, mfaToken string) (*LoginResult, error) {
	body := map[string]any{"username": username, "password": password}
	path := "/login"
	if code != "" {
		body["code"] = code
		body["mfa"] = code
		if mfaToken != "" {
			body["mfa_token"] = mfaToken
			path = "/login/mfa"
		}
	}
	resp, err := c.Do(ctx, Request{Method: http.MethodPost, Path: path, Body: body, NoAuth: true})
	if resp == nil {
		return nil, err
	}
	res := parseLogin(resp.Body)
	if res.Token != "" {
		return res, nil
	}
	if res.MFARequired {
		return res, ErrMFARequired
	}
	if err != nil {
		return nil, err
	}
	return nil, errors.New("login failed: server did not return a token")
}

func parseLogin(body []byte) *LoginResult {
	res := &LoginResult{}
	var m map[string]any
	if err := json.Unmarshal(body, &m); err != nil {
		return res
	}
	res.Token = stringField(m, "token", "access_token", "jwt")
	res.Refresh = stringField(m, "refresh", "refresh_token")
	res.MFAToken = stringField(m, "mfa_token", "mfaToken", "temp_token")
	res.Message = ExtractMessage(body)
	if res.Token != "" {
		return res
	}
	for k, v := range m {
		if !mfaHint.MatchString(k) {
			continue
		}
		if b, ok := v.(bool); ok && !b {
			continue
		}
		res.MFARequired = true
	}
	if mfaHint.MatchString(res.Message) {
		res.MFARequired = true
	}
	return res
}

func stringField(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if s, ok := m[k].(string); ok && strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

// RefreshToken exchanges a refresh token for a new access token.
func (c *Client) RefreshToken(ctx context.Context, refresh string) (token, newRefresh string, err error) {
	resp, err := c.Do(ctx, Request{
		Method: http.MethodPost, Path: "/token", NoAuth: true,
		Query: url.Values{"refresh_token": {refresh}},
		Body:  map[string]string{"refresh_token": refresh},
	})
	if err != nil {
		return "", "", err
	}
	res := parseLogin(resp.Body)
	if res.Token == "" {
		return "", "", errors.New("refresh failed: server did not return a token")
	}
	if res.Refresh == "" {
		res.Refresh = refresh
	}
	return res.Token, res.Refresh, nil
}
