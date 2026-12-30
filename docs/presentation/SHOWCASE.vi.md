<p align="center"><img src="images/banner-vi.png" alt="HiTechCloud CLI"></p>

# Showcase: HiTechCloud CLI

[English](SHOWCASE.md) · **Tiếng Việt** · [Về README](../../README.vi.md)

Quản lý dịch vụ, tên miền, DNS, hoá đơn và phiếu hỗ trợ từ terminal.

Tải về: [PowerPoint](hitechcloud-cli-vi.pptx) · [PDF](hitechcloud-cli-vi.pdf)

## Việc tài khoản có thể viết thành script

| Trước đây | Với dự án này |
| --- | --- |
| Bấm qua nhiều trang cho việc kiểm tra thường ngày | Một lệnh, kết quả dạng bảng, JSON hoặc YAML |
| Script không biết vì sao lệnh gọi lỗi | Mã thoát phân biệt lỗi đăng nhập, không tìm thấy, giới hạn, mạng |
| Script đổi nhầm DNS | Lệnh ghi tên miền và DNS cần --yes khi không có terminal |
| Mỗi ứng dụng AI có một dạng tệp MCP riêng | mcp config biết 19 ứng dụng |

## CLI làm được những gì

<img src="images/features-vi.png" alt="Lệnh tài khoản; Gọi API trực tiếp; Profile; Sandbox; Cấu hình MCP; AI Hub">

## Một lệnh được xử lý thế nào

<img src="images/flow-vi.png" alt="Đọc thiết lập → Xác nhận lệnh ghi → Gọi API → In và thoát">

## Trong repo có gì

| Thành phần | Nhiệm vụ |
| --- | --- |
| cmd/hitechcloud | Điểm vào của chương trình |
| internal/ | Client API, các lệnh, cấu hình và phần ghi MCP |
| Bản phát hành | Gói cho amd64 và arm64 kèm checksums.txt |
| Công thức Homebrew | Nằm ở hitechcloudvn/homebrew-tap |

## Ba bước tới danh sách đầu tiên

1. Cài bằng Homebrew, Go hoặc gói phát hành
2. Tạo token ở my.hitechcloud.vn, mục API & MCP
3. Chạy hitechcloud login, rồi hitechcloud services list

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

## Điều cần biết

- **Đăng nhập theo thiết bị chưa có.** login --device sẽ có sau; hiện dùng token hoặc email và mật khẩu
- **Chưa có Scoop.** Trên Windows, tải gói zip ở trang phát hành
- **Thông tin đăng nhập là tệp cục bộ.** config.json lưu với quyền 0600; dùng HITECHCLOUD_TOKEN để không ghi gì

## Xem trước bài giới thiệu

[<img src="images/deck-vi.png" alt="Xem trước bài giới thiệu">](hitechcloud-cli-vi.pdf)
