<p align="center"><img src="docs/presentation/images/banner-vi.png" alt="HiTechCloud CLI: Quản lý dịch vụ, tên miền, DNS, hoá đơn và phiếu hỗ trợ từ terminal"></p>

# HiTechCloud CLI

[English](README.md) · **Tiếng Việt**

`hitechcloud` là công cụ dòng lệnh chính thức cho khách hàng HiTechCloud. Chỉ một tệp chạy tĩnh cho Linux, macOS và Windows để làm việc với dịch vụ, tên miền, DNS, hoá đơn, phiếu hỗ trợ, gọi mọi endpoint [User API](https://developers.hitechcloud.vn/user-api) và ghi cấu hình [MCP](https://developers.hitechcloud.vn/ket-noi-mcp) cho trợ lý AI. Tài liệu đầy đủ: <https://developers.hitechcloud.vn/cli>.

**Showcase**: [tính năng, luồng xử lý, thành phần](docs/presentation/SHOWCASE.vi.md) · **Bài giới thiệu**: [PowerPoint](docs/presentation/hitechcloud-cli-vi.pptx), [PDF](docs/presentation/hitechcloud-cli-vi.pdf)

<p align="center"><img src="docs/presentation/images/features-vi.png" alt="CLI làm được những gì: Lệnh tài khoản; Gọi API trực tiếp; Profile; Sandbox; Cấu hình MCP; AI Hub"></p>

## Cách hoạt động

<p align="center"><img src="docs/presentation/images/flow-vi.png" alt="Đọc thiết lập → Xác nhận lệnh ghi → Gọi API → In và thoát"></p>

## Cài đặt

### Bản dựng sẵn

Tải gói cho nền tảng của bạn ở
[bản phát hành mới nhất](https://github.com/hitechcloudvn/hitechcloud-cli/releases/latest) rồi
đặt `hitechcloud` vào `PATH`. Kiểm tra tệp tải về bằng `checksums.txt` (SHA-256).

```bash
# Linux / macOS
VERSION=0.3.0
OS=$(uname -s | tr '[:upper:]' '[:lower:]')          # linux hoặc darwin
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
# chuyển $Name\hitechcloud.exe vào một thư mục nằm trong PATH
```

### Bằng Go

```bash
go install github.com/hitechcloudvn/hitechcloud-cli/cmd/hitechcloud@latest
```

### Homebrew

```bash
brew install hitechcloudvn/tap/hitechcloud-cli
```

Formula nằm ở [hitechcloudvn/homebrew-tap](https://github.com/hitechcloudvn/homebrew-tap) và tải đúng
gói trong bản phát hành (kiểm SHA-256). Chưa có bucket Scoop chính thức; trên Windows dùng gói zip ở trên.

## Bắt đầu nhanh

```bash
# 1. Tạo token cá nhân ở my.hitechcloud.vn -> API & MCP, rồi:
hitechcloud login                 # dán token hbuat_... (không hiện khi gõ)
hitechcloud whoami

# 2. Xem tài khoản
hitechcloud services list
hitechcloud domains list
hitechcloud invoices list --status Unpaid
hitechcloud tickets list
hitechcloud balance

# 3. Dùng trong script
hitechcloud services list -o json | jq '.services[] | {id, domain, status}'
hitechcloud services list -q      # chỉ in mã
```

## Môi trường API

| `--env` | Địa chỉ gốc | Ghi chú |
|---|---|---|
| `production` (mặc định) | `https://api.hitechcloud.vn/api` | tài khoản thật |
| `ote` | `https://ote.hitechcloud.vn/api` | sandbox dữ liệu mẫu; tài khoản demo `demo@ote.hitechcloud.vn` / `ote-demo-2026` |
| `legacy` (bí danh `my`) | `https://api.hitechcloud.vn/api` | bí danh tương thích của `production` (`https://my.hitechcloud.vn/api` nay chuyển hướng 308 sang đây) |

Thứ tự ưu tiên: `--api-url`, `--env`, `HITECHCLOUD_API_URL`, `HITECHCLOUD_ENV`, địa chỉ lưu trong
hồ sơ, cuối cùng là production. Tiền tố `/api` nằm trong base URL.

OTE mô phỏng các lệnh gọi một tích hợp cần, trạng thái giả lập và không tính tiền: `/details`,
`/balance`, `/category`, `/order`, `/domain/order`, `/certificate/*`, bật/tắt và tạm ngưng VM dưới
`/service/{id}/vms/...`. Lệnh gọi khác có thể trả `501 ote_not_simulated`. Nên thử đặt hàng ở OTE trước,
ví dụ `hitechcloud --env ote api GET /category`.

## Xác thực

| Cách | Lệnh | Phù hợp |
|---|---|---|
| Token cá nhân (`hbuat_...`) | `hitechcloud login` | dùng hằng ngày, script, CI |
| Token qua biến môi trường | `export HITECHCLOUD_TOKEN=hbuat_...` | CI, container (không ghi gì xuống đĩa) |
| Email + mật khẩu (+ 2FA) | `hitechcloud login --password` | khi chưa có token |
| Đăng nhập thiết bị bằng HiTechCloud ID | `hitechcloud login --device` | sắp có |

1. Token tạo ở **my.hitechcloud.vn -> API & MCP**, có phạm vi quyền và thời hạn.
2. `login` đọc token từ `--token`, từ stdin khi stdin không phải terminal
   (`echo "$TOKEN" | hitechcloud login`), hoặc hỏi ẩn; sau đó kiểm tra bằng `GET /details` rồi
   mới lưu.
3. `login --password` lấy email từ `--username` hoặc `HITECHCLOUD_USERNAME`, mật khẩu từ
   `HITECHCLOUD_PASSWORD` hoặc hỏi ẩn. Nếu máy chủ yêu cầu mã xác thực hai lớp, CLI sẽ hỏi mã
   (hoặc truyền `--otp`). Access token tự làm mới bằng refresh token đã lưu.
4. Thông tin đăng nhập lưu ở `~/.config/hitechcloud/config.json` (`%APPDATA%\hitechcloud` trên
   Windows; đổi bằng `HITECHCLOUD_CONFIG_DIR`) với quyền `0600`.
5. Nhiều tài khoản: `--profile TÊN` (hoặc `HITECHCLOUD_PROFILE`), xem bằng
   `hitechcloud profiles list`, đổi mặc định bằng `hitechcloud profiles use TÊN`.
6. `logout` xoá thông tin đã lưu. Token cá nhân vẫn còn hiệu lực tới khi bạn thu hồi trên
   my.hitechcloud.vn.

## Các lệnh

| Lệnh | Mô tả |
|---|---|
| `login`, `logout`, `whoami` | đăng nhập, đăng xuất, xem tên / email / mã khách |
| `profiles list`, `profiles use <tên>` | quản lý hồ sơ |
| `services list`, `services get <id>` | dịch vụ (`--status`, `--page`, `--per-page`) |
| `domains list`, `domains get <id\|tên>` | tên miền |
| `domains check <tên>` | kiểm tra tên miền còn trống |
| `domains ns get <id\|tên>` | nameserver |
| `domains ns set <id\|tên> <ns1> <ns2> [ns3] [ns4] --yes` | đổi nameserver |
| `dns zones` | các zone của dịch vụ DNS |
| `dns records list <service-id> <zone-id>` | bản ghi của zone |
| `dns records add <service-id> <zone-id> --name --type --content [--ttl] [--priority] --yes` | thêm bản ghi |
| `dns records delete <service-id> <zone-id> <record-id> --yes` | xoá bản ghi |
| `invoices list`, `invoices get <id>` | hoá đơn (`--status`) |
| `tickets list`, `tickets get <số>` | phiếu hỗ trợ |
| `tickets departments` | phòng ban dùng cho `tickets create` |
| `tickets create --department <id> --subject <tiêu đề> --message <nội dung\|->` | mở phiếu |
| `tickets reply <số> --message <nội dung\|->` | trả lời phiếu |
| `balance` | số dư và tín dụng |
| `api <METHOD> <path> [--data JSON\|@tệp\|-] [--query k=v]` | gọi thô User API |
| `mcp config <client>`, `mcp install <client>` | kết nối trợ lý AI (xem dưới) |
| `ai models`, `ai chat` | Mô hình HiTechCloud AI Hub (AI Gateway) |
| `completion bash\|zsh\|fish\|powershell` | script tự hoàn thành lệnh |
| `version` | thông tin phiên bản |

Lệnh làm thay đổi tài khoản (`domains ns set`, `dns records add|delete`) hỏi xác nhận khi chạy
trong terminal và bắt buộc `--yes` khi chạy trong script.

### Cờ chung

| Cờ | Mô tả |
|---|---|
| `-o, --output table\|json\|yaml` | định dạng đầu ra (JSON/YAML chứa nguyên phản hồi API) |
| `-q, --quiet` | danh sách chỉ in mã, không in thông báo |
| `-p, --profile TÊN` | hồ sơ sử dụng |
| `--env TÊN`, `--api-url URL` | môi trường API hoặc địa chỉ gốc cụ thể |
| `--token TOKEN` | token cho một lệnh (nên dùng `HITECHCLOUD_TOKEN`) |
| `--debug` | in yêu cầu HTTP ra stderr; token, mật khẩu, refresh token luôn bị che |
| `--timeout 60s` | thời gian chờ mỗi yêu cầu |

Yêu cầu GET nhận `429 Too Many Requests` hoặc `503 Service Unavailable` được thử lại tối đa ba
lần theo `Retry-After` (nếu không có thì backoff mũ kèm jitter). Thao tác ghi không bao giờ tự
thử lại.

### Mã thoát

| Mã | Ý nghĩa |
|---|---|
| 0 | thành công |
| 1 | lỗi (lỗi API, huỷ xác nhận, ...) |
| 2 | sai cú pháp, hoặc lệnh ghi thiếu `--yes` khi không có terminal |
| 3 | chưa đăng nhập, token sai/hết hạn (401) hoặc không đủ quyền (403) |
| 4 | không tìm thấy (404) |
| 5 | bị giới hạn tốc độ hoặc dịch vụ tạm ngưng (429/503) sau khi đã thử lại |
| 6 | lỗi mạng: không kết nối được máy chủ |

### Biến môi trường

| Biến | Công dụng |
|---|---|
| `HITECHCLOUD_API_URL` | địa chỉ gốc User API |
| `HITECHCLOUD_ENV` | `production`, `ote` hoặc `legacy` |
| `HITECHCLOUD_TOKEN` | bearer token (token cá nhân hoặc JWT) |
| `HITECHCLOUD_REFRESH_TOKEN` | refresh token dùng kèm JWT trong `HITECHCLOUD_TOKEN` |
| `HITECHCLOUD_USERNAME`, `HITECHCLOUD_PASSWORD` | thông tin cho `login --password` |
| `HITECHCLOUD_PROFILE` | tên hồ sơ |
| `HITECHCLOUD_CONFIG_DIR` | thư mục cấu hình |
| `HITECHCLOUD_AI_KEY`, `HITECHCLOUD_AI_URL`, `HITECHCLOUD_AI_MODEL` | khoá, địa chỉ và mô hình mặc định của AI Hub |

## Kết nối trợ lý AI (MCP)

[MCP cho khách hàng của HiTechCloud](https://developers.hitechcloud.vn/mcp-khach-hang)
(`https://mcp.hitechcloud.vn/mcp`) cho phép trợ lý AI làm việc trên tài khoản của bạn trong phạm
vi quyền bạn cấp. Mặc định trợ lý đăng nhập bằng HiTechCloud ID (OAuth); với `--token-env TÊN`,
trợ lý gửi token cá nhân lưu trong biến môi trường đó.

```bash
hitechcloud mcp config claude-code
# claude mcp add --transport http hitechcloud https://mcp.hitechcloud.vn/mcp

hitechcloud mcp config cursor --token-env HITECHCLOUD_TOKEN
hitechcloud mcp install vscode        # hỏi trước, sao lưu tệp cũ
```

| Client | `mcp config` in ra | `mcp install` ghi vào |
|---|---|---|
| `claude-code` | lệnh `claude mcp add ...` | `~/.claude.json` |
| `claude-desktop` | các bước Connectors (hoặc mục `mcp-remote` khi có `--token-env`) | `claude_desktop_config.json` (chỉ khi có `--token-env`) |
| `cursor` | đoạn `mcp.json` | `~/.cursor/mcp.json` |
| `vscode` | đoạn `mcp.json` | `mcp.json` của hồ sơ người dùng |
| `windsurf` | đoạn `mcp_config.json` | `~/.codeium/windsurf/mcp_config.json` |
| `codex` | mục `config.toml` | `~/.codex/config.toml` (hoặc `$CODEX_HOME`) |
| `chatgpt` | các bước Connectors | cấu hình trên giao diện ChatGPT |
| `gemini` | đoạn `settings.json`, rồi `/mcp auth` | `~/.gemini/settings.json` |
| `antigravity` | đoạn `mcp_config.json` | `~/.gemini/config/mcp_config.json` (token ghi trong tệp, 0600) |
| `copilot-cli` | lệnh `copilot mcp add ...` | `~/.copilot/mcp-config.json` (hoặc `$COPILOT_HOME`; token ghi trong tệp, 0600) |
| `devin` | đoạn cho Devin Desktop (trước là Windsurf) / Devin CLI | `~/.config/devin/mcp_config.json` (Windows `%APPDATA%\devin`) |
| `cline` | đoạn `cline_mcp_settings.json` | `~/.cline/data/settings/cline_mcp_settings.json` (token ghi trong tệp, 0600) |
| `roo` | đoạn `mcp.json` của Roo Code (cần `--token-env`) | `globalStorage/rooveterinaryinc.roo-cline/settings/mcp_settings.json` của VS Code |
| `continue` | khối YAML Continue (cần `--token-env`) | `~/.continue/mcpServers/hitechcloud.yaml` (token đặt trong `~/.continue/.env`) |
| `zed` | đoạn `context_servers` (chỉ OAuth) | `~/.config/zed/settings.json` (Windows `%APPDATA%\Zed`) |
| `kiro` | đoạn `mcp.json` có `oauthScopes` chỉ đọc | `~/.kiro/settings/mcp.json` |
| `amazon-q` | đoạn `mcp.json` của Amazon Q Developer IDE | `~/.aws/amazonq/mcp.json` (token ghi trong tệp, 0600) |
| `visual-studio` | đoạn `.mcp.json` cho Visual Studio 2022 17.14+ / 2026 | `%USERPROFILE%\.mcp.json` (token ghi trong tệp, không commit) |
| `junie` | đoạn `mcp.json` cho JetBrains Junie / AI Assistant | `~/.junie/mcp/mcp.json` (token ghi trong tệp, 0600) |

`mcp install` giữ nguyên cấu hình sẵn có, sao lưu tệp cũ (kèm thời điểm) ngay cạnh tệp, và từ
chối tệp có chú thích (JSONC). Dùng `--file` để ghi vào tệp khác (ví dụ `.vscode/mcp.json` của
workspace). Thao tác tốn tiền hoặc phá huỷ luôn yêu cầu trợ lý hỏi bạn trước. Xem
<https://developers.hitechcloud.vn/ket-noi-mcp>.

## HiTechCloud AI Hub

`hitechcloud ai` gọi API mô hình kiểu OpenAI của
[HiTechCloud AI Hub](https://developers.hitechcloud.vn/ai-hub)
(`https://ai-hub.hitechcloud.vn/gateway/v1`). Tạo khoá `sk-...` ở AI Hub → AI Gateway → Khoá API.

```bash
export HITECHCLOUD_AI_KEY=...          # tạo khoá ở https://ai-hub.hitechcloud.vn
hitechcloud ai models
hitechcloud ai chat --model <model-id> "Giải thích DNSSEC trong một đoạn"
```

## Tự hoàn thành lệnh

```bash
hitechcloud completion bash > /etc/bash_completion.d/hitechcloud
hitechcloud completion zsh > "${fpath[1]}/_hitechcloud"
hitechcloud completion fish > ~/.config/fish/completions/hitechcloud.fish
hitechcloud completion powershell | Out-String | Invoke-Expression
```

## Phát triển

[![CI](https://github.com/hitechcloudvn/hitechcloud-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/hitechcloudvn/hitechcloud-cli/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/hitechcloudvn/hitechcloud-cli)](https://github.com/hitechcloudvn/hitechcloud-cli/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

```bash
go test ./...
go vet ./...
golangci-lint run
go build -o hitechcloud ./cmd/hitechcloud
```

Bản phát hành do GitHub Actions dựng khi đẩy tag `v*`.

## Dự án liên quan

| Dự án | Mô tả |
|---|---|
| [hitechcloud-sdk](https://github.com/hitechcloudvn/hitechcloud-sdk) | SDK User API đa ngôn ngữ ([tài liệu](https://developers.hitechcloud.vn/sdk)) |
| [hitechcloud-skills](https://github.com/hitechcloudvn/hitechcloud-skills) | Agent Skills và plugin Claude Code ([tài liệu](https://developers.hitechcloud.vn/claude-plugin)) |
| [hitechcloud-vscode](https://github.com/hitechcloudvn/hitechcloud-vscode) | Tiện ích VS Code ([tài liệu](https://developers.hitechcloud.vn/vscode)) |
| [terraform-provider-hitechcloud](https://github.com/hitechcloudvn/terraform-provider-hitechcloud) | Provider Terraform / OpenTofu `hitechcloudvn/hitechcloud` v1.3.1, bản phát hành có ký GPG |
| [HiTechCloud Panel](https://panel.hitechcloud.vn) | Bảng điều khiển hosting cho máy chủ Linux của bạn. Lệnh trên máy chủ là `hitechcloudcli` (ví dụ `hitechcloudcli license <key>`), khác với CLI này. Bản build có ký: [hitechcloud-panel-releases](https://github.com/hitechcloudvn/hitechcloud-panel-releases) |

Tài liệu: [CLI](https://developers.hitechcloud.vn/cli) ·
[User API](https://developers.hitechcloud.vn/user-api) ·
[Kết nối MCP](https://developers.hitechcloud.vn/ket-noi-mcp) ·
[MCP khách hàng](https://developers.hitechcloud.vn/mcp-khach-hang) ·
Trạng thái dịch vụ: <https://hitechcloud.vn/trang-thai-dich-vu/>

## Hỗ trợ

Mở phiếu hỗ trợ trên [my.hitechcloud.vn](https://my.hitechcloud.vn) hoặc báo lỗi CLI ở
[GitHub issues](https://github.com/hitechcloudvn/hitechcloud-cli/issues). Đừng dán token hay mật
khẩu vào issue; đầu ra `--debug` đã tự che chúng.

## Giấy phép

[MIT](LICENSE)

## Tài liệu dự án

[Giấy phép](LICENSE) · [Chính sách bảo mật](SECURITY.md) · [Đóng góp](CONTRIBUTING.md) · [Quy tắc ứng xử](CODE_OF_CONDUCT.md) · [Hỗ trợ](SUPPORT.md) · [Nhật ký thay đổi](CHANGELOG.md)
