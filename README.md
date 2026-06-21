# 🌟 Gitmoji CLI

> Interactive TUI để viết commit message đẹp chuẩn **gitmoji + conventional commits** — ngay trong terminal!

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/license-MIT-green)

---

## ✨ Tính năng

- 🎨 **TUI tương tác** — điều hướng bằng bàn phím, tìm kiếm emoji realtime
- 📋 **60+ gitmoji** — đầy đủ từ [gitmoji.dev](https://gitmoji.dev), có badge type
- ✍️ **Conventional commits** — format: `<emoji> <type>(<scope>): <message>`
- 👁️ **Live preview** — xem trước commit string ngay khi nhập
- 🚀 **Tự commit** — hoặc dùng `--dry-run` để chỉ xem lệnh

---

## 🚀 Cài đặt

```bash
# Build từ source
git clone <repo>
cd gitmoji-cli
go build -o gitmoji .

# (Tuỳ chọn) Cài vào PATH
sudo mv gitmoji /usr/local/bin/
```

---

## 📖 Sử dụng

```bash
# Chạy interactive TUI (sẽ tự commit sau khi confirm)
gitmoji

# Dry-run: chỉ hiển thị lệnh, không commit
gitmoji --dry-run

# Xem help
gitmoji --help
```

---

## 🎮 Phím tắt

### Màn hình chọn Emoji
| Phím | Hành động |
|------|-----------|
| `↑` / `↓` hoặc `k` / `j` | Di chuyển |
| Gõ bình thường | Tìm kiếm emoji |
| `Enter` | Chọn emoji |
| `q` / `Ctrl+C` | Thoát |

### Màn hình nhập Message
| Phím | Hành động |
|------|-----------|
| `Tab` | Field tiếp theo |
| `Shift+Tab` | Field trước |
| `Enter` | Confirm |
| `Esc` | Quay lại |

### Màn hình Preview
| Phím | Hành động |
|------|-----------|
| `Enter` / `y` | Commit (hoặc print nếu --dry-run) |
| `b` | Quay lại chỉnh sửa |
| `q` | Thoát |

---

## 📐 Commit Format

```
✨ feat(auth): Add JWT refresh token support
🐛 fix: Correct null pointer in user handler
📝 docs(api): Update endpoint documentation
♻️ refactor(db): Extract query builder to separate module
```

---

## 🛠️ Tech Stack

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — TUI framework
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) — Terminal styling
- [Bubbles](https://github.com/charmbracelet/bubbles) — UI components
- [Cobra](https://github.com/spf13/cobra) — CLI framework
