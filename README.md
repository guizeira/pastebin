<div align="center">

# GFONSECA Pastebin

**Links that disappear on time.**

Share logs, code or a password with a link that is deleted after 1, 7 or 15 days, or as soon as someone reads it.

[**Open paste.gfonseca.site**](https://paste.gfonseca.site)

[![CI](https://github.com/guizeira/pastebin/actions/workflows/ci.yml/badge.svg)](https://github.com/guizeira/pastebin/actions/workflows/ci.yml)
[![Security](https://github.com/guizeira/pastebin/actions/workflows/security.yml/badge.svg)](https://github.com/guizeira/pastebin/actions/workflows/security.yml)

<img src="docs/home.png" alt="Home page with the editor, format and expiration options" width="900">

</div>

## Features

- **Expiring links:** 1, 7 or 15 days, or **burn after reading**.
- **Safe link previews:** WhatsApp, Slack and Teams previews do not burn a link. In the browser, a person has to confirm.
- **Works from the terminal:** create and read pastes with `curl`. ANSI colors are kept.
- **14 formats**, detected automatically in the browser: Bash, Diff, Dockerfile, Go, HTML/XML, INI, JavaScript, JSON, Nginx, PHP, Python, SQL, YAML and plain text.
- **Viewer:** line numbers, links to lines (`#L10-L20`), wrap, download and "edit a copy".
- **Your links:** a list kept only in your browser, to copy links, delete them early and see whether a burn paste was read.
- **Light and dark themes**, in English and Portuguese.
- **No sign-up, no database:** a single Go binary that stores pastes as files.

<div align="center">
<img src="docs/viewer.png" alt="Viewer showing highlighted lines in a YAML paste" width="900">
</div>

## Use it from the terminal

```bash
# Create (expires in 7 days)
cat error.log | curl --data-binary @- 'https://paste.gfonseca.site/paste'

# Choose the format and expiration
cat query.sql | curl --data-binary @- 'https://paste.gfonseca.site/paste?lang=sql&expire=1d'

# Burn after reading
cat secret.txt | curl --data-binary @- 'https://paste.gfonseca.site/paste?expire=burn'

# Read
curl https://paste.gfonseca.site/<id>
```

The response body is just the link, ready to use in scripts.

### Options

| Parameter | Values | Default |
|:--|:--|:--|
| `expire` | `1d`, `7d`, `15d`, `burn` | `7d` |
| `lang` | `text`, `bash`, `diff`, `docker`, `go`, `html`, `ini`, `javascript`, `json`, `nginx`, `php`, `python`, `sql`, `yaml` | `bash` |

An invalid `expire` returns `400`, so a typo never creates a link that lasts longer than intended. An unknown `lang` falls back to `bash`.

### Delete early

Creating a paste returns two extra headers: `X-Paste-Expires` and `X-Paste-Delete-Token`. Add `-i` to the `curl` command to see them, then:

```bash
curl -X DELETE -H 'X-Paste-Delete-Token: <token>' https://paste.gfonseca.site/<id>
```

## Routes

| Method | Route | Description |
|:--|:--|:--|
| `GET` | `/` | Home page and editor |
| `POST` | `/paste` | Create a paste (up to 10 MB) |
| `GET` | `/{id}` | View a paste. `curl` and `wget` get plain text |
| `GET` | `/{id}/raw` | Plain text |
| `POST` | `/{id}` | Reveal and destroy a burn paste |
| `DELETE` | `/{id}` | Delete early, with the token |
| `GET` | `/healthz` | Health check |

## How burn after reading works

- **In the browser**, the link opens a confirmation page. The content is only sent, and destroyed, after "Reveal and destroy".
- **With `curl` or `wget`**, a `GET` returns the content and destroys it right away.
- If several people open it at the same moment, only one gets the content.
- If nobody opens it, it is deleted after 15 days.

## Privacy

- Anyone with the link can read the paste. IDs are random and pages ask search engines not to index them.
- Content is stored as **plain text** on the server until it is deleted. For very sensitive data, encrypt it before pasting.
- Pages load no third-party scripts or fonts, and a Content Security Policy enforces it.

## Run it yourself

With Go 1.23 or newer:

```bash
git clone https://github.com/guizeira/pastebin.git
cd pastebin
DATA_DIR=/tmp/pastes go run .
```

With Docker:

```bash
docker build -t pastebin .
docker run -d --name pastebin -p 8080:8080 -v pastebin-data:/app/data pastebin
```

Then open <http://localhost:8080>.

| Variable | Default | Description |
|:--|:--|:--|
| `BASE_URL` | taken from the request | Public address used in links. Set it in production |
| `DATA_DIR` | `./data` | Where pastes are stored |
| `LISTEN_ADDR` | `:8080` | Address the server listens on |
| `RATE_LIMIT_PER_MINUTE` | `10` | Pastes each IP address can create per minute. `0` disables it |
| `MAX_STORAGE_MB` | `2048` | Disk space for all pastes together. `0` disables it |
| `ACCESS_LOG` | empty | File path for the access log. Empty disables it |

Over the rate limit, creating a paste returns `429` with `Retry-After`. When storage is full it returns `507`, and existing pastes are kept.

`ACCESS_LOG` appends one `logfmt` line per request, with the client IP, user-agent, action (`home`, `create`, `view`, `head`, `burn`, `delete`), status and duration. Paste IDs, links and tokens are not written. Static assets and health checks are left out. Rotate the file with `logrotate` or your init system, the same as any other log.

The client address is read from `X-Forwarded-For` only when the request comes from a private network or Cloudflare. If you use another CDN, add its ranges to `trustedProxies` in `limits.go`.

## Development

```bash
go vet ./... && go test -race ./...
```

The frontend is plain HTML, CSS and JavaScript, with no build step. See [AGENTS.md](AGENTS.md) for the code layout and the rules to follow when changing it.

## Roadmap

- [ ] End-to-end encryption

## License

[MIT](LICENSE). You can use, change and sell it, as long as you keep the copyright notice.

Bundled third-party work keeps its own license, in [licenses/](licenses): [Prism](https://prismjs.com) (MIT), [JetBrains Mono](https://github.com/JetBrains/JetBrainsMono) and [Plus Jakarta Sans](https://github.com/tokotype/PlusJakartaSans) (SIL Open Font License 1.1).

---

Made by [Guilherme Fonseca](https://github.com/guizeira).
