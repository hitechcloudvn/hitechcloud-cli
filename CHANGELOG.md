# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.3.0] - 2026-12-27

### Changed

- README: the OTE environment section lists the simulated calls (`/details`, `/balance`, `/category`,
  `/order`, `/domain/order`, `/certificate/*`, VM power and suspend); related projects add the Terraform
  provider v1.3.1 (signed releases) and HiTechCloud Panel, whose server command `hitechcloudcli` is a
  different tool; download examples use 0.3.0. Agent Skills for the CLI: hitechcloud-skills v0.3.0.

## [0.2.2] - 2026-12-27

### Changed

- README: install with Homebrew (`brew install hitechcloudvn/tap/hitechcloud-cli`), current version in the
  download examples; Agent Skills for the CLI and the whole ecosystem are in hitechcloud-skills v0.2.0.

## [0.2.1] - 2026-12-27

### Added

- `mcp config|install junie`: JetBrains Junie (`~/.junie/mcp/mcp.json`); the printed JSON also works in
  JetBrains AI Assistant (Settings | Tools | AI Assistant | MCP).

## [0.2.0] - 2026-12-27

### Added

- `mcp config|install` for more clients: `gemini` (Gemini CLI), `antigravity` (Antigravity CLI/App),
  `copilot-cli` (GitHub Copilot CLI), `devin` (Devin Desktop, formerly Windsurf, and Devin CLI),
  `cline`, `roo` (Roo Code), `continue`, `zed`, `kiro`, `amazon-q` (Amazon Q Developer IDE) and `visual-studio` (Visual Studio 2022 17.14+ / 2026).
  Clients that cannot read environment variables get the token value itself in a 0600 file;
  Roo Code and Continue require `--token-env`; Zed is OAuth only; Kiro asks for read-only scopes.

### Changed

- `hitechcloud ai` uses the AI Gateway at `https://ai-hub.hitechcloud.vn/gateway/v1` (the old
  `ai-mcpgw.hitechcloud.vn` host is retired).

### Fixed

- `--env production` / `--env ote` now resolve to `https://api.hitechcloud.vn/api` and
  `https://ote.hitechcloud.vn/api`: the public gateway serves the User API under `/api/`, so the
  previous presets returned `404 not_found`.
- `legacy` / `my` are now aliases of `production` (`https://my.hitechcloud.vn/api` redirects 308
  for external callers). README no longer asks to set `HITECHCLOUD_API_URL=https://my.hitechcloud.vn/api`.

## [0.1.0] - 2026-12-27

### Added

- `hitechcloud login` with a personal access token (default) or email + password
  (+ two-factor code when the server asks), multiple profiles, `logout`, `whoami`,
  `profiles list|use`.
- Commands for services, domains (availability check, nameservers), DNS zones and
  records, invoices, support tickets and account balance.
- `hitechcloud api` for raw calls to any User API endpoint.
- `hitechcloud mcp config|install` for Claude Code, Claude Desktop, Cursor, VS Code,
  Windsurf, Codex and ChatGPT.
- `hitechcloud ai models|chat` for HiTechCloud AI Hub (service being rolled out).
- Table, JSON and YAML output, `--quiet`, stable exit codes, retries on 429/503 for
  GET requests, `--debug` with credentials masked.
- Shell completion for bash, zsh, fish and PowerShell.
- Release builds for Linux, macOS and Windows on amd64 and arm64 with SHA-256 checksums.

[Unreleased]: https://github.com/hitechcloudvn/hitechcloud-cli/compare/v0.3.0...HEAD
[0.3.0]: https://github.com/hitechcloudvn/hitechcloud-cli/compare/v0.2.2...v0.3.0
[0.2.2]: https://github.com/hitechcloudvn/hitechcloud-cli/compare/v0.2.1...v0.2.2
[0.2.1]: https://github.com/hitechcloudvn/hitechcloud-cli/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/hitechcloudvn/hitechcloud-cli/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/hitechcloudvn/hitechcloud-cli/releases/tag/v0.1.0
