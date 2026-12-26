// Package aihub talks to the OpenAI-compatible model API of HiTechCloud AI
// Hub. The service is being rolled out; errors are reported in plain words.
package aihub

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/hitechcloudvn/hitechcloud-cli/internal/api"
)

// DefaultBaseURL is the model API endpoint.
const DefaultBaseURL = "https://ai-mcpgw.hitechcloud.vn/v1"

// HubURL is where customers create API keys.
const HubURL = "https://ai-hub.hitechcloud.vn"

// Client is a minimal OpenAI-compatible client.
type Client struct {
	BaseURL    string
	Key        string
	UserAgent  string
	HTTPClient *http.Client
}

// Message is a chat message.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// UnavailableError explains that AI Hub could not be reached.
type UnavailableError struct {
	Detail string
}

func (e *UnavailableError) Error() string {
	return "HiTechCloud AI Hub is not reachable (" + e.Detail + "). The model API is still being rolled out; " +
		"check " + HubURL + " and https://hitechcloud.vn/trang-thai-dich-vu/ and try again later"
}

// New returns a client.
func New(baseURL, key, ua string) *Client {
	return &Client{
		BaseURL:    strings.TrimRight(baseURL, "/"),
		Key:        key,
		UserAgent:  ua,
		HTTPClient: &http.Client{Timeout: 120 * time.Second},
	}
}

func (c *Client) do(ctx context.Context, method, path string, body any) (*http.Response, error) {
	if c.Key == "" {
		return nil, errors.New("no AI Hub API key: create one at " + HubURL + " and set HITECHCLOUD_AI_KEY")
	}
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, rdr)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Key)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}
	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, &UnavailableError{Detail: "connection failed"}
	}
	if res.StatusCode >= 200 && res.StatusCode < 300 {
		return res, nil
	}
	defer func() { _ = res.Body.Close() }()
	data, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	switch res.StatusCode {
	case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout, http.StatusNotFound:
		return nil, &UnavailableError{Detail: fmt.Sprintf("HTTP %d", res.StatusCode)}
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, &api.Error{Status: res.StatusCode, Message: "AI Hub rejected the API key; check HITECHCLOUD_AI_KEY", Body: data}
	}
	return nil, &api.Error{Status: res.StatusCode, Message: api.ExtractMessage(data), Body: data}
}

// Models lists available models.
func (c *Client) Models(ctx context.Context) (any, error) {
	res, err := c.do(ctx, http.MethodGet, "/models", nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	var out any
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return nil, &UnavailableError{Detail: "unexpected response"}
	}
	return out, nil
}

// Chat sends a chat completion. When stream is true, content deltas are
// written to w as they arrive; otherwise the full answer is written.
func (c *Client) Chat(ctx context.Context, model string, msgs []Message, stream bool, w io.Writer) error {
	body := map[string]any{"model": model, "messages": msgs, "stream": stream}
	res, err := c.do(ctx, http.MethodPost, "/chat/completions", body)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if !stream {
		var out struct {
			Choices []struct {
				Message Message `json:"message"`
			} `json:"choices"`
		}
		if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
			return &UnavailableError{Detail: "unexpected response"}
		}
		if len(out.Choices) == 0 {
			return errors.New("AI Hub returned no answer")
		}
		_, err := fmt.Fprintln(w, out.Choices[0].Message.Content)
		return err
	}
	sc := bufio.NewScanner(res.Body)
	sc.Buffer(make([]byte, 64*1024), 4<<20)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		data, ok := strings.CutPrefix(line, "data:")
		if !ok {
			continue
		}
		data = strings.TrimSpace(data)
		if data == "[DONE]" {
			break
		}
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
		}
		if json.Unmarshal([]byte(data), &chunk) != nil {
			continue
		}
		for _, ch := range chunk.Choices {
			if _, err := io.WriteString(w, ch.Delta.Content); err != nil {
				return err
			}
		}
	}
	if err := sc.Err(); err != nil {
		return &UnavailableError{Detail: "stream interrupted"}
	}
	_, err = fmt.Fprintln(w)
	return err
}
