# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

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

[Unreleased]: https://github.com/hitechcloudvn/hitechcloud-cli/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/hitechcloudvn/hitechcloud-cli/releases/tag/v0.1.0
