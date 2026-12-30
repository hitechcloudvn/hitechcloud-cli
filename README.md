<p align="center"><img src="docs/presentation/images/banner-en.png" alt="HiTechCloud CLI: Manage services, domains, DNS, invoices and tickets from your terminal"></p>

# HiTechCloud CLI

**English** · [Tiếng Việt](README.vi.md)

`hitechcloud` is the official command line for HiTechCloud customers. It is a single static binary for Linux, macOS and Windows that works with your services, domains, DNS, invoices and tickets, calls any [User API](https://developers.hitechcloud.vn/user-api) endpoint, and writes the [MCP](https://developers.hitechcloud.vn/ket-noi-mcp) configuration for AI assistants. Full documentation: <https://developers.hitechcloud.vn/cli>.

**Showcase**: [features, flow, components](docs/presentation/SHOWCASE.md) · **Overview deck**: [PowerPoint](docs/presentation/hitechcloud-cli-en.pptx), [PDF](docs/presentation/hitechcloud-cli-en.pdf)

<p align="center"><img src="docs/presentation/images/features-en.png" alt="What the CLI covers: Account commands; Raw API calls; Profiles; Sandbox; MCP setup; AI Hub"></p>

## How it works

<p align="center"><img src="docs/presentation/images/flow-en.png" alt="Read settings → Confirm writes → Call the API → Print and exit"></p>

## Install

### Prebuilt binaries

Download an archive for your platform from the
[latest release](https://github.com/hitechcloudvn/hitechcloud-cli/releases/latest) and put
`hitechcloud` on your `PATH`. Verify the download with `checksums.txt` (SHA-256).

```bash
# Linux / macOS
VERSION=0.3.0
OS=$(uname -s | tr '[:upper:]' '[:lower:]')          # linux or darwin
ARCH=$(uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/')
NAME="hitechcloud_${VERSION}_${OS}_${ARCH}"
curl -fsSLO "https://github.com/hitechcloudvn/hitechcloud-cli/releases/download/v${VERSION}/${NAME}.tar.gz"
curl -fsSLO "https://github.com/hitechcloudvn/hitechcloud-cli/releases/download/v${VERSION}/checksums.txt"
grep " ${NAME}.tar.gz\$" checksums.txt | sha256sum -c -     # macOS: shasum -a 256 -c -
tar -xzf "${NAME}.tar.gz"
sudo install -m 0755 "${NAME}/hitechcloud" /usr/local/bin/hitechcloud
hitechcloud version
```

```powershell
# Windows (PowerShell)
$Version = "0.3.0"
$Name = "hitechcloud_${Version}_windows_amd64"
Invoke-WebRequest "https://github.com/hitechcloudvn/hitechcloud-cli/releases/download/v$Version/$Name.zip" -OutFile "$Name.zip"
Expand-Archive "$Name.zip" -DestinationPath .
# move $Name\hitechcloud.exe to a folder on your PATH
```

### With Go

```bash
go install github.com/hitechcloudvn/hitechcloud-cli/cmd/hitechcloud@latest
```

### Homebrew

```bash
brew install hitechcloudvn/tap/hitechcloud-cli
```

The formula lives in [hitechcloudvn/homebrew-tap](https://github.com/hitechcloudvn/homebrew-tap) and
installs the release archives (SHA-256 checked). There is no official Scoop bucket yet; on Windows use
the zip above.

## Quick start

```bash
# 1. Create a personal access token at my.hitechcloud.vn -> API & MCP, then:
hitechcloud login                 # paste the hbuat_... token (input is hidden)
hitechcloud whoami

# 2. Look around
hitechcloud services list
hitechcloud domains list
hitechcloud invoices list --status Unpaid
hitechcloud tickets list
hitechcloud balance

# 3. Script it
hitechcloud services list -o json | jq '.services[] | {id, domain, status}'
hitechcloud services list -q      # IDs only
```

## API environments

| `--env` | Base URL | Notes |
|---|---|---|
| `production` (default) | `https://api.hitechcloud.vn/api` | your real account |
| `ote` | `https://ote.hitechcloud.vn/api` | sandbox with sample data; demo account `demo@ote.hitechcloud.vn` / `ote-demo-2026` |
| `legacy` (alias `my`) | `https://api.hitechcloud.vn/api` | compatibility alias of `production` (`https://my.hitechcloud.vn/api` now redirects 308 there) |

Resolution order: `--api-url`, `--env`, `HITECHCLOUD_API_URL`, `HITECHCLOUD_ENV`, the URL saved
in the profile, then production. The `/api` prefix is part of the base URL.

OTE simulates the calls an integration needs, with simulated state and no billing: `/details`,
`/balance`, `/category`, `/order`, `/domain/order`, `/certificate/*`, and VM power and suspend under
`/service/{id}/vms/...`. Other calls may answer `501 ote_not_simulated`. Try orders there first, for
example `hitechcloud --env ote api GET /category`.

## Authentication

| Method | Command | Best for |
|---|---|---|
| Personal access token (`hbuat_...`) | `hitechcloud login` | everyday use, scripts, CI |
| Token from the environment | `export HITECHCLOUD_TOKEN=hbuat_...` | CI, containers (nothing written to disk) |
| Email + password (+ 2FA) | `hitechcloud login --password` | when you have no token yet |
| HiTechCloud ID device sign-in | `hitechcloud login --device` | coming soon |

* Tokens are created at **my.hitechcloud.vn -> API & MCP**, with scopes and an expiry.
* `login` reads the token from `--token`, from stdin when it is not a terminal
  (`echo "$TOKEN" | hitechcloud login`), or from a hidden prompt, then checks it with
  `GET /details` before saving.
* `login --password` takes the email from `--username` or `HITECHCLOUD_USERNAME` and the
  password from `HITECHCLOUD_PASSWORD` or a hidden prompt. If the server asks for a
  two-factor code, you are prompted for it (or pass `--otp`). The access token is refreshed
  automatically with the saved refresh token.
* Credentials are stored in `~/.config/hitechcloud/config.json` (`%APPDATA%\hitechcloud` on
  Windows; override with `HITECHCLOUD_CONFIG_DIR`) with mode `0600`.
* Use several accounts with `--profile NAME` (or `HITECHCLOUD_PROFILE`), list them with
  `hitechcloud profiles list` and switch with `hitechcloud profiles use NAME`.
* `logout` removes the saved credentials. A personal access token remains valid until you
  revoke it on my.hitechcloud.vn.

## Commands

| Command | Description |
|---|---|
| `login`, `logout`, `whoami` | sign in, sign out, show name / email / client ID |
| `profiles list`, `profiles use <name>` | manage saved profiles |
| `services list`, `services get <id>` | services (`--status`, `--page`, `--per-page`) |
| `domains list`, `domains get <id\|name>` | domains |
| `domains check <name>` | domain availability |
| `domains ns get <id\|name>` | nameservers |
| `domains ns set <id\|name> <ns1> <ns2> [ns3] [ns4] --yes` | change nameservers |
| `dns zones` | DNS zones of DNS hosting services |
| `dns records list <service-id> <zone-id>` | records of a zone |
| `dns records add <service-id> <zone-id> --name --type --content [--ttl] [--priority] --yes` | add a record |
| `dns records delete <service-id> <zone-id> <record-id> --yes` | delete a record |
| `invoices list`, `invoices get <id>` | invoices (`--status`) |
| `tickets list`, `tickets get <number>` | support tickets |
| `tickets departments` | departments to use with `tickets create` |
| `tickets create --department <id> --subject <s> --message <m\|->` | open a ticket |
| `tickets reply <number> --message <m\|->` | reply to a ticket |
| `balance` | account balance and credit |
| `api <METHOD> <path> [--data JSON\|@file\|-] [--query k=v]` | raw User API call |
| `mcp config <client>`, `mcp install <client>` | connect AI assistants (see below) |
| `ai models`, `ai chat` | HiTechCloud AI Hub models (AI Gateway) |
| `completion bash\|zsh\|fish\|powershell` | shell completion script |
| `version` | version information |

Commands that change your account (`domains ns set`, `dns records add|delete`) ask for
confirmation in a terminal and require `--yes` in scripts.

### Global flags

| Flag | Description |
|---|---|
| `-o, --output table\|json\|yaml` | output format (JSON/YAML contain the full API response) |
| `-q, --quiet` | only IDs for lists, no informational messages |
| `-p, --profile NAME` | profile to use |
| `--env NAME`, `--api-url URL` | API environment or explicit base URL |
| `--token TOKEN` | token for one command (prefer `HITECHCLOUD_TOKEN`) |
| `--debug` | print HTTP requests to stderr; tokens, passwords and refresh tokens are always masked |
| `--timeout 60s` | HTTP timeout per request |

GET requests that receive `429 Too Many Requests` or `503 Service Unavailable` are retried
up to three times, honouring `Retry-After` (exponential backoff with jitter otherwise).
Writes are never retried automatically.

### Exit codes

| Code | Meaning |
|---|---|
| 0 | success |
| 1 | error (API error, aborted confirmation, ...) |
| 2 | invalid usage, or a write without `--yes` in a non-interactive shell |
| 3 | not logged in, token invalid or expired (401), or permission denied (403) |
| 4 | not found (404) |
| 5 | rate limited or service unavailable (429/503) after retries |
| 6 | network error: the server could not be reached |

### Environment variables

| Variable | Purpose |
|---|---|
| `HITECHCLOUD_API_URL` | User API base URL |
| `HITECHCLOUD_ENV` | `production`, `ote` or `legacy` |
| `HITECHCLOUD_TOKEN` | bearer token (personal access token or JWT) |
| `HITECHCLOUD_REFRESH_TOKEN` | refresh token used with a JWT in `HITECHCLOUD_TOKEN` |
| `HITECHCLOUD_USERNAME`, `HITECHCLOUD_PASSWORD` | credentials for `login --password` |
| `HITECHCLOUD_PROFILE` | profile name |
| `HITECHCLOUD_CONFIG_DIR` | configuration directory |
| `HITECHCLOUD_AI_KEY`, `HITECHCLOUD_AI_URL`, `HITECHCLOUD_AI_MODEL` | AI Hub key, base URL and default model |

## Connect AI assistants (MCP)

The [HiTechCloud customer MCP server](https://developers.hitechcloud.vn/mcp-khach-hang)
(`https://mcp.hitechcloud.vn/mcp`) lets AI assistants work on your account with the scopes
you grant. By default the assistant signs you in with HiTechCloud ID (OAuth); with
`--token-env NAME` it sends the personal access token stored in that environment variable.

```bash
hitechcloud mcp config claude-code
# claude mcp add --transport http hitechcloud https://mcp.hitechcloud.vn/mcp

hitechcloud mcp config cursor --token-env HITECHCLOUD_TOKEN
hitechcloud mcp install vscode        # asks first, backs up the old file
```

| Client | `mcp config` prints | `mcp install` writes |
|---|---|---|
| `claude-code` | `claude mcp add ...` command | `~/.claude.json` |
| `claude-desktop` | Connectors steps (or an `mcp-remote` entry with `--token-env`) | `claude_desktop_config.json` (only with `--token-env`) |
| `cursor` | `mcp.json` snippet | `~/.cursor/mcp.json` |
| `vscode` | `mcp.json` snippet | user profile `mcp.json` |
| `windsurf` | `mcp_config.json` snippet | `~/.codeium/windsurf/mcp_config.json` |
| `codex` | `config.toml` section | `~/.codex/config.toml` (or `$CODEX_HOME`) |
| `chatgpt` | Connectors steps | configured in the ChatGPT UI |
| `gemini` | `settings.json` snippet, then `/mcp auth` | `~/.gemini/settings.json` |
| `antigravity` | `mcp_config.json` snippet | `~/.gemini/config/mcp_config.json` (token stored in the file, 0600) |
| `copilot-cli` | `copilot mcp add ...` command | `~/.copilot/mcp-config.json` (or `$COPILOT_HOME`; token stored, 0600) |
| `devin` | Devin Desktop (formerly Windsurf) / Devin CLI snippet | `~/.config/devin/mcp_config.json` (Windows `%APPDATA%\devin`) |
| `cline` | `cline_mcp_settings.json` snippet | `~/.cline/data/settings/cline_mcp_settings.json` (token stored, 0600) |
| `roo` | Roo Code `mcp.json` snippet (needs `--token-env`) | VS Code `globalStorage/rooveterinaryinc.roo-cline/settings/mcp_settings.json` |
| `continue` | Continue YAML block (needs `--token-env`) | `~/.continue/mcpServers/hitechcloud.yaml` (token goes in `~/.continue/.env`) |
| `zed` | `context_servers` snippet (OAuth only) | `~/.config/zed/settings.json` (Windows `%APPDATA%\Zed`) |
| `kiro` | `mcp.json` snippet with read-only `oauthScopes` | `~/.kiro/settings/mcp.json` |
| `amazon-q` | Amazon Q Developer IDE `mcp.json` snippet | `~/.aws/amazonq/mcp.json` (token stored, 0600) |
| `visual-studio` | Visual Studio 2022 17.14+ / 2026 `.mcp.json` snippet | `%USERPROFILE%\.mcp.json` (token stored, keep it out of source control) |
| `junie` | JetBrains Junie / AI Assistant `mcp.json` snippet | `~/.junie/mcp/mcp.json` (token stored, 0600) |

`mcp install` keeps existing settings, writes a timestamped backup next to the file and
refuses files with comments (JSONC). Use `--file` to target another file (for example a
workspace `.vscode/mcp.json`). Actions that cost money or destroy data always require the
assistant to ask you first. See <https://developers.hitechcloud.vn/ket-noi-mcp>.

## HiTechCloud AI Hub

`hitechcloud ai` calls the OpenAI-compatible model API of
[HiTechCloud AI Hub](https://developers.hitechcloud.vn/ai-hub)
(`https://ai-hub.hitechcloud.vn/gateway/v1`). Create the `sk-...` key in AI Hub → AI Gateway → API keys.

```bash
export HITECHCLOUD_AI_KEY=...          # create a key at https://ai-hub.hitechcloud.vn
hitechcloud ai models
hitechcloud ai chat --model <model-id> "Explain DNSSEC in one paragraph"
```

## Shell completion

```bash
hitechcloud completion bash > /etc/bash_completion.d/hitechcloud
hitechcloud completion zsh > "${fpath[1]}/_hitechcloud"
hitechcloud completion fish > ~/.config/fish/completions/hitechcloud.fish
hitechcloud completion powershell | Out-String | Invoke-Expression
```

## Development

[![CI](https://github.com/hitechcloudvn/hitechcloud-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/hitechcloudvn/hitechcloud-cli/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/hitechcloudvn/hitechcloud-cli)](https://github.com/hitechcloudvn/hitechcloud-cli/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

```bash
go test ./...
go vet ./...
golangci-lint run
go build -o hitechcloud ./cmd/hitechcloud
```

Releases are built by GitHub Actions when a `v*` tag is pushed.

## Related projects

| Project | Description |
|---|---|
| [hitechcloud-sdk](https://github.com/hitechcloudvn/hitechcloud-sdk) | User API SDKs for many languages ([docs](https://developers.hitechcloud.vn/sdk)) |
| [hitechcloud-skills](https://github.com/hitechcloudvn/hitechcloud-skills) | Agent Skills and the Claude Code plugin ([docs](https://developers.hitechcloud.vn/claude-plugin)) |
| [hitechcloud-vscode](https://github.com/hitechcloudvn/hitechcloud-vscode) | VS Code extension ([docs](https://developers.hitechcloud.vn/vscode)) |
| [terraform-provider-hitechcloud](https://github.com/hitechcloudvn/terraform-provider-hitechcloud) | Terraform / OpenTofu provider `hitechcloudvn/hitechcloud` v1.3.1, GPG-signed releases |
| [HiTechCloud Panel](https://panel.hitechcloud.vn) | Hosting control panel for your own Linux server. Its server-side command is `hitechcloudcli` (for example `hitechcloudcli license <key>`), a different tool from this CLI. Signed builds: [hitechcloud-panel-releases](https://github.com/hitechcloudvn/hitechcloud-panel-releases) |

Documentation: [CLI](https://developers.hitechcloud.vn/cli) ·
[User API](https://developers.hitechcloud.vn/user-api) ·
[Connect MCP](https://developers.hitechcloud.vn/ket-noi-mcp) ·
[Customer MCP](https://developers.hitechcloud.vn/mcp-khach-hang) ·
Service status: <https://hitechcloud.vn/trang-thai-dich-vu/>

## Support

Open a support ticket on [my.hitechcloud.vn](https://my.hitechcloud.vn) or report CLI bugs in
[GitHub issues](https://github.com/hitechcloudvn/hitechcloud-cli/issues). Never paste tokens
or passwords in issues; `--debug` output already masks them.

## License

[MIT](LICENSE)

## Project documents

[License](LICENSE) · [Security policy](SECURITY.md) · [Contributing](CONTRIBUTING.md) · [Code of conduct](CODE_OF_CONDUCT.md) · [Support](SUPPORT.md) · [Changelog](CHANGELOG.md)
