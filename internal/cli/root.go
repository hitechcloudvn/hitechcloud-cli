// Package cli implements the hitechcloud command tree.
package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/hitechcloudvn/hitechcloud-cli/internal/api"
	"github.com/hitechcloudvn/hitechcloud-cli/internal/config"
	"github.com/hitechcloudvn/hitechcloud-cli/internal/output"
	"github.com/hitechcloudvn/hitechcloud-cli/internal/version"
)

// Environment variables understood by the CLI.
const (
	EnvAPIURL       = "HITECHCLOUD_API_URL"
	EnvEnv          = "HITECHCLOUD_ENV"
	EnvToken        = "HITECHCLOUD_TOKEN"
	EnvRefreshToken = "HITECHCLOUD_REFRESH_TOKEN"
	EnvUsername     = "HITECHCLOUD_USERNAME"
	EnvPassword     = "HITECHCLOUD_PASSWORD"
	EnvProfile      = "HITECHCLOUD_PROFILE"
	EnvAIKey        = "HITECHCLOUD_AI_KEY"
	EnvAIURL        = "HITECHCLOUD_AI_URL"
	EnvAIModel      = "HITECHCLOUD_AI_MODEL"
)

// App holds global flags and I/O for one invocation.
type App struct {
	In  io.Reader
	Out io.Writer
	Err io.Writer

	Getenv func(string) string
	// IsTerminal reports whether stdin is interactive (overridable in tests).
	IsTerminal func() bool
	// ReadSecret reads a hidden line from the terminal.
	ReadSecret func(prompt string) (string, error)

	profile string
	env     string
	apiURL  string
	token   string
	format  string
	quiet   bool
	debug   bool
	timeout time.Duration

	cfg    *config.Config
	reader *bufio.Reader
}

// NewApp returns an App bound to the process environment.
func NewApp(in io.Reader, out, errw io.Writer) *App {
	a := &App{In: in, Out: out, Err: errw, Getenv: os.Getenv}
	a.IsTerminal = func() bool {
		f, ok := a.In.(*os.File)
		return ok && term.IsTerminal(int(f.Fd()))
	}
	a.ReadSecret = func(prompt string) (string, error) {
		fmt.Fprint(a.Err, prompt)
		f, ok := a.In.(*os.File)
		if !ok || !term.IsTerminal(int(f.Fd())) {
			return a.readLine()
		}
		b, err := term.ReadPassword(int(f.Fd()))
		fmt.Fprintln(a.Err)
		return strings.TrimSpace(string(b)), err
	}
	return a
}

// Main runs the CLI and returns the process exit code.
func Main(args []string, in io.Reader, out, errw io.Writer) int {
	a := NewApp(in, out, errw)
	root := a.RootCommand()
	root.SetArgs(args)
	err := root.Execute()
	if err == nil {
		return ExitOK
	}
	fmt.Fprintln(errw, "Error: "+api.RedactString(friendly(err)))
	return ExitCode(err)
}

// RootCommand builds the command tree.
func (a *App) RootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:   "hitechcloud",
		Short: "Command-line client for HiTechCloud customers",
		Long: "hitechcloud manages your HiTechCloud account from the terminal: services, domains, DNS,\n" +
			"invoices, support tickets and MCP connections for AI assistants.\n\n" +
			"Docs: https://developers.hitechcloud.vn/cli",
		Version:       version.Version,
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			if err := output.ValidateFormat(a.format); err != nil {
				return &UsageError{Err: err}
			}
			return nil
		},
	}
	root.SetIn(a.In)
	root.SetOut(a.Out)
	root.SetErr(a.Err)
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return &UsageError{Err: err}
	})
	root.SetVersionTemplate("hitechcloud {{.Version}}\n")

	pf := root.PersistentFlags()
	pf.StringVarP(&a.profile, "profile", "p", "", "configuration profile to use (env "+EnvProfile+")")
	pf.StringVar(&a.env, "env", "", "API environment: production, ote or legacy (env "+EnvEnv+")")
	pf.StringVar(&a.apiURL, "api-url", "", "User API base URL, overrides --env (env "+EnvAPIURL+")")
	pf.StringVar(&a.token, "token", "", "bearer token for this command (env "+EnvToken+"); prefer the environment variable")
	pf.StringVarP(&a.format, "output", "o", output.Table, "output format: table, json or yaml")
	pf.BoolVarP(&a.quiet, "quiet", "q", false, "print only IDs for lists and suppress informational messages")
	pf.BoolVar(&a.debug, "debug", false, "print HTTP requests to stderr (credentials are always masked)")
	pf.DurationVar(&a.timeout, "timeout", 60*time.Second, "HTTP timeout per request")
	_ = root.RegisterFlagCompletionFunc("env", fixedCompletion("production", "ote", "legacy"))
	_ = root.RegisterFlagCompletionFunc("output", fixedCompletion(output.Table, output.JSON, output.YAML))

	root.AddCommand(
		a.loginCommand(), a.logoutCommand(), a.whoamiCommand(), a.profilesCommand(),
		a.servicesCommand(), a.domainsCommand(), a.dnsCommand(),
		a.invoicesCommand(), a.ticketsCommand(), a.balanceCommand(),
		a.apiCommand(), a.mcpCommand(), a.aiCommand(),
		a.versionCommand(),
	)
	root.InitDefaultCompletionCmd()
	return root
}

func fixedCompletion(values ...string) func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
	return func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
		return values, cobra.ShellCompDirectiveNoFileComp
	}
}

func (a *App) printer() *output.Printer {
	return &output.Printer{Out: a.Out, Format: a.format, Quiet: a.quiet}
}

// infof prints an informational message to stderr unless --quiet.
func (a *App) infof(format string, args ...any) {
	if !a.quiet {
		fmt.Fprintf(a.Err, format, args...)
	}
}

func (a *App) config() (*config.Config, error) {
	if a.cfg != nil {
		return a.cfg, nil
	}
	c, err := config.Load()
	if err != nil {
		return nil, err
	}
	a.cfg = c
	return c, nil
}

func (a *App) profileName() (string, error) {
	c, err := a.config()
	if err != nil {
		return "", err
	}
	if a.profile != "" {
		return a.profile, nil
	}
	return c.ProfileName(""), nil
}

// baseURL resolves the User API base URL: --api-url, --env,
// HITECHCLOUD_API_URL, HITECHCLOUD_ENV, the profile, then production.
func (a *App) baseURL(p *config.Profile) (string, error) {
	if a.apiURL != "" {
		return normalizeURL(a.apiURL)
	}
	if a.env != "" {
		return api.ResolvePreset(a.env)
	}
	if v := a.Getenv(EnvAPIURL); v != "" {
		return normalizeURL(v)
	}
	if v := a.Getenv(EnvEnv); v != "" {
		return api.ResolvePreset(v)
	}
	if p != nil && p.APIURL != "" {
		return p.APIURL, nil
	}
	return api.ProductionURL, nil
}

func normalizeURL(u string) (string, error) {
	u = strings.TrimRight(strings.TrimSpace(u), "/")
	if !strings.HasPrefix(u, "https://") && !strings.HasPrefix(u, "http://") {
		return "", &UsageError{Err: fmt.Errorf("API URL must start with https:// (got %q)", u)}
	}
	return u, nil
}

func (a *App) newClient(base, token string) *api.Client {
	c := api.New(base, token, version.UserAgent())
	c.HTTPClient.Timeout = a.timeout
	if a.debug {
		c.Debug = a.Err
	}
	return c
}

// client returns an authenticated API client for the selected profile.
func (a *App) client() (*api.Client, error) {
	cfg, err := a.config()
	if err != nil {
		return nil, err
	}
	name, err := a.profileName()
	if err != nil {
		return nil, err
	}
	prof := cfg.Get(name)
	base, err := a.baseURL(prof)
	if err != nil {
		return nil, err
	}
	token := a.token
	if token == "" {
		token = a.Getenv(EnvToken)
	}
	if token != "" {
		c := a.newClient(base, token)
		if rt := a.Getenv(EnvRefreshToken); rt != "" {
			c.OnUnauthorized = func(ctx context.Context, cl *api.Client) (string, error) {
				t, _, err := cl.RefreshToken(ctx, rt)
				return t, err
			}
		}
		return c, nil
	}
	if prof == nil || prof.Token == "" {
		return nil, ErrNotLoggedIn
	}
	c := a.newClient(base, prof.Token)
	if prof.AuthType == config.AuthJWT && prof.RefreshToken != "" {
		c.OnUnauthorized = func(ctx context.Context, cl *api.Client) (string, error) {
			t, rt, err := cl.RefreshToken(ctx, prof.RefreshToken)
			if err != nil {
				return "", err
			}
			prof.Token, prof.RefreshToken = t, rt
			if serr := cfg.Save(); serr != nil {
				a.infof("warning: could not save refreshed token: %v\n", serr)
			}
			return t, nil
		}
	}
	return c, nil
}

func (a *App) readLine() (string, error) {
	if a.reader == nil {
		a.reader = bufio.NewReader(a.In)
	}
	s, err := a.reader.ReadString('\n')
	if err != nil && (!errors.Is(err, io.EOF) || s == "") {
		if errors.Is(err, io.EOF) {
			return "", errors.New("no input on stdin")
		}
		return "", err
	}
	return strings.TrimSpace(s), nil
}

func (a *App) prompt(label string) (string, error) {
	fmt.Fprint(a.Err, label)
	return a.readLine()
}

// confirm asks before a write. --yes skips the question; without a terminal
// the command is refused.
func (a *App) confirm(yes bool, question string) error {
	if yes {
		return nil
	}
	if !a.IsTerminal() {
		return &UsageError{Err: errors.New("this command changes your account; re-run with --yes to confirm")}
	}
	ans, err := a.prompt(question + " [y/N]: ")
	if err != nil {
		return err
	}
	switch strings.ToLower(ans) {
	case "y", "yes":
		return nil
	}
	return ErrAborted
}

func ctxFor(cmd *cobra.Command) context.Context {
	if ctx := cmd.Context(); ctx != nil {
		return ctx
	}
	return context.Background()
}
