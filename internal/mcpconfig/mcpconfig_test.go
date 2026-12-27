package mcpconfig

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderEveryClient(t *testing.T) {
	for _, c := range Clients {
		if TokenRequired(c) {
			continue // covered by TestTokenRequiredAndUnsupported
		}
		s, err := Render(c, Options{})
		if err != nil {
			t.Fatalf("%s: %v", c, err)
		}
		if !strings.Contains(s, DefaultURL) {
			t.Fatalf("%s: URL missing:\n%s", c, s)
		}
	}
	if _, err := Render("notepad", Options{}); err == nil {
		t.Fatal("unknown client accepted")
	}
}

func TestRenderClaudeCode(t *testing.T) {
	s, _ := Render(ClaudeCode, Options{})
	want := "claude mcp add --transport http hitechcloud https://mcp.hitechcloud.vn/mcp"
	if !strings.HasPrefix(s, want) {
		t.Fatalf("got %q", s)
	}
	s, _ = Render(ClaudeCode, Options{TokenEnv: "HITECHCLOUD_TOKEN"})
	if !strings.Contains(s, `--header "Authorization: Bearer $HITECHCLOUD_TOKEN"`) {
		t.Fatalf("got %q", s)
	}
}

func TestRenderTokenEnvNeverContainsSecret(t *testing.T) {
	for _, c := range Clients {
		if c == Zed {
			continue // refuses tokens, see TestTokenRequiredAndUnsupported
		}
		s, err := Render(c, Options{TokenEnv: "MY_TOKEN", TokenValue: "hbuat_secret"})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(s, "hbuat_secret") {
			t.Fatalf("%s leaks token", c)
		}
	}
}

func TestRenderCursorJSON(t *testing.T) {
	s, _ := Render(Cursor, Options{TokenEnv: "HITECHCLOUD_TOKEN"})
	i := strings.Index(s, "{")
	if i < 0 {
		t.Fatalf("no JSON in %q", s)
	}
	body := s[i:]
	var v map[string]map[string]map[string]any
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, s)
	}
	e := v["mcpServers"]["hitechcloud"]
	if e["url"] != DefaultURL {
		t.Fatalf("entry = %v", e)
	}
	if e["headers"].(map[string]any)["Authorization"] != "Bearer ${env:HITECHCLOUD_TOKEN}" {
		t.Fatalf("headers = %v", e["headers"])
	}
}

func TestValidation(t *testing.T) {
	if _, err := Render(Cursor, Options{TokenEnv: "bad-name"}); err == nil {
		t.Fatal("bad env name accepted")
	}
	if _, err := Render(Cursor, Options{URL: "http://evil.example/mcp"}); err == nil {
		t.Fatal("plain http accepted")
	}
	if _, err := Render(Cursor, Options{Name: "a b"}); err == nil {
		t.Fatal("bad name accepted")
	}
}

func TestMergeJSONPreservesExisting(t *testing.T) {
	existing := []byte(`{"theme":"dark","mcpServers":{"other":{"url":"https://x"}}}`)
	out, err := Merge(Cursor, existing, Options{})
	if err != nil {
		t.Fatal(err)
	}
	var v map[string]any
	if err := json.Unmarshal(out, &v); err != nil {
		t.Fatal(err)
	}
	servers := v["mcpServers"].(map[string]any)
	if v["theme"] != "dark" || servers["other"] == nil || servers["hitechcloud"] == nil {
		t.Fatalf("merged = %s", out)
	}
}

func TestMergeVSCodeUsesServersKey(t *testing.T) {
	out, err := Merge(VSCode, nil, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"servers"`) || !strings.Contains(string(out), `"type": "http"`) {
		t.Fatalf("got %s", out)
	}
}

func TestMergeRejectsJSONC(t *testing.T) {
	if _, err := Merge(VSCode, []byte("// comment\n{}"), Options{}); err == nil {
		t.Fatal("JSONC accepted")
	}
}

func TestMergeTOML(t *testing.T) {
	existing := "model = \"x\"\n\n[mcp_servers.hitechcloud]\nurl = \"https://old\"\n\n[mcp_servers.hitechcloud.env]\nA = \"1\"\n\n[other]\nk = 1\n"
	out := string(mergeTOML([]byte(existing), Options{Name: "hitechcloud", URL: DefaultURL, TokenEnv: "HITECHCLOUD_TOKEN"}))
	if strings.Contains(out, "https://old") || strings.Contains(out, "A = \"1\"") {
		t.Fatalf("old section kept:\n%s", out)
	}
	for _, want := range []string{`model = "x"`, "[other]", `bearer_token_env_var = "HITECHCLOUD_TOKEN"`, `url = "` + DefaultURL + `"`} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q:\n%s", want, out)
		}
	}
	fresh := string(mergeTOML(nil, Options{Name: "hitechcloud", URL: DefaultURL}))
	if !strings.HasPrefix(fresh, "[mcp_servers.hitechcloud]\n") {
		t.Fatalf("fresh = %q", fresh)
	}
}

func TestMergeUIOnlyClients(t *testing.T) {
	if _, err := Merge(ChatGPT, nil, Options{}); !errors.Is(err, ErrNoConfigFile) {
		t.Fatalf("chatgpt err = %v", err)
	}
	if _, err := Merge(ClaudeDesktop, nil, Options{}); !errors.Is(err, ErrNoConfigFile) {
		t.Fatalf("desktop err = %v", err)
	}
	out, err := Merge(ClaudeDesktop, nil, Options{TokenEnv: "T", TokenValue: "hbuat_x"})
	if err != nil || !strings.Contains(string(out), "mcp-remote") {
		t.Fatalf("desktop with token: %s %v", out, err)
	}
}

func TestConfigPath(t *testing.T) {
	home := filepath.FromSlash("/users/u")
	env := func(goos string) Env { return Env{GOOS: goos, Home: home} }
	cases := map[string]string{
		ClaudeCode: filepath.Join(home, ".claude.json"),
		Cursor:     filepath.Join(home, ".cursor", "mcp.json"),
		Windsurf:   filepath.Join(home, ".codeium", "windsurf", "mcp_config.json"),
		Codex:      filepath.Join(home, ".codex", "config.toml"),
		VSCode:     filepath.Join(home, ".config", "Code", "User", "mcp.json"),
	}
	for c, want := range cases {
		got, err := ConfigPath(c, env("linux"))
		if err != nil || got != want {
			t.Fatalf("%s: got %q want %q (%v)", c, got, want, err)
		}
	}
	got, _ := ConfigPath(ClaudeDesktop, env("darwin"))
	if got != filepath.Join(home, "Library", "Application Support", "Claude", "claude_desktop_config.json") {
		t.Fatalf("darwin desktop = %q", got)
	}
	got, _ = ConfigPath(Codex, Env{Home: home, Getenv: func(k string) string {
		if k == "CODEX_HOME" {
			return filepath.FromSlash("/opt/codex")
		}
		return ""
	}})
	if got != filepath.Join(filepath.FromSlash("/opt/codex"), "config.toml") {
		t.Fatalf("CODEX_HOME = %q", got)
	}
}
