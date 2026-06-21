# 📝 note_cli

A terminal-based note-taking application built with Go and [Bubble Tea](https://github.com/charmbracelet/bubbletea).

## ✨ Features

- 📄 Create, view, edit, and delete notes
- 💾 Persistent storage with SQLite
- ⌨️ Keyboard-driven navigation
- 🎨 Clean TUI interface

## ⚙️ Install

```bash
go build -o note_cli ./cmd
```

## 🚀 Usage

```bash
./note_cli
```

## 🎹 Keybindings

| Key | Action |
|-----|--------|
| `n` | 🆕 New note |
| `enter` | 📖 Select note |
| `j` / `k` | ⬇️ ⬆️ Navigate down / up |
| `q` | 🚪 Quit |
| `ctrl+s` | 💾 Save |
| `esc` | ⏪ Back / Discard |
| `delete` | 🗑️ Delete note |
| `tab` | 🔄 Toggle edit mode |
| `[` / `]` | ⏬ ⏫ Page down / up |

## 🛠️ Tech Stack

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) v2
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) v2
- [SQLite](https://modernc.org/sqlite)

## 📜 License

MIT
