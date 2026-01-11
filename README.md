# 📝 Xnote

**Xnote** is a fast, minimal, and elegant **terminal-based note-taking application** built with **Go** and **Bubble Tea**.
It allows you to create, edit, and manage Markdown notes entirely from your terminal with a clean, distraction-free UI.

---

## ✨ Features

* 🖊️ **Create & edit notes** directly in the terminal
* 📂 **List and open existing notes**
* 💾 **Manual save support (`Ctrl + S`)**
* 🎨 **Beautiful TUI** powered by Bubble Tea & Lip Gloss
* 📦 **Local-first storage** (no cloud, no tracking)
* ⚡ **Fast & lightweight**
* 🖥️ **Cross-platform** (Linux, macOS, Windows)

---

## 📸 Preview

```
╔══════════════════════════════════════╗
║               Xnote                  ║
║         Smart terminal notes         ║
╚══════════════════════════════════════╝

Press Ctrl+n to create or Ctrl+l to open notes

Ctrl+n New • Ctrl+l List • Ctrl+s Save • Esc Back • Ctrl+q Quit
```

---

## 🧠 How It Works

* Notes are stored locally in:

  ```bash
  ~/.xnote/
  ```
* Each note is saved as a **Markdown (`.md`) file**
* No database, no configuration, no login required

---

## ⌨️ Keyboard Shortcuts

| Shortcut   | Action                    |
| ---------- | ------------------------- |
| `Ctrl + n` | Create a new note         |
| `Ctrl + l` | List existing notes       |
| `Enter`    | Open selected note        |
| `Ctrl + s` | Save current note         |
| `Esc`      | Go back to welcome screen |
| `Ctrl + q` | Quit Xnote                |

---

## 🛠️ Installation

### Prerequisites

* **Go 1.21+** installed
  👉 [https://go.dev/dl](https://go.dev/dl)

### Clone & Run

```bash
git clone https://github.com/sidhyaasu/xnote-go-cli.git
cd xnote-go-cli
go run main.go
or make run
```

### Build Binary

```bash
go build -o xnote
./xnote
```

---

## 📁 Project Structure

```
xnote/
├── main.go        # Application entry point
├── README.md      # Documentation
├── .gitignore     # Ignored files
```

---

## 🧪 Tech Stack

* **Language:** Go
* **TUI Framework:** Bubble Tea
* **UI Styling:** Lip Gloss
* **Components:** Bubbles (list, textarea, input)

---

## 🔒 Data & Privacy

* All notes are stored **locally**
* No analytics, no telemetry
* Nothing leaves your machine

---

## 🚀 Future Improvements

Planned enhancements:

* Autosave
* Vim keybindings
* Markdown preview
* Search notes
* File delete / rename
* Theme switching (dark / light)
* AI-powered summaries

---

## 🤝 Contributing

Contributions are welcome!

1. Fork the repository
2. Create a feature branch
3. Commit your changes
4. Open a Pull Request

---

## 📜 License

MIT License
Feel free to use, modify, and distribute.

---

## 👤 Author

**Asutosh Sidhya**
Software Development Engineer
Building clean developer tools 🚀
