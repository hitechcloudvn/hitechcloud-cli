// Package mcpconfig renders and installs configuration that connects AI
// clients to the HiTechCloud customer MCP server.
package mcpconfig

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

// Defaults for the customer MCP server.
const (
	DefaultURL  = "https://mcp.hitechcloud.vn/mcp"
	DefaultName = "hitechcloud"
)

// Client identifiers accepted by `mcp config` and `mcp install`.
const (
	ClaudeCode    = "claude-code"
	ClaudeDesktop = "claude-desktop"
	Cursor        = "cursor"
	VSCode        = "vscode"
	Windsurf      = "windsurf"
	Codex         = "codex"
	ChatGPT       = "chatgpt"
)

// Clients lists supported clients in display order.
var Clients = []string{ClaudeCode, ClaudeDesktop, Cursor, VSCode, Windsurf, Codex, ChatGPT}

// ErrNoConfigFile means the client is configured through its UI, not a file.
var ErrNoConfigFile = errors.New("this client is configured in its user interface; run `hitechcloud mcp config` for instructions")

// Options customise the generated configuration.
type Options struct {
	// Name is the server name inside the client (default "hitechcloud").
	Name string
	// URL is the MCP endpoint (default DefaultURL).
	URL string
	// TokenEnv names an environment variable holding a personal access
	// token (hbuat_...). Empty means OAuth sign-in in the client.
	TokenEnv string
	// TokenValue is the resolved token, used only where a client cannot
	// read environment variables itself (Claude Desktop via mcp-remote).
	TokenValue string
}

var (
	envName    = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	serverName = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
)

func (o Options) normalized() (Options, error) {
	if o.Name == "" {
		o.Name = DefaultName
	}
	if o.URL == "" {
		o.URL = DefaultURL
	}
	if !serverName.MatchString(o.Name) {
		return o, fmt.Errorf("invalid server name %q (letters, digits, - and _ only)", o.Name)
	}
	if !strings.HasPrefix(o.URL, "https://") && !strings.HasPrefix(o.URL, "http://localhost") && !strings.HasPrefix(o.URL, "http://127.0.0.1") {
		return o, fmt.Errorf("MCP URL must use https: %q", o.URL)
	}
	if o.TokenEnv != "" && !envName.MatchString(o.TokenEnv) {
		return o, fmt.Errorf("invalid environment variable name %q", o.TokenEnv)
	}
	return o, nil
}

// Valid reports whether name is a supported client.
func Valid(client string) bool {
	for _, c := range Clients {
		if c == client {
			return true
		}
	}
	return false
}

// Render returns ready-to-paste configuration or instructions for a client.
func Render(client string, o Options) (string, error) {
	o, err := o.normalized()
	if err != nil {
		return "", err
	}
	var b strings.Builder
	switch client {
	case ClaudeCode:
		if o.TokenEnv == "" {
			fmt.Fprintf(&b, "claude mcp add --transport http %s %s\n", o.Name, o.URL)
			b.WriteString("# then inside Claude Code: /mcp -> " + o.Name + " -> Authenticate\n")
		} else {
			fmt.Fprintf(&b, "claude mcp add --transport http %s %s \\\n  --header \"Authorization: Bearer $%s\"\n", o.Name, o.URL, o.TokenEnv)
			fmt.Fprintf(&b, "# the token is read from $%s when you run this command\n", o.TokenEnv)
		}
	case ClaudeDesktop:
		if o.TokenEnv == "" {
			b.WriteString("Claude Desktop / claude.ai:\n")
			b.WriteString("  1. Open Settings -> Connectors -> Add custom connector.\n")
			fmt.Fprintf(&b, "  2. Enter the URL %s, click Add, then Connect.\n", o.URL)
			b.WriteString("  3. Sign in with HiTechCloud ID and choose the permissions to grant.\n")
		} else {
			b.WriteString("# claude_desktop_config.json (uses the mcp-remote bridge; requires Node.js)\n")
			b.WriteString("# Claude Desktop does not read your shell environment: replace the placeholder\n")
			fmt.Fprintf(&b, "# with your token, or run `hitechcloud mcp install claude-desktop --token-env %s`.\n", o.TokenEnv)
			o.TokenValue = "<value of $" + o.TokenEnv + ">"
			writeJSON(&b, map[string]any{"mcpServers": map[string]any{o.Name: desktopEntry(o)}})
		}
	case Cursor:
		b.WriteString("# ~/.cursor/mcp.json (or .cursor/mcp.json in a project)\n")
		writeJSON(&b, map[string]any{"mcpServers": map[string]any{o.Name: urlEntry(o, "url", false)}})
	case VSCode:
		b.WriteString("# VS Code mcp.json (user profile, or .vscode/mcp.json in a workspace)\n")
		writeJSON(&b, map[string]any{"servers": map[string]any{o.Name: urlEntry(o, "url", true)}})
	case Windsurf:
		b.WriteString("# ~/.codeium/windsurf/mcp_config.json\n")
		writeJSON(&b, map[string]any{"mcpServers": map[string]any{o.Name: urlEntry(o, "serverUrl", false)}})
	case Codex:
		b.WriteString("# ~/.codex/config.toml\n")
		b.WriteString(codexBlock(o))
		if o.TokenEnv == "" {
			fmt.Fprintf(&b, "# then sign in: codex mcp login %s\n", o.Name)
		}
	case ChatGPT:
		b.WriteString("ChatGPT (web or desktop):\n")
		b.WriteString("  1. Settings -> Connectors -> Advanced: turn on Developer mode.\n")
		fmt.Fprintf(&b, "  2. Create a connector with the URL %s and authentication OAuth.\n", o.URL)
		b.WriteString("  3. Sign in with HiTechCloud ID and choose the permissions to grant.\n")
	default:
		return "", fmt.Errorf("unknown client %q (supported: %s)", client, strings.Join(Clients, ", "))
	}
	return b.String(), nil
}

// claudeCodeEntry uses ${VAR}, which Claude Code expands in MCP headers.
func claudeCodeEntry(o Options) map[string]any {
	e := map[string]any{"type": "http", "url": o.URL}
	if o.TokenEnv != "" {
		e["headers"] = map[string]any{"Authorization": "Bearer ${" + o.TokenEnv + "}"}
	}
	return e
}

func desktopEntry(o Options) map[string]any {
	return map[string]any{
		"command": "npx",
		"args":    []any{"-y", "mcp-remote", o.URL, "--header", "Authorization:${HITECHCLOUD_AUTH_HEADER}"},
		"env":     map[string]any{"HITECHCLOUD_AUTH_HEADER": "Bearer " + o.TokenValue},
	}
}

// urlEntry builds the entry for clients that expand ${env:VAR}.
func urlEntry(o Options, urlKey string, withType bool) map[string]any {
	e := map[string]any{urlKey: o.URL}
	if withType {
		e["type"] = "http"
	}
	if o.TokenEnv != "" {
		e["headers"] = map[string]any{"Authorization": "Bearer ${env:" + o.TokenEnv + "}"}
	}
	return e
}

func codexBlock(o Options) string {
	var b strings.Builder
	fmt.Fprintf(&b, "[mcp_servers.%s]\n", o.Name)
	fmt.Fprintf(&b, "url = %q\n", o.URL)
	if o.TokenEnv != "" {
		fmt.Fprintf(&b, "bearer_token_env_var = %q\n", o.TokenEnv)
	}
	return b.String()
}

func writeJSON(b *strings.Builder, v any) {
	data, err := marshal(v)
	if err == nil {
		b.Write(data)
	}
}

func marshal(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Env abstracts the operating system for path resolution.
type Env struct {
	GOOS   string
	Home   string
	Getenv func(string) string
}

// ConfigPath returns the standard user-level config file of a client.
func ConfigPath(client string, e Env) (string, error) {
	get := e.Getenv
	if get == nil {
		get = func(string) string { return "" }
	}
	appData := get("APPDATA")
	if appData == "" {
		appData = filepath.Join(e.Home, "AppData", "Roaming")
	}
	xdg := get("XDG_CONFIG_HOME")
	if xdg == "" {
		xdg = filepath.Join(e.Home, ".config")
	}
	appDir := func(parts ...string) string {
		switch e.GOOS {
		case "darwin":
			return filepath.Join(append([]string{e.Home, "Library", "Application Support"}, parts...)...)
		case "windows":
			return filepath.Join(append([]string{appData}, parts...)...)
		default:
			return filepath.Join(append([]string{xdg}, parts...)...)
		}
	}
	switch client {
	case ClaudeCode:
		return filepath.Join(e.Home, ".claude.json"), nil
	case ClaudeDesktop:
		return appDir("Claude", "claude_desktop_config.json"), nil
	case Cursor:
		return filepath.Join(e.Home, ".cursor", "mcp.json"), nil
	case VSCode:
		return appDir("Code", "User", "mcp.json"), nil
	case Windsurf:
		return filepath.Join(e.Home, ".codeium", "windsurf", "mcp_config.json"), nil
	case Codex:
		if h := get("CODEX_HOME"); h != "" {
			return filepath.Join(h, "config.toml"), nil
		}
		return filepath.Join(e.Home, ".codex", "config.toml"), nil
	case ChatGPT:
		return "", ErrNoConfigFile
	}
	return "", fmt.Errorf("unknown client %q", client)
}

// Merge adds (or replaces) the HiTechCloud server in an existing config file
// and returns the new content. Other settings are preserved.
func Merge(client string, existing []byte, o Options) ([]byte, error) {
	o, err := o.normalized()
	if err != nil {
		return nil, err
	}
	switch client {
	case Codex:
		return mergeTOML(existing, o), nil
	case ChatGPT:
		return nil, ErrNoConfigFile
	case ClaudeDesktop:
		if o.TokenEnv == "" {
			return nil, fmt.Errorf("%w (or pass --token-env to use a personal access token)", ErrNoConfigFile)
		}
		if o.TokenValue == "" {
			return nil, fmt.Errorf("environment variable %s is empty", o.TokenEnv)
		}
		return mergeJSON(existing, "mcpServers", o.Name, desktopEntry(o))
	case ClaudeCode:
		return mergeJSON(existing, "mcpServers", o.Name, claudeCodeEntry(o))
	case Cursor:
		return mergeJSON(existing, "mcpServers", o.Name, urlEntry(o, "url", false))
	case VSCode:
		return mergeJSON(existing, "servers", o.Name, urlEntry(o, "url", true))
	case Windsurf:
		return mergeJSON(existing, "mcpServers", o.Name, urlEntry(o, "serverUrl", false))
	}
	return nil, fmt.Errorf("unknown client %q", client)
}

func mergeJSON(existing []byte, section, name string, entry map[string]any) ([]byte, error) {
	root := map[string]any{}
	if len(bytes.TrimSpace(existing)) > 0 {
		if err := json.Unmarshal(existing, &root); err != nil {
			return nil, fmt.Errorf("existing file is not plain JSON (comments are not supported); edit it by hand: %w", err)
		}
		if root == nil {
			root = map[string]any{}
		}
	}
	servers, ok := root[section].(map[string]any)
	if !ok {
		if root[section] != nil {
			return nil, fmt.Errorf("existing %q is not an object; edit the file by hand", section)
		}
		servers = map[string]any{}
	}
	servers[name] = entry
	root[section] = servers
	return marshal(root)
}

func mergeTOML(existing []byte, o Options) []byte {
	block := codexBlock(o)
	lines := strings.Split(strings.ReplaceAll(string(existing), "\r\n", "\n"), "\n")
	header := regexp.MustCompile(`^\[\s*mcp_servers\."?` + regexp.QuoteMeta(o.Name) + `"?\s*(\.|\])`)
	var out []string
	replaced, skipping := false, false
	for _, ln := range lines {
		trim := strings.TrimSpace(ln)
		if strings.HasPrefix(trim, "[") {
			if header.MatchString(trim) {
				if !replaced {
					out = append(out, strings.TrimRight(block, "\n"), "")
					replaced = true
				}
				skipping = true
				continue
			}
			skipping = false
		}
		if !skipping {
			out = append(out, ln)
		}
	}
	text := strings.TrimRight(strings.Join(out, "\n"), "\n")
	if !replaced {
		if text != "" {
			text += "\n\n"
		}
		text += strings.TrimRight(block, "\n")
	}
	return []byte(text + "\n")
}
