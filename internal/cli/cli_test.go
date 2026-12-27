package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/hitechcloudvn/hitechcloud-cli/internal/config"
)

const pat = "hbuat_fake-cli-test"

type result struct {
	code     int
	out, err string
}

// fakeAPI serves a tiny subset of the User API.
func fakeAPI(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/login" {
			_, _ = w.Write([]byte(`{"token":"jwt-token","refresh":"jwt-refresh"}`))
			return
		}
		auth := r.Header.Get("Authorization")
		if auth != "Bearer "+pat && auth != "Bearer jwt-token" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":["invalid_token"]}`))
			return
		}
		switch r.Method + " " + r.URL.Path {
		case "GET /details":
			_, _ = w.Write([]byte(`{"client":{"id":"42","firstname":"Test","lastname":"User","email":"test@example.com","phonenumber":"000"}}`))
		case "GET /service":
			_, _ = w.Write([]byte(`{"services":[{"id":"7","domain":"vps.example","name":"Cloud VPS","status":"Active","next_due":"2027-01-01","total":"100000","billingcycle":"Monthly"}]}`))
		case "POST /domain/lookup":
			if r.URL.Query().Get("name") != "free.example" {
				t.Errorf("lookup name = %q", r.URL.Query().Get("name"))
			}
			_, _ = w.Write([]byte(`{"available":true,"name":"free.example","periods":[{"period":"1","register":"100","renew":"100","transfer":"100"}]}`))
		case "PUT /domain/9/ns":
			_, _ = w.Write([]byte(`{"success":true}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":["not_found"]}`))
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func setup(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HITECHCLOUD_CONFIG_DIR", dir)
	for _, k := range []string{EnvAPIURL, EnvEnv, EnvToken, EnvRefreshToken, EnvProfile, EnvUsername, EnvPassword, EnvAIKey, EnvAIURL} {
		t.Setenv(k, "")
	}
	return dir
}

func run(stdin string, args ...string) result {
	var out, errw bytes.Buffer
	a := NewApp(strings.NewReader(stdin), &out, &errw)
	a.IsTerminal = func() bool { return false }
	root := a.RootCommand()
	root.SetArgs(args)
	code := ExitOK
	if err := root.Execute(); err != nil {
		errw.WriteString("Error: " + friendly(err) + "\n")
		code = ExitCode(err)
	}
	return result{code: code, out: out.String(), err: errw.String()}
}

func TestLoginTokenFromStdinThenWhoamiJSON(t *testing.T) {
	dir := setup(t)
	srv := fakeAPI(t)
	r := run(pat+"\n", "login", "--api-url", srv.URL)
	if r.code != 0 {
		t.Fatalf("login failed: %+v", r)
	}
	cfg, err := config.LoadFile(filepath.Join(dir, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	p := cfg.Get("default")
	if p == nil || p.Token != pat || p.APIURL != srv.URL || p.ClientID != "42" {
		t.Fatalf("profile = %+v", p)
	}
	if st, _ := os.Stat(filepath.Join(dir, "config.json")); st != nil && os.PathSeparator == '/' && st.Mode().Perm() != 0o600 {
		t.Fatalf("config mode %v", st.Mode().Perm())
	}

	r = run("", "whoami", "-o", "json")
	if r.code != 0 {
		t.Fatalf("whoami: %+v", r)
	}
	var who map[string]any
	if err := json.Unmarshal([]byte(r.out), &who); err != nil {
		t.Fatalf("invalid json %q", r.out)
	}
	if who["client_id"] != "42" || who["name"] != "Test User" || who["email"] != "test@example.com" {
		t.Fatalf("whoami = %v", who)
	}
	if _, leaked := who["phonenumber"]; leaked || strings.Contains(r.out, "000") {
		t.Fatalf("whoami shows extra personal data: %s", r.out)
	}
}

func TestLoginPassword(t *testing.T) {
	dir := setup(t)
	srv := fakeAPI(t)
	t.Setenv(EnvUsername, "test@example.com")
	t.Setenv(EnvPassword, "secret")
	r := run("", "login", "--password", "--api-url", srv.URL, "--profile", "pw")
	if r.code != 0 {
		t.Fatalf("login: %+v", r)
	}
	cfg, _ := config.LoadFile(filepath.Join(dir, "config.json"))
	p := cfg.Get("pw")
	if p.AuthType != config.AuthJWT || p.RefreshToken != "jwt-refresh" {
		t.Fatalf("profile = %+v", p)
	}
}

func TestDeviceLoginComingSoon(t *testing.T) {
	setup(t)
	r := run("", "login", "--device")
	if r.code != ExitUsage || !strings.Contains(r.err, "coming soon") {
		t.Fatalf("%+v", r)
	}
}

func TestServicesListFormats(t *testing.T) {
	setup(t)
	srv := fakeAPI(t)
	t.Setenv(EnvToken, pat)
	t.Setenv(EnvAPIURL, srv.URL)

	r := run("", "services", "list")
	if r.code != 0 || !strings.Contains(r.out, "vps.example") || !strings.HasPrefix(r.out, "ID") {
		t.Fatalf("table: %+v", r)
	}
	r = run("", "services", "list", "-o", "json")
	var v map[string]any
	if r.code != 0 || json.Unmarshal([]byte(r.out), &v) != nil || v["services"] == nil {
		t.Fatalf("json: %+v", r)
	}
	r = run("", "services", "list", "-o", "yaml")
	if r.code != 0 || !strings.Contains(r.out, "services:") {
		t.Fatalf("yaml: %+v", r)
	}
	r = run("", "services", "list", "-q")
	if r.code != 0 || r.out != "7\n" {
		t.Fatalf("quiet: %+v", r)
	}
}

func TestExitCodes(t *testing.T) {
	setup(t)
	srv := fakeAPI(t)
	if r := run("", "whoami"); r.code != ExitAuth {
		t.Fatalf("not logged in: %+v", r)
	}
	t.Setenv(EnvAPIURL, srv.URL)
	t.Setenv(EnvToken, "hbuat_fake-wrong")
	if r := run("", "whoami"); r.code != ExitAuth {
		t.Fatalf("401: %+v", r)
	}
	t.Setenv(EnvToken, pat)
	if r := run("", "invoices", "get", "1"); r.code != ExitNotFound {
		t.Fatalf("404: %+v", r)
	}
	if r := run("", "services", "list", "-o", "xml"); r.code != ExitUsage {
		t.Fatalf("bad format: %+v", r)
	}
	if r := run("", "nonsense"); r.code != ExitUsage {
		t.Fatalf("unknown command: %+v", r)
	}
}

func TestWriteNeedsYes(t *testing.T) {
	setup(t)
	srv := fakeAPI(t)
	t.Setenv(EnvToken, pat)
	t.Setenv(EnvAPIURL, srv.URL)
	r := run("", "domains", "ns", "set", "9", "ns1.example.net", "ns2.example.net")
	if r.code != ExitUsage || !strings.Contains(r.err, "--yes") {
		t.Fatalf("without --yes: %+v", r)
	}
	r = run("", "domains", "ns", "set", "9", "ns1.example.net", "ns2.example.net", "--yes", "-o", "json")
	if r.code != 0 || !strings.Contains(r.out, "true") {
		t.Fatalf("with --yes: %+v", r)
	}
}

func TestDebugMasksToken(t *testing.T) {
	setup(t)
	srv := fakeAPI(t)
	t.Setenv(EnvToken, pat)
	t.Setenv(EnvAPIURL, srv.URL)
	r := run("", "services", "list", "--debug")
	if r.code != 0 {
		t.Fatalf("%+v", r)
	}
	if strings.Contains(r.err, pat) || strings.Contains(r.out, pat) {
		t.Fatal("token printed in debug output")
	}
	if !strings.Contains(r.err, "-> GET") {
		t.Fatalf("no debug trace: %q", r.err)
	}
}

func TestEnvPresetAndAPIURLPrecedence(t *testing.T) {
	setup(t)
	a := NewApp(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
	if u, _ := a.baseURL(nil); u != "https://api.hitechcloud.vn/api" {
		t.Fatalf("default = %q", u)
	}
	t.Setenv(EnvAPIURL, "https://api.hitechcloud.vn/api/")
	if u, _ := a.baseURL(nil); u != "https://api.hitechcloud.vn/api" {
		t.Fatalf("env var = %q", u)
	}
	a.env = "ote"
	if u, _ := a.baseURL(nil); u != "https://ote.hitechcloud.vn/api" {
		t.Fatalf("--env = %q", u)
	}
	a.apiURL = "https://custom.example"
	if u, _ := a.baseURL(nil); u != "https://custom.example" {
		t.Fatalf("--api-url = %q", u)
	}
	a.apiURL, a.env = "", "mars"
	if _, err := a.baseURL(nil); err == nil {
		t.Fatal("unknown env accepted")
	}
}

func TestRawAPICommand(t *testing.T) {
	setup(t)
	srv := fakeAPI(t)
	t.Setenv(EnvToken, pat)
	t.Setenv(EnvAPIURL, srv.URL)
	r := run("", "api", "GET", "/details")
	if r.code != 0 || !strings.Contains(r.out, `"client"`) {
		t.Fatalf("%+v", r)
	}
	if r := run("", "api", "POST", "/x", "--data", "{bad"); r.code != ExitUsage {
		t.Fatalf("bad json: %+v", r)
	}
}

func TestMCPConfigAndInstall(t *testing.T) {
	setup(t)
	r := run("", "mcp", "config", "claude-code")
	if r.code != 0 || !strings.Contains(r.out, "claude mcp add --transport http hitechcloud https://mcp.hitechcloud.vn/mcp") {
		t.Fatalf("%+v", r)
	}
	file := filepath.Join(t.TempDir(), "mcp.json")
	if err := os.WriteFile(file, []byte(`{"mcpServers":{"keep":{"url":"https://k"}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if r := run("", "mcp", "install", "cursor", "--file", file); r.code != ExitUsage {
		t.Fatalf("install without --yes must refuse: %+v", r)
	}
	r = run("", "mcp", "install", "cursor", "--file", file, "--yes", "--token-env", "HITECHCLOUD_TOKEN")
	if r.code != 0 {
		t.Fatalf("install: %+v", r)
	}
	data, _ := os.ReadFile(file)
	if !strings.Contains(string(data), `"keep"`) || !strings.Contains(string(data), "${env:HITECHCLOUD_TOKEN}") {
		t.Fatalf("merged file: %s", data)
	}
	matches, _ := filepath.Glob(file + ".bak-*")
	if len(matches) != 1 {
		t.Fatalf("backup files: %v", matches)
	}
	if r := run("", "mcp", "install", "chatgpt", "--yes"); r.code != ExitUsage {
		t.Fatalf("chatgpt install: %+v", r)
	}
}

func TestAIUnavailableIsFriendly(t *testing.T) {
	setup(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()
	t.Setenv(EnvAIKey, "test-key")
	r := run("", "ai", "models", "--ai-url", srv.URL)
	if r.code != ExitNetwork || !strings.Contains(r.err, "under maintenance") {
		t.Fatalf("%+v", r)
	}
	t.Setenv(EnvAIKey, "")
	r = run("", "ai", "models", "--ai-url", srv.URL)
	if r.code == 0 || !strings.Contains(r.err, "HITECHCLOUD_AI_KEY") {
		t.Fatalf("no key: %+v", r)
	}
}

func TestVersionAndCompletion(t *testing.T) {
	setup(t)
	if r := run("", "version"); r.code != 0 || !strings.HasPrefix(r.out, "hitechcloud ") {
		t.Fatalf("%+v", r)
	}
	for _, sh := range []string{"bash", "zsh", "fish", "powershell"} {
		if r := run("", "completion", sh); r.code != 0 || len(r.out) < 100 {
			t.Fatalf("completion %s: code %d", sh, r.code)
		}
	}
}

func TestDomainsCheck(t *testing.T) {
	setup(t)
	srv := fakeAPI(t)
	t.Setenv(EnvToken, pat)
	t.Setenv(EnvAPIURL, srv.URL)
	r := run("", "domains", "check", "free.example")
	if r.code != 0 || !strings.Contains(r.out, "available: yes") || !strings.Contains(r.out, "REGISTER") {
		t.Fatalf("%+v", r)
	}
	if r := run("", "domains", "check", "free.example", "-q"); r.out != "yes\n" {
		t.Fatalf("quiet: %+v", r)
	}
}

func TestMCPInstallLiteralTokenClient(t *testing.T) {
	setup(t)
	file := filepath.Join(t.TempDir(), "cline_mcp_settings.json")
	t.Setenv("HITECHCLOUD_TOKEN", "hbuat_testvalue")
	r := run("", "mcp", "install", "cline", "--file", file, "--yes", "--token-env", "HITECHCLOUD_TOKEN")
	if r.code != 0 {
		t.Fatalf("install: %+v", r)
	}
	data, _ := os.ReadFile(file)
	if !strings.Contains(string(data), "Bearer hbuat_testvalue") || !strings.Contains(string(data), `"streamableHttp"`) {
		t.Fatalf("file: %s", data)
	}
	if st, err := os.Stat(file); err != nil || (runtime.GOOS != "windows" && st.Mode().Perm() != 0o600) {
		t.Fatalf("mode = %v (%v)", st.Mode().Perm(), err)
	}
	if r := run("", "mcp", "install", "roo", "--file", file, "--yes"); r.code != ExitUsage {
		t.Fatalf("roo without token must be refused: %+v", r)
	}
}
