package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/hitechcloudvn/hitechcloud-cli/internal/aihub"
	"github.com/hitechcloudvn/hitechcloud-cli/internal/api"
	"github.com/hitechcloudvn/hitechcloud-cli/internal/mcpconfig"
	"github.com/hitechcloudvn/hitechcloud-cli/internal/output"
	"github.com/hitechcloudvn/hitechcloud-cli/internal/version"
)

var httpMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD"}

func (a *App) apiCommand() *cobra.Command {
	var data string
	var query []string
	cmd := &cobra.Command{
		Use:   "api <METHOD> <path>",
		Short: "Call any User API endpoint",
		Long: "Send a raw request to the User API and print the JSON response.\n" +
			"The path is relative to the API base URL (no /api prefix). GET requests are retried on\n" +
			"429/503. Endpoint reference: https://developers.hitechcloud.vn/user-api",
		Example: "  hitechcloud api GET /details\n" +
			"  hitechcloud api GET /service --query status=Active\n" +
			"  hitechcloud api POST /service/123/label --data '{\"label\":\"web-01\"}'\n" +
			"  hitechcloud api PUT /details --data @profile.json",
		Args:      cobra.ExactArgs(2),
		ValidArgs: httpMethods,
		RunE: func(cmd *cobra.Command, args []string) error {
			method := strings.ToUpper(args[0])
			valid := false
			for _, m := range httpMethods {
				valid = valid || m == method
			}
			if !valid {
				return &UsageError{Err: fmt.Errorf("unsupported method %q", args[0])}
			}
			q := url.Values{}
			for _, kv := range query {
				k, v, ok := strings.Cut(kv, "=")
				if !ok {
					return &UsageError{Err: fmt.Errorf("--query expects key=value, got %q", kv)}
				}
				q.Add(k, v)
			}
			var body any
			if data != "" {
				raw, err := a.readData(data)
				if err != nil {
					return err
				}
				if !json.Valid(raw) {
					return &UsageError{Err: errors.New("--data is not valid JSON")}
				}
				body = json.RawMessage(raw)
			}
			c, err := a.client()
			if err != nil {
				return err
			}
			resp, err := c.Do(ctxFor(cmd), api.Request{Method: method, Path: args[1], Query: q, Body: body})
			if resp != nil && err != nil && !a.quiet && len(resp.Body) > 0 {
				// Show the error body: it usually explains what went wrong.
				fmt.Fprintln(a.Err, api.RedactString(string(resp.Body)))
			}
			if err != nil {
				return err
			}
			if a.quiet || len(resp.Body) == 0 {
				return nil
			}
			var v any
			if jerr := json.Unmarshal(resp.Body, &v); jerr != nil {
				_, werr := a.Out.Write(resp.Body)
				return werr
			}
			p := a.printer()
			if !cmd.Flags().Changed("output") {
				p.Format = output.JSON
			}
			return p.Auto(v)
		},
	}
	cmd.Flags().StringVarP(&data, "data", "d", "", "JSON request body, @file to read a file, or - for stdin")
	cmd.Flags().StringArrayVar(&query, "query", nil, "query parameter key=value (repeatable)")
	return cmd
}

func (a *App) readData(v string) ([]byte, error) {
	switch {
	case v == "-":
		return io.ReadAll(io.LimitReader(a.In, 16<<20))
	case strings.HasPrefix(v, "@"):
		return os.ReadFile(v[1:])
	}
	return []byte(v), nil
}

func (a *App) mcpCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "mcp",
		Short: "Connect AI assistants to the HiTechCloud MCP server",
		Long: "Generate or install configuration that connects AI assistants (Claude, ChatGPT, Codex,\n" +
			"Cursor, VS Code, Windsurf/Devin, Gemini CLI, Antigravity, GitHub Copilot CLI, Cline, Roo Code,\n" +
			"Continue, Zed, Kiro, Amazon Q, Visual Studio, JetBrains Junie) to the HiTechCloud customer MCP server at\n" +
			mcpconfig.DefaultURL + ".\n\n" +
			"Without --token-env the assistant signs you in with HiTechCloud ID (OAuth). With\n" +
			"--token-env NAME it sends the personal access token stored in that environment variable.\n" +
			"Guide: https://developers.hitechcloud.vn/ket-noi-mcp",
	}
	var o mcpconfig.Options
	bind := func(c *cobra.Command) {
		c.Flags().StringVar(&o.TokenEnv, "token-env", "", "environment variable holding a personal access token (hbuat_...)")
		c.Flags().StringVar(&o.Name, "name", mcpconfig.DefaultName, "server name inside the client")
		c.Flags().StringVar(&o.URL, "url", mcpconfig.DefaultURL, "MCP server URL")
	}
	complete := func(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
		if len(args) > 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return mcpconfig.Clients, cobra.ShellCompDirectiveNoFileComp
	}
	clients := strings.Join(mcpconfig.Clients, ", ")

	cfg := &cobra.Command{
		Use:               "config [client]",
		Short:             "Print the configuration for an AI client",
		Long:              "Print ready-to-paste configuration or steps for one client: " + clients + ".",
		Example:           "  hitechcloud mcp config claude-code\n  hitechcloud mcp config cursor --token-env HITECHCLOUD_TOKEN\n  hitechcloud mcp config codex",
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: complete,
		RunE: func(_ *cobra.Command, args []string) error {
			if len(args) == 0 {
				fmt.Fprintf(a.Out, "Supported clients: %s\nExample: hitechcloud mcp config claude-code\n", clients)
				return nil
			}
			s, err := mcpconfig.Render(args[0], o)
			if err != nil {
				return &UsageError{Err: err}
			}
			fmt.Fprint(a.Out, s)
			return nil
		},
	}
	bind(cfg)

	var file string
	var yes bool
	install := &cobra.Command{
		Use:   "install <client>",
		Short: "Write the configuration into the client's config file",
		Long: "Add the HiTechCloud server to the standard user-level config file of a client\n" +
			"(" + clients + "). Existing settings are kept and the old file is backed up next to it.\n" +
			"ChatGPT, and Claude Desktop without --token-env, are configured in their UI instead.\n" +
			"Roo Code and Continue need --token-env. Antigravity, Copilot CLI, Cline and Amazon Q cannot\n" +
			"read environment variables (nor can Visual Studio), so with --token-env the token itself is\n" +
			"written (file mode 0600).",
		Example:           "  hitechcloud mcp install cursor\n  hitechcloud mcp install vscode --token-env HITECHCLOUD_TOKEN --yes",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: complete,
		RunE: func(_ *cobra.Command, args []string) error {
			client := args[0]
			if !mcpconfig.Valid(client) {
				return &UsageError{Err: fmt.Errorf("unknown client %q (supported: %s)", client, clients)}
			}
			opts := o
			if mcpconfig.NeedsTokenValue(client) && opts.TokenEnv != "" {
				opts.TokenValue = a.Getenv(opts.TokenEnv)
			}
			return a.installMCP(client, file, yes, opts)
		},
	}
	bind(install)
	install.Flags().StringVar(&file, "file", "", "config file to edit (default: the client's standard location)")
	install.Flags().BoolVarP(&yes, "yes", "y", false, "do not ask for confirmation")
	cmd.AddCommand(cfg, install)
	return cmd
}

func (a *App) installMCP(client, file string, yes bool, o mcpconfig.Options) error {
	if file == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		p, err := mcpconfig.ConfigPath(client, mcpconfig.Env{GOOS: runtime.GOOS, Home: home, Getenv: a.Getenv})
		if err != nil {
			return &UsageError{Err: err}
		}
		file = p
	}
	existing, err := os.ReadFile(file)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	updated, err := mcpconfig.Merge(client, existing, o)
	if err != nil {
		return &UsageError{Err: err}
	}
	if err := a.confirm(yes, fmt.Sprintf("Add MCP server %q to %s?", nameOr(o.Name), file)); err != nil {
		return err
	}
	mode := os.FileMode(0o600)
	if st, err := os.Stat(file); err == nil {
		mode = st.Mode().Perm()
		backup := file + ".bak-" + time.Now().Format("20060102-150405")
		if err := os.WriteFile(backup, existing, mode); err != nil {
			return fmt.Errorf("backup %s: %w", file, err)
		}
		a.infof("Backed up the old file to %s\n", backup)
	}
	if o.TokenValue != "" {
		mode = 0o600 // the file now contains a token
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(file, updated, mode); err != nil {
		return err
	}
	a.infof("Added %q to %s. Restart the client to load it.\n", nameOr(o.Name), file)
	if o.TokenEnv == "" && client != mcpconfig.ClaudeDesktop {
		a.infof("The client will ask you to sign in with HiTechCloud ID on first use.\n")
	}
	if client == mcpconfig.Continue {
		a.infof("Add %s=<your token> to ~/.continue/.env so Continue can read it.\n", o.TokenEnv)
	}
	return nil
}

func nameOr(n string) string {
	if n == "" {
		return mcpconfig.DefaultName
	}
	return n
}

func (a *App) aiCommand() *cobra.Command {
	var base string
	cmd := &cobra.Command{
		Use:   "ai",
		Short: "Use HiTechCloud AI Hub models (AI Gateway)",
		Long: "Call the OpenAI-compatible model API of HiTechCloud AI Hub.\n\n" +
			"Create an API key at " + aihub.HubURL + " and export " + EnvAIKey + ".\n" +
			"Docs: https://developers.hitechcloud.vn/ai-hub",
	}
	cmd.PersistentFlags().StringVar(&base, "ai-url", "", "model API base URL (env "+EnvAIURL+", default "+aihub.DefaultBaseURL+")")
	newClient := func() *aihub.Client {
		u := base
		if u == "" {
			u = a.Getenv(EnvAIURL)
		}
		if u == "" {
			u = aihub.DefaultBaseURL
		}
		c := aihub.New(u, a.Getenv(EnvAIKey), version.UserAgent())
		c.HTTPClient.Timeout = max(a.timeout, 120*time.Second)
		return c
	}
	models := &cobra.Command{
		Use:   "models",
		Short: "List available models",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			v, err := newClient().Models(ctxFor(cmd))
			if err != nil {
				return err
			}
			return a.printer().List(output.ExtractList(v, "data"), []output.Column{
				output.Col("id", "id"), output.Col("owned by", "owned_by"),
			}, v)
		},
	}
	var model, system string
	var noStream bool
	chat := &cobra.Command{
		Use:     "chat [prompt]",
		Short:   "Send a prompt to a model (reads stdin when no prompt is given)",
		Example: "  hitechcloud ai chat --model <model-id> \"Summarise RFC 8628 in two sentences\"\n  cat notes.txt | hitechcloud ai chat --model <model-id>",
		RunE: func(cmd *cobra.Command, args []string) error {
			if model == "" {
				model = a.Getenv(EnvAIModel)
			}
			if model == "" {
				return &UsageError{Err: errors.New("pass --model (list them with `hitechcloud ai models`) or set " + EnvAIModel)}
			}
			prompt := strings.Join(args, " ")
			if prompt == "" {
				b, err := io.ReadAll(io.LimitReader(a.In, 4<<20))
				if err != nil {
					return err
				}
				prompt = strings.TrimSpace(string(b))
			}
			if prompt == "" {
				return &UsageError{Err: errors.New("empty prompt")}
			}
			var msgs []aihub.Message
			if system != "" {
				msgs = append(msgs, aihub.Message{Role: "system", Content: system})
			}
			msgs = append(msgs, aihub.Message{Role: "user", Content: prompt})
			return newClient().Chat(ctxFor(cmd), model, msgs, !noStream, a.Out)
		},
	}
	chat.Flags().StringVarP(&model, "model", "m", "", "model ID (env "+EnvAIModel+")")
	chat.Flags().StringVar(&system, "system", "", "system prompt")
	chat.Flags().BoolVar(&noStream, "no-stream", false, "wait for the full answer instead of streaming")
	cmd.AddCommand(models, chat)
	return cmd
}

func (a *App) versionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			info := map[string]any{
				"version": version.Version, "commit": version.Commit, "date": version.Date,
				"go": runtime.Version(), "platform": runtime.GOOS + "/" + runtime.GOARCH,
			}
			if a.format != output.Table {
				return a.printer().Raw(info)
			}
			if a.quiet {
				fmt.Fprintln(a.Out, version.Version)
				return nil
			}
			fmt.Fprintf(a.Out, "hitechcloud %s (commit %s, built %s, %s, %s)\n",
				version.Version, version.Commit, version.Date, runtime.Version(), info["platform"])
			return nil
		},
	}
}
