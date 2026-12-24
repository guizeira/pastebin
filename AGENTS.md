# AGENTS.md

Guide for coding agents and contributors. For what the product does and how to use it, see [README.md](README.md).

## Commands

```bash
DATA_DIR=/tmp/pastes go run .         # http://localhost:8080
go vet ./... && go test -race ./...   # required before every commit
docker build -t pastebin .            # also runs the tests
```

Run from the repository root: templates and static files are read from disk. Restart after editing a template; files in `static/` are read on each request.

Pastes must never be committed. The default `DATA_DIR`, `./data`, is ignored by git; prefer a folder outside the repository.

## Layout

| Path | Role |
|:--|:--|
| `main.go` | Server, routes, handlers, security headers |
| `expire.go` | Expiration, metadata, burn, delete token, cleanup |
| `limits.go` | Client address, rate limit, storage limit |
| `lang.go` | Supported formats and aliases |
| `ansi.go` | Terminal colors to safe HTML |
| `config.go` | Environment variables, `assetVersion`, public URL |
| `templates/partials.html` | Shared head, brand, language and theme controls, scripts |
| `templates/index.html`, `view.html`, `notice.html` | Home; viewer; burn confirmation and "not found" |
| `static/common.js` | Toast, copy, stats, dropdown |
| `static/index.js`, `view.js` | Logic of each page |
| `static/reveal.js`, `theme.js`, `i18n.js` | Scroll animations; theme; EN and PT texts |

Go standard library only, no frontend framework or build step. Keep it that way unless asked otherwise.

The project is MIT licensed. When bundling third-party code or fonts, add their license text to `licenses/` and mention it in the README.

## Storage

Each paste is up to three files in `DATA_DIR`: `<id>.txt` (content), `<id>.lang` and `<id>.meta` (JSON with expiration, burn flag and delete token hash). A paste without `.meta` is from before expiration existed and never expires.

## Rules that must not break

1. **Order of writes and deletes.** Write `.meta` before the content appears, and delete the content before `.meta`. Otherwise a paste could be readable without its limits.
2. **Unreadable metadata is an error**, never "no limits".
3. **Burning is atomic.** The file is claimed with a rename, so only one reader gets it.
4. **A browser or bot `GET` never burns.** Only `POST /{id}` or a `GET` from `curl`/`wget` does. `HEAD` never burns: the "Your links" list relies on it.
5. **Paste pages send `no-store, no-transform`.** `no-transform` stops Cloudflare from rewriting e-mail addresses inside pastes.
6. **No inline scripts and no third-party resources.** The Content Security Policy blocks them.
7. **Never log paste content, links or tokens.** Only the hash of the delete token is stored.
8. **Always escape paste content.** `template.HTML` is only for the output of `ansiToHTML`.
9. **Never trust `X-Forwarded-For` blindly.** Use `clientIP`, which only believes known proxies.
10. **The `POST /paste` body is only the link.** Scripts depend on it; extra data goes in headers.

## Common changes

**Any change in `static/`:** bump `assetVersion` in `config.go`, or browsers and the CDN keep the old file.

**A text:** add the key to both `en` and `pt` in `static/i18n.js`, use it with `data-i18n` (or `t()` in JavaScript), and keep the English fallback in the template.

**A format:**
1. Add it to `langs` in `lang.go`.
2. Add `static/prism-<id>.min.js` from Prism 1.29.0. A test checks that it exists.
3. If it can be recognized reliably, add it to `detectSyntax` in `static/index.js`.
4. Update the list in the README.

**An expiration option:** change `parseExpire` in `expire.go`, the options in `templates/index.html`, the `expire.*` and `result.*` texts, the tests and the README.

**The home page look:** update `static/og.png` (1200×630, used in link previews) and `docs/home.png`.

## Interface

- Colors come from the variables at the top of `static/style.css`. Check both themes.
- Success is violet. Orange is only for burn warnings, never for a link that was just created.
- The site makes only true claims: no invented numbers, testimonials or security promises.
- Animations must respect `prefers-reduced-motion`, and content must stay visible without JavaScript.
- Use the in-page dropdown (`enhanceSelect`) instead of the native select popup.

## Before finishing

There are no browser tests in the repository. For interface changes, check by hand or with a script:

- create, read, delete early and burn (the second read must return 404)
- light and dark, EN and PT, 1280 px and 390 px wide, with no sideways scrolling
- no console errors

Commit messages are in Portuguese, in the present tense, and say what changed for the user. Do not put server addresses, paths or credentials in this repository: it is public.
