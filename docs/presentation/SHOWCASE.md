<p align="center"><img src="images/banner-en.png" alt="HiTechCloud CLI"></p>

# HiTechCloud CLI: showcase

**English** · [Tiếng Việt](SHOWCASE.vi.md) · [Back to README](../../README.md)

Manage services, domains, DNS, invoices and tickets from your terminal.

Download: [PowerPoint](hitechcloud-cli-en.pptx) · [PDF](hitechcloud-cli-en.pdf)

## Account work you can script

| Before | With this project |
| --- | --- |
| Click through the portal for routine checks | One command, with table, JSON or YAML output |
| A script cannot tell why a call failed | Exit codes separate login, not found, limit and network errors |
| A script changes DNS by mistake | Domain and DNS writes need --yes outside a terminal |
| Each AI app has its own MCP file format | mcp config knows 19 clients |

## What the CLI covers

<img src="images/features-en.png" alt="Account commands; Raw API calls; Profiles; Sandbox; MCP setup; AI Hub">

## How a command is handled

<img src="images/flow-en.png" alt="Read settings → Confirm writes → Call the API → Print and exit">

## What is in the repository

| Part | What it does |
| --- | --- |
| cmd/hitechcloud | Entry point of the binary |
| internal/ | API client, commands, configuration and MCP writers |
| Releases | Archives for amd64 and arm64 with checksums.txt |
| Homebrew formula | Kept in hitechcloudvn/homebrew-tap |

## Three steps to the first list

1. Install with Homebrew, Go or a release archive
2. Create a token at my.hitechcloud.vn, API & MCP
3. Run hitechcloud login, then hitechcloud services list

```bash
brew install hitechcloudvn/tap/hitechcloud-cli

hitechcloud login
hitechcloud whoami
hitechcloud services list
hitechcloud invoices list --status Unpaid
hitechcloud domains check example.vn

hitechcloud services list -o json | jq '.services[].id'
hitechcloud mcp install vscode
```

## Good to know

- **Device sign-in is coming.** login --device is planned; use a token or email and password today
- **No Scoop bucket yet.** On Windows download the zip from the release page
- **Credentials are a local file.** config.json is saved with mode 0600; use HITECHCLOUD_TOKEN to write nothing

## Deck preview

[<img src="images/deck-en.png" alt="Deck preview">](hitechcloud-cli-en.pdf)
