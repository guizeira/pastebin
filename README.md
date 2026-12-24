<div align="center">

# ✨ GFONSECA Pastebin

**Share code, logs, JSON & scripts in seconds — from the browser or straight from your terminal.**

[![Live Demo](https://img.shields.io/badge/demo-paste.gfonseca.site-8b5cf6?style=for-the-badge&logo=googlechrome&logoColor=white)](https://paste.gfonseca.site)
[![Go](https://img.shields.io/badge/Go-1.23+-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![Docker](https://img.shields.io/badge/Docker-ready-2496ED?style=for-the-badge&logo=docker&logoColor=white)](data_go/Dockerfile)
[![License](https://img.shields.io/badge/license-TBD-f472b6?style=for-the-badge)](#license)

<br>

<img src="docs/screenshot.png" alt="GFONSECA Pastebin — paste viewer with line numbers, highlighted lines and syntax colors" width="900">

<br>

[🚀 Live Demo](https://paste.gfonseca.site) · [⚡ Quick Start](#-quick-start) · [🖥️ CLI Usage](#-cli--api) · [🐳 Docker](#-docker)

</div>

---

## 💡 Why GFONSECA Pastebin?

A **fast, beautiful, zero-friction** pastebin built for developers who live in the terminal and appreciate a polished UI.

| | |
|:---:|:---|
| ⚡ | **Instant links** — paste, submit, share |
| 🔒 | **Secure by design** — random IDs, plain HTTP API |
| 🌍 | **EN / PT** — auto-detects browser language + manual toggle |
| 🖥️ | **CLI-first** — pipe output directly with `curl` or `wget` |
| 🎨 | **Syntax highlight** — Prism.js powered viewer |
| ⏳ | **Expiring links** — 1, 7 or 15 days, or **burn after reading** |
| 📦 | **10 MB** per paste · **Docker-ready** · **no external DB** |

---

## ✨ Features

<table>
<tr>
<td width="50%">

### 🌐 Web Experience
- Full-height editor with **line numbers**, drag and drop and file open
- **Automatic format detection** (14 formats)
- **Light and dark** themes, EN / PT
- **Your links** list, kept only in the browser: copy, delete early, see if a burn paste was read
- Viewer with line links (`#L10-L20`), wrap, download and "edit a copy"

</td>
<td width="50%">

### 🛠️ Developer Experience
- **POST** pastes from the terminal
- **RAW** endpoint (`/{id}/raw`)
- Auto raw mode for **cURL / Wget**
- Syntax highlighting on view page
- Static Go binary — deploy anywhere

</td>
</tr>
</table>

---

## ⚡ Quick Start

### 1️⃣ Run locally

```bash
cd data_go
go mod init pastebin   # first time only
go run .
```

Open **[http://localhost:8080](http://localhost:8080)** 🎉

### 2️⃣ Create a paste from the terminal

```bash
echo "Hello, world!" | curl --data-binary @- http://localhost:8080/paste
```

```text
https://paste.gfonseca.site/abc123def4567890
```

### 3️⃣ Fetch it back

```bash
curl -L https://paste.gfonseca.site/abc123def4567890
```

---

## 🖥️ CLI & API

### Create (POST)

```bash
cat error.log | curl --data-binary @- https://paste.gfonseca.site/paste
```

### Expiration

Add `expire` to the URL. Without it, pastes last **7 days**.

| Value | Behavior |
|:------|:---------|
| `1d`, `7d`, `15d` | Deleted after 1, 7 or 15 days |
| `burn` | Deleted the first time it is read, or after 15 days if nobody reads it |

```bash
cat secret.txt | curl --data-binary @- 'https://paste.gfonseca.site/paste?expire=burn'
```

- To delete a paste early, send `DELETE /{id}` with the `X-Paste-Delete-Token` header returned when it was created.
- The expiration date is returned in the `X-Paste-Expires` header. Any other `expire` value returns `400`.
- In the browser, burn pastes ask for confirmation first, so link previews (WhatsApp, Slack, Teams…) do not destroy them. A `curl` or `wget` download destroys them right away.
- Pastes created before this feature existed do not expire.

### View

| Action | Command |
|--------|---------|
| 🌐 Browser (HTML) | `https://paste.gfonseca.site/{id}` |
| 📄 Plain text (RAW) | `https://paste.gfonseca.site/{id}/raw` |
| 📡 cURL | `curl -L https://paste.gfonseca.site/{id}` |
| 📡 Wget | `wget -qO- https://paste.gfonseca.site/{id}` |

> 💡 Requests from **cURL** or **Wget** automatically receive raw content — no flags needed.

### Routes

| Method | Route | Description |
|:------:|:------|:------------|
| `GET` | `/` | Create interface |
| `POST` | `/paste` | Create a new paste |
| `GET` | `/{id}` | View paste (HTML) |
| `POST` | `/{id}` | Reveal and destroy a burn paste |
| `DELETE` | `/{id}` | Delete early, with the `X-Paste-Delete-Token` header |
| `GET` | `/{id}/raw` | Plain text content |
| `GET` | `/static/*` | Static assets |

---

## 🐳 Docker

```bash
cd data_go
docker build -t gfonseca-pastebin .
docker run -d \
  --name pastebin \
  -p 8080:8080 \
  -v pastebin-data:/app/data \
  gfonseca-pastebin
```

The app listens on port **8080**.

---

## 🧱 Stack

| Layer | Technology |
|:-----:|:-----------|
| ⚙️ Backend | Go 1.23 · `net/http` |
| 🎨 Frontend | HTML · CSS · JavaScript |
| 🌈 Highlighting | Prism.js |
| 🌍 i18n | EN / PT · browser detection |
| 🚢 Deploy | Docker multi-stage · Alpine |

---

## 📁 Project Structure

```
data_go/
├── main.go              # HTTP server & handlers
├── expire.go            # Expiration, burn after reading, cleanup
├── Dockerfile           # Containerized build
├── templates/
│   ├── partials.html    # Shared head, top bar and scripts
│   ├── index.html       # Create page
│   ├── view.html        # View page
│   └── notice.html      # Burn confirmation / not found
├── static/
│   ├── style.css        # UI styles
│   ├── fonts/           # Self-hosted fonts
│   ├── og.png           # Link preview image
│   ├── index.js         # Create page
│   ├── reveal.js        # Home page scroll animations
│   ├── view.js          # View page
│   ├── common.js        # Shared helpers
│   ├── theme.js         # Light / dark
│   ├── i18n.js          # EN / PT translations
│   └── prism*.js/css    # Syntax highlighting
└── data/                # Stored pastes (runtime)
```

---

## ⚙️ Configuration

| Setting | Default | Description |
|:--------|:-------:|:------------|
| Port | `:8080` | HTTP server port |
| Data dir | `./data` | Paste storage |
| Max size | **10 MB** | POST body limit |

---

## 🗺️ Roadmap

- [x] Automatic paste expiration (1, 7 or 15 days) and burn after reading
- [x] Light / dark theme toggle
- [x] Auto language detection for syntax highlight
- [ ] Optional auth for private pastes
- [x] EN / PT UI with browser language detection

---

## 👤 Author

**Guilherme Fonseca**

[![Website](https://img.shields.io/badge/🌐-paste.gfonseca.site-6366f1?style=flat-square)](https://paste.gfonseca.site)

---

## 📄 License

TBD.

---

<div align="center">

⭐ Star this repo if you find it useful!

</div>
