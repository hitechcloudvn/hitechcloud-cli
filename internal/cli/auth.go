package cli

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hitechcloudvn/hitechcloud-cli/internal/api"
	"github.com/hitechcloudvn/hitechcloud-cli/internal/config"
	"github.com/hitechcloudvn/hitechcloud-cli/internal/output"
)

type loginOptions struct {
	password bool
	device   bool
	username string
	otp      string
	noVerify bool
}

func (a *App) loginCommand() *cobra.Command {
	var o loginOptions
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Sign in and save credentials to a profile",
		Long: "Sign in to the HiTechCloud User API.\n\n" +
			"By default you paste a personal access token (hbuat_...) created at\n" +
			"my.hitechcloud.vn -> API & MCP. The token is read from --token, from stdin when it is\n" +
			"not a terminal, or from a hidden prompt.\n\n" +
			"With --password you sign in with email and password; if your account uses two-factor\n" +
			"authentication and the server asks for it, you are prompted for the code.\n" +
			"Credentials are stored in ~/.config/hitechcloud/config.json with mode 0600.",
		Example: "  hitechcloud login\n" +
			"  echo \"$HITECHCLOUD_TOKEN\" | hitechcloud login --profile ci\n" +
			"  hitechcloud login --password --username you@example.com",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := ctxFor(cmd)
			switch {
			case o.device:
				return &UsageError{Err: errors.New("device sign-in with HiTechCloud ID is coming soon; use a personal access token (hitechcloud login) for now")}
			case o.password:
				return a.loginPassword(ctx, o)
			default:
				return a.loginToken(ctx, o)
			}
		},
	}
	f := cmd.Flags()
	f.BoolVar(&o.password, "password", false, "sign in with email and password instead of a token")
	f.StringVar(&o.username, "username", "", "email for --password (env "+EnvUsername+")")
	f.StringVar(&o.otp, "otp", "", "two-factor code, if the server asks for one")
	f.BoolVar(&o.noVerify, "no-verify", false, "save the token without checking it against the API")
	f.BoolVar(&o.device, "device", false, "sign in with HiTechCloud ID in a browser (coming soon)")
	_ = f.MarkHidden("device")
	return cmd
}

func (a *App) loginToken(ctx context.Context, o loginOptions) error {
	token := strings.TrimSpace(a.token)
	switch {
	case token == "-" || (token == "" && !a.IsTerminal()):
		t, err := a.readLine()
		if err != nil {
			return &UsageError{Err: fmt.Errorf("read token from stdin: %w", err)}
		}
		token = t
	case token == "":
		t, err := a.ReadSecret("Personal access token (hbuat_...): ")
		if err != nil {
			return err
		}
		token = t
	}
	if token == "" {
		return &UsageError{Err: errors.New("empty token")}
	}
	if !strings.HasPrefix(token, "hbuat_") {
		a.infof("warning: token does not start with hbuat_; saving it anyway\n")
	}
	prof := &config.Profile{AuthType: config.AuthPAT, Token: token}
	return a.saveLogin(ctx, prof, o.noVerify)
}

func (a *App) loginPassword(ctx context.Context, o loginOptions) error {
	user := o.username
	if user == "" {
		user = a.Getenv(EnvUsername)
	}
	if user == "" {
		u, err := a.prompt("Email: ")
		if err != nil {
			return err
		}
		user = u
	}
	pass := a.Getenv(EnvPassword)
	if pass == "" {
		p, err := a.ReadSecret("Password: ")
		if err != nil {
			return err
		}
		pass = p
	}
	if user == "" || pass == "" {
		return &UsageError{Err: errors.New("email and password are required")}
	}
	cfg, err := a.config()
	if err != nil {
		return err
	}
	name, _ := a.profileName()
	base, err := a.baseURL(cfg.Get(name))
	if err != nil {
		return err
	}
	c := a.newClient(base, "")
	res, err := c.Login(ctx, user, pass, "", "")
	if errors.Is(err, api.ErrMFARequired) {
		code := o.otp
		if code == "" {
			if !a.IsTerminal() {
				return &UsageError{Err: errors.New("the server asks for a two-factor code: pass --otp")}
			}
			if code, err = a.prompt("Two-factor code: "); err != nil {
				return err
			}
		}
		res, err = c.Login(ctx, user, pass, code, res.MFAToken)
	}
	if err != nil {
		if api.IsStatus(err, http.StatusUnauthorized) || api.IsStatus(err, http.StatusBadRequest) {
			return fmt.Errorf("login failed: %w", err)
		}
		return err
	}
	prof := &config.Profile{AuthType: config.AuthJWT, Token: res.Token, RefreshToken: res.Refresh}
	return a.saveLogin(ctx, prof, false)
}

func (a *App) saveLogin(ctx context.Context, prof *config.Profile, noVerify bool) error {
	cfg, err := a.config()
	if err != nil {
		return err
	}
	name, err := a.profileName()
	if err != nil {
		return err
	}
	base, err := a.baseURL(cfg.Get(name))
	if err != nil {
		return err
	}
	prof.APIURL = base
	if !noVerify {
		c := a.newClient(base, prof.Token)
		id, err := fetchIdentity(ctx, c)
		if err != nil {
			return fmt.Errorf("could not verify credentials against %s: %w", base, err)
		}
		prof.ClientID, prof.Email = id.ClientID, id.Email
	}
	cfg.Set(name, prof)
	if err := cfg.Save(); err != nil {
		return err
	}
	who := prof.Email
	if who == "" {
		who = "token"
	}
	a.infof("Logged in as %s (profile %q, %s). Saved to %s\n", who, name, base, cfg.File())
	return nil
}

func (a *App) logoutCommand() *cobra.Command {
	var all bool
	cmd := &cobra.Command{
		Use:   "logout",
		Short: "Remove saved credentials",
		Long: "Remove the saved credentials of the current profile (or all profiles).\n" +
			"Email/password sessions are also logged out on the server. Personal access tokens stay\n" +
			"valid until you revoke them at my.hitechcloud.vn -> API & MCP.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := a.config()
			if err != nil {
				return err
			}
			names := cfg.Names()
			if !all {
				n, err := a.profileName()
				if err != nil {
					return err
				}
				names = []string{n}
			}
			removed := 0
			for _, n := range names {
				p := cfg.Get(n)
				if p == nil {
					continue
				}
				if p.AuthType == config.AuthJWT && p.Token != "" {
					c := a.newClient(p.APIURL, p.Token)
					if _, err := c.Do(ctxFor(cmd), api.Request{Method: http.MethodPost, Path: "/logout"}); err != nil {
						a.infof("warning: server logout for profile %q failed: %v\n", n, err)
					}
				}
				cfg.Delete(n)
				removed++
			}
			if removed == 0 {
				a.infof("No saved credentials.\n")
				return nil
			}
			if err := cfg.Save(); err != nil {
				return err
			}
			a.infof("Removed %d profile(s).\n", removed)
			return nil
		},
	}
	cmd.Flags().BoolVar(&all, "all", false, "remove every profile")
	return cmd
}

// identity is the non-sensitive subset of GET /details shown by whoami.
type identity struct {
	ClientID string `json:"client_id" yaml:"client_id"`
	Name     string `json:"name" yaml:"name"`
	Email    string `json:"email" yaml:"email"`
}

func fetchIdentity(ctx context.Context, c *api.Client) (*identity, error) {
	v, err := c.Get(ctx, "/details", nil)
	if err != nil {
		return nil, err
	}
	m, _ := v.(map[string]any)
	client, ok := m["client"].(map[string]any)
	if !ok {
		client = m
	}
	str := func(keys ...string) string {
		for _, k := range keys {
			if s := output.Cell(client[k]); s != "" {
				return s
			}
		}
		return ""
	}
	name := strings.TrimSpace(str("firstname", "first_name") + " " + str("lastname", "last_name"))
	if name == "" {
		name = str("name", "companyname")
	}
	return &identity{ClientID: str("id", "client_id"), Name: name, Email: str("email")}, nil
}

func (a *App) whoamiCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "whoami",
		Short: "Show the signed-in account (name, email, client ID)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := a.client()
			if err != nil {
				return err
			}
			id, err := fetchIdentity(ctxFor(cmd), c)
			if err != nil {
				return err
			}
			name, _ := a.profileName()
			if a.quiet {
				fmt.Fprintln(a.Out, id.ClientID)
				return nil
			}
			obj := map[string]any{"client_id": id.ClientID, "name": id.Name, "email": id.Email, "profile": name, "api_url": c.BaseURL}
			return a.printer().Object(obj, obj)
		},
	}
}

func (a *App) profilesCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "profiles", Short: "List or switch saved profiles"}
	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List saved profiles",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			cfg, err := a.config()
			if err != nil {
				return err
			}
			rows := []map[string]any{}
			for _, n := range cfg.Names() {
				p := cfg.Get(n)
				cur := ""
				if n == cfg.ProfileName("") {
					cur = "*"
				}
				rows = append(rows, map[string]any{"current": cur, "name": n, "api_url": p.APIURL, "auth": p.AuthType, "email": p.Email})
			}
			return a.printer().List(rows, []output.Column{
				output.Col("name", "name"), output.Col("current", "current"), output.Col("auth", "auth"),
				output.Col("email", "email"), output.Col("api url", "api_url"),
			}, rows)
		},
	}, &cobra.Command{
		Use:   "use <name>",
		Short: "Make a profile the default",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			cfg, err := a.config()
			if err != nil {
				return err
			}
			if cfg.Get(args[0]) == nil {
				return &UsageError{Err: fmt.Errorf("profile %q does not exist", args[0])}
			}
			cfg.CurrentProfile = args[0]
			if err := cfg.Save(); err != nil {
				return err
			}
			a.infof("Now using profile %q.\n", args[0])
			return nil
		},
	})
	return cmd
}
