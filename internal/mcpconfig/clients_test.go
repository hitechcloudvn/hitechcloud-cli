package mcpconfig

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func decode(t *testing.T, b []byte) map[string]any {
	t.Helper()
	var v map[string]any
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, b)
	}
	return v
}

func server(t *testing.T, b []byte, section string) map[string]any {
	t.Helper()
	s, ok := decode(t, b)[section].(map[string]any)["hitechcloud"].(map[string]any)
	if !ok {
		t.Fatalf("no %s.hitechcloud in %s", section, b)
	}
	return s
}

func TestMergeNewClientsOAuth(t *testing.T) {
	cases := map[string]struct {
		section string
		want    map[string]any
	}{
		Gemini:       {"mcpServers", map[string]any{"type": "http", "url": DefaultURL}},
		Antigravity:  {"mcpServers", map[string]any{"serverUrl": DefaultURL, "disabled": false}},
		CopilotCLI:   {"mcpServers", map[string]any{"type": "http", "url": DefaultURL}},
		Devin:        {"mcpServers", map[string]any{"url": DefaultURL, "transport": "http"}},
		Cline:        {"mcpServers", map[string]any{"type": "streamableHttp", "url": DefaultURL, "disabled": false}},
		Zed:          {"context_servers", map[string]any{"url": DefaultURL}},
		Kiro:         {"mcpServers", map[string]any{"url": DefaultURL}},
		AmazonQ:      {"mcpServers", map[string]any{"type": "http", "url": DefaultURL}},
		VisualStudio: {"servers", map[string]any{"type": "http", "url": DefaultURL}},
		Junie:        {"mcpServers", map[string]any{"url": DefaultURL}},
	}
	for client, c := range cases {
		out, err := Merge(client, []byte(`{"other": 1}`), Options{})
		if err != nil {
			t.Fatalf("%s: %v", client, err)
		}
		if decode(t, out)["other"] == nil {
			t.Fatalf("%s dropped existing settings", client)
		}
		s := server(t, out, c.section)
		for k, v := range c.want {
			if s[k] != v {
				t.Fatalf("%s: %s = %v, want %v", client, k, s[k], v)
			}
		}
		if _, ok := s["headers"]; ok {
			t.Fatalf("%s: OAuth entry must not have headers", client)
		}
	}
}

func TestKiroAsksReadOnlyScopes(t *testing.T) {
	out, _ := Merge(Kiro, nil, Options{})
	scopes, _ := server(t, out, "mcpServers")["oauthScopes"].([]any)
	if len(scopes) != len(ReadOnlyScopes) {
		t.Fatalf("scopes = %v", scopes)
	}
	for _, s := range scopes {
		if !strings.HasSuffix(s.(string), ":read") {
			t.Fatalf("non read-only scope %v", s)
		}
	}
}

func TestEnvExpandingClientsNeverStoreToken(t *testing.T) {
	cases := map[string]string{
		Gemini: "Bearer ${HITECHCLOUD_TOKEN}",
		Kiro:   "Bearer ${HITECHCLOUD_TOKEN}",
		Devin:  "Bearer ${env:HITECHCLOUD_TOKEN}",
		Roo:    "Bearer ${env:HITECHCLOUD_TOKEN}",
	}
	for client, want := range cases {
		out, err := Merge(client, nil, Options{TokenEnv: "HITECHCLOUD_TOKEN", TokenValue: "hbuat_secret"})
		if err != nil {
			t.Fatalf("%s: %v", client, err)
		}
		if strings.Contains(string(out), "hbuat_secret") {
			t.Fatalf("%s stored the token", client)
		}
		h := server(t, out, "mcpServers")["headers"].(map[string]any)["Authorization"]
		if h != want {
			t.Fatalf("%s: Authorization = %v, want %q", client, h, want)
		}
	}
}

func TestLiteralTokenClients(t *testing.T) {
	for _, client := range []string{Antigravity, CopilotCLI, Cline, AmazonQ, Junie} {
		if !NeedsTokenValue(client) {
			t.Fatalf("%s should need the token value", client)
		}
		if _, err := Merge(client, nil, Options{TokenEnv: "T"}); err == nil {
			t.Fatalf("%s accepted an empty token", client)
		}
		out, err := Merge(client, nil, Options{TokenEnv: "T", TokenValue: "hbuat_x"})
		if err != nil {
			t.Fatalf("%s: %v", client, err)
		}
		if h := server(t, out, "mcpServers")["headers"].(map[string]any)["Authorization"]; h != "Bearer hbuat_x" {
			t.Fatalf("%s: Authorization = %v", client, h)
		}
	}
}

func TestTokenRequiredAndUnsupported(t *testing.T) {
	for _, client := range []string{Roo, Continue} {
		if _, err := Merge(client, nil, Options{}); !errors.Is(err, ErrTokenRequired) {
			t.Fatalf("%s merge err = %v", client, err)
		}
		if _, err := Render(client, Options{}); !errors.Is(err, ErrTokenRequired) {
			t.Fatalf("%s render err = %v", client, err)
		}
	}
	if _, err := Merge(Zed, nil, Options{TokenEnv: "T"}); !errors.Is(err, ErrTokenUnsupported) {
		t.Fatalf("zed err = %v", err)
	}
}

func TestContinueBlock(t *testing.T) {
	out, err := Merge(Continue, []byte("anything"), Options{TokenEnv: "HITECHCLOUD_TOKEN"})
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, want := range []string{"schema: v1", "type: streamable-http", "url: " + DefaultURL, "apiKey: ${{ secrets.HITECHCLOUD_TOKEN }}"} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q in\n%s", want, s)
		}
	}
}

func TestRenderNewClientsWithToken(t *testing.T) {
	for _, c := range []string{Gemini, Antigravity, CopilotCLI, Devin, Cline, Roo, Continue, Kiro, AmazonQ, VisualStudio} {
		s, err := Render(c, Options{TokenEnv: "HITECHCLOUD_TOKEN", TokenValue: "hbuat_secret"})
		if err != nil {
			t.Fatalf("%s: %v", c, err)
		}
		if !strings.Contains(s, DefaultURL) || strings.Contains(s, "hbuat_secret") {
			t.Fatalf("%s:\n%s", c, s)
		}
	}
}

func TestConfigPathNewClients(t *testing.T) {
	home := filepath.FromSlash("/users/u")
	linux := Env{GOOS: "linux", Home: home}
	cases := map[string]string{
		Gemini:       filepath.Join(home, ".gemini", "settings.json"),
		Antigravity:  filepath.Join(home, ".gemini", "config", "mcp_config.json"),
		CopilotCLI:   filepath.Join(home, ".copilot", "mcp-config.json"),
		Devin:        filepath.Join(home, ".config", "devin", "mcp_config.json"),
		Cline:        filepath.Join(home, ".cline", "data", "settings", "cline_mcp_settings.json"),
		Roo:          filepath.Join(home, ".config", "Code", "User", "globalStorage", "rooveterinaryinc.roo-cline", "settings", "mcp_settings.json"),
		Continue:     filepath.Join(home, ".continue", "mcpServers", "hitechcloud.yaml"),
		Zed:          filepath.Join(home, ".config", "zed", "settings.json"),
		Kiro:         filepath.Join(home, ".kiro", "settings", "mcp.json"),
		AmazonQ:      filepath.Join(home, ".aws", "amazonq", "mcp.json"),
		VisualStudio: filepath.Join(home, ".mcp.json"),
		Junie:        filepath.Join(home, ".junie", "mcp", "mcp.json"),
	}
	for c, want := range cases {
		got, err := ConfigPath(c, linux)
		if err != nil || got != want {
			t.Fatalf("%s: got %q want %q (%v)", c, got, want, err)
		}
	}
	win := Env{GOOS: "windows", Home: home, Getenv: func(k string) string {
		if k == "APPDATA" {
			return filepath.FromSlash("/users/u/AppData/Roaming")
		}
		return ""
	}}
	got, _ := ConfigPath(Devin, win)
	if got != filepath.Join(filepath.FromSlash("/users/u/AppData/Roaming"), "devin", "mcp_config.json") {
		t.Fatalf("windows devin = %q", got)
	}
	got, _ = ConfigPath(CopilotCLI, Env{Home: home, Getenv: func(k string) string {
		if k == "COPILOT_HOME" {
			return filepath.FromSlash("/opt/copilot")
		}
		return ""
	}})
	if got != filepath.Join(filepath.FromSlash("/opt/copilot"), "mcp-config.json") {
		t.Fatalf("COPILOT_HOME = %q", got)
	}
}
