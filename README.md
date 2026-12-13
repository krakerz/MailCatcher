<div align="center">

# mailcatcher

**Self-hosted Mailosaur-style email catcher for QA: catch-all inbox, web UI, reply and forward, test API.**

[![Latest Release](https://img.shields.io/github/v/release/krakerz/MailCatcher?style=for-the-badge&logo=github&label=Release&color=7EC8E3)](https://github.com/krakerz/MailCatcher/releases/latest)
[![Platform](https://img.shields.io/badge/Docker-Go%20%2B%20Cloudflare-3DDC84?style=for-the-badge&logo=docker&logoColor=white)](https://github.com/krakerz/MailCatcher/releases/latest)
[![License](https://img.shields.io/github/license/krakerz/MailCatcher?style=for-the-badge&color=5C7CFA)](LICENSE)

[Installation](#installation) • [Features](#features) • [Dependencies](#dependencies) • [Building](#building-from-source) • [Usage](#usage) • [FAQ](#faq)

</div>

## Description

mailcatcher receives every email sent to any address on your domain through Cloudflare Email Routing (catch-all) and an Email Worker, delivers it through a Cloudflare Tunnel to a Go app running in Docker (e.g. on a NAS). QA logs into a web UI to read, reply, compose and forward. Outbound mail goes through the Worker's `send_email` binding, only to Cloudflare-verified destination addresses (free tier).

> [!NOTE]
> Outbound mail (reply, compose, forward, and auto-forward rules) is restricted by Cloudflare's free tier to **verified destination addresses** only.

## Features

- Catch-all inbox for a whole domain
- Virtual inboxes by address list or address format (e.g. `jane.gmail`, `jane=gmail.com`); the real recipient is decoded and shown
- Web UI with login, light/dark theme and user management, including per-user inbox access
- Reply, compose and forward to verified addresses
- Destination-address list (Cloudflare API) in the UI; admins add and remove addresses, and sending is checked against verified ones first
- Auto-forward rules, applied by the Worker as mail arrives (also while the app is offline)
- Update notice: admins see a dismissible card in the sidebar when a newer release is published on GitHub (can be turned off)
- Test API with long-polling wait-for-message
- Nothing is lost while the app is offline: the Worker keeps mail in Workers KV and the app collects it when it is back
- Per-user read state: unread mail is highlighted and counted; select messages to mark them read or unread, or delete them
- Rich editor for reply and compose, with resizable inline images; Ctrl+Enter (Cmd+Enter on Mac) sends

## Dependencies

### Runtime

- **Docker** and **Docker Compose** (for the default containerized deployment with `cloudflare/cloudflared`; the Go binary itself is statically compiled with `CGO_ENABLED=0`, `modernc.org/sqlite`, and embedded `time/tzdata`, so it requires no external database or host C libraries)
- **Cloudflare account** with a domain on Cloudflare DNS, Email Routing, Workers + Workers KV, and a Cloudflare Tunnel

### Build

- **Go ≥ 1.27** (`go.mod` targets `1.27.4`; no CGO or system C libraries required)
- **Node.js 20+** and **npm** (to install `wrangler` and deploy the Cloudflare Worker in `worker/`)
- **Docker** (optional, to build the container image locally)

## Installation

Full walkthrough from zero (Cloudflare DNS, Email Routing, Worker, Tunnel, Docker): **[docs/SETUP.md](docs/SETUP.md)**.

Short version, once Cloudflare is set up:

1. Copy `.env.example` to `.env` and fill in the values.
2. Create the data folder as the user in `MC_UID`/`MC_GID`: `mkdir data`.
3. Run `docker compose pull && docker compose up -d` to use the prebuilt image (`ghcr.io/krakerz/mailcatcher`, amd64 and arm64), or add `--build` to `up` to make it from the checkout.

To update: `git pull && docker compose pull && docker compose up -d`. Pin a version with `MC_IMAGE=ghcr.io/krakerz/mailcatcher:<version>` in `.env`.

## Building from source

Prerequisites:

- Go ≥ 1.27
- Node.js 20+ and npm (for the Worker)
- Docker (optional, for building the container image)

From a clean clone, test and build the Go app:

```sh
go vet ./... && go test ./...
go build ./cmd/mailcatcher
```

Or build the container image locally:

```sh
docker build -t mailcatcher .
```

Deploy the Worker:

```sh
cd worker && npm install && cp wrangler.example.toml wrangler.toml   # fill in KV id + app hostname, see docs/SETUP.md
npx wrangler deploy
```

## Usage

Open `https://<app hostname>` and log in. The inbox updates live as mail arrives (**Refresh** also collects anything still waiting at Cloudflare); unread mail is bold and counted in the sidebar, per user; tick messages to mark them read or unread or delete them, and with nothing ticked the toolbar offers **Mark all read**; open a message to see its HTML (sandboxed, remote images blocked until you allow them), plain text, headers, links, verification codes and attachments.

**Sending** (free plan: only to [verified destination addresses](docs/SETUP.md#2-enable-email-routing)):

- **Reply** — from the catch-all address the mail was sent to (e.g. `jane.gmail@<domain>`) to the original sender (its `Reply-To` if set), threaded and optionally quoting the original.
- **Forward** — to a verified address with the original attached as `.eml`; replies go to the original sender, or back into mailcatcher if you choose.
- **Compose** — pick an inbox and the real address to send as (`jane@gmail.com`); it is sent from the matching catch-all address.
- Reply and compose have a basic rich editor (bold, italic, lists, quote, links, inline images — paste or pick them) and send HTML with a plain-text version; several attachments per mail, 18 MB in total. Click an inline image to resize it (Small / Medium / Large / Original) or drag its corner; large PNG, JPEG and WebP images are scaled down before sending.
- Ctrl+Enter (Cmd+Enter on Mac) sends the reply, compose or forward form.
- **Sent** is per inbox: each inbox has a Sent tab next to Received, listing the mail sent from it and who sent each one; a message shows the replies and forwards sent from it.
- **Destinations** lists the verified addresses; anyone can refresh the list from Cloudflare. Only admins add addresses (Cloudflare emails the owner a verification link) or remove them. A send to an unverified address is refused: an admin is offered a one-click verification request, other users are told to ask an admin. The To fields suggest verified addresses.

**Forward rules**: forward incoming mail automatically to verified addresses. A rule names an inbox (or any inbox) and a **real recipient** such as `any@example.com` (`*` allowed before the `@`): it matches the catch-all address that recipient is encoded to in that inbox — for "any inbox", in every inbox with its own format. Overlapping rules forward once per destination; different destinations each get a copy. A catch-all pattern on your own domain (`team1.*@<domain>`) works too. The Worker applies them as mail arrives, even when the app is offline; replies from the destination go straight to the original sender. The page has a **Test an address** box that shows which rules an address hits and warns about malformed addresses or domains that are not yours; messages show where they were auto-forwarded. Users manage the rules of the inboxes they can open; rules for "any inbox" need unrestricted access.

**Users** (admins only): add users, reset passwords, disable accounts, change roles, and limit a user to some inboxes (none ticked = all). *Users* read, reply, compose and forward in the inboxes they can open; *admins* see everything and manage users, inboxes and rules.

The interface has a light and a dark theme (follows the system by default; switch at the bottom of the sidebar) and works on phones.

### Inboxes and address formats

Mail to any address on the catch-all domain lands in an inbox. Each inbox has an **address format** that maps the catch-all address back to the real address it stands for, so `jane.gmail@<domain>` is shown as `jane@gmail.com`:

| Format | `jane@gmail.com` becomes | Notes |
|---|---|---|
| `{local}.{name}` | `jane.gmail@<domain>` | Mailosaur style; needs an assumed TLD (`com`), so only `<name>.com` addresses fit. |
| `{local}={domain}` | `jane=gmail.com@<domain>` | Any domain. |
| `{local}+{domain}` | `jane+gmail.com@<domain>` | Any domain. |
| `{inbox}-{local}={domain}` | `team1-jane=gmail.com@<domain>` | The `{inbox}` marker (the inbox slug) lets several inboxes share one domain. |

Tokens: `{local}`, `{domain}`, `{name}` (domain without TLD), `{tld}`, `{inbox}`. Admins manage inboxes under **Inboxes**; the form shows a live preview and warns about ambiguous formats.

**One inbox per team or app:** give each inbox a slug and a format with the `{inbox}` marker, e.g. slug `team1` and `{inbox}-{domain}~{local}`: `jane@gmail.com` is sent to as `team1-gmail.com~jane@<domain>`, lands in that inbox and is shown as `jane@gmail.com`; replies from MailCatcher come from that address, so the sending app can decode it back the same way.

**Address lists** pin specific addresses to an inbox: one catch-all address per line, `*` as wildcard. For example Default (`{local}.{name}`), Inbox A with `jane.gmail@<domain>`, Inbox C with `support@<domain>`: mail to `john.gmail@…` lands in Default, `jane.gmail@…` in Inbox A (still shown as `jane@gmail.com`), `support@…` in Inbox C.

Routing order: inboxes with an address list (by priority, lowest first), then inboxes matched by domain and format (by priority), and the default inbox takes the rest. An inbox can also have its own domain (that domain needs its own Email Routing catch-all to the Worker). Changing formats affects new mail; **Re-apply routing** re-sorts stored mail.

### Test API

Full reference with examples: **[docs/API.md](docs/API.md)**.

Generate a key under **Inboxes → Generate**, then send it as a Bearer token. A key only sees its own inbox.

```sh
# Wait up to 30 s for a mail to jane@gmail.com (sent as jane.gmail@<domain>), return as soon as it arrives
curl -H "Authorization: Bearer $MC_API_KEY" \
  "https://<app hostname>/api/inboxes/1/messages?to=jane@gmail.com&wait=30s"
```

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/inboxes/{id}/messages` | List messages, newest first. Filters: `to` (catch-all or decoded real address), `from`, `subject` (substring, case-insensitive), `since` (RFC 3339 or unix time), `limit` (default 50, max 500), `direction` (`in` default, `out`, `all`). `wait=30s` blocks until something matches (max 90 s); on timeout returns an empty list. |
| `GET` | `/api/messages/{id}` | Full message: addresses, subject, `text`, `html`, `links`, `codes`, `attachments` (with download `url`). |
| `GET` | `/api/messages/{id}/raw` | Original source (`message/rfc822`). |
| `GET` | `/api/messages/{id}/attachments/{aid}` | Download one attachment. |
| `POST` | `/api/messages/{id}/reply` | Reply to the sender. Body `{"text": "...", "quote": true}`. Returns the sent message (`201`); `422` if the recipient is not a verified destination. |
| `POST` | `/api/messages/{id}/forward` | Forward to a verified address. Body `{"to": "...", "text": "note", "reply_to_mailcatcher": false}`. |
| `DELETE` | `/api/inboxes/{id}/messages` | Delete matching messages, received and sent unless `direction` is given (the whole inbox without filters). Returns `{"deleted": n}`. |

Tip: pass `since=<test start time>` so a test never picks up mail from an earlier run.

### Configuration

| Variable | Default | Description |
|---|---|---|
| `MC_DOMAIN` | — | Catch-all domain (required). |
| `MC_HMAC_SECRET` | — | Shared secret with the Worker, 32+ characters (required). |
| `MC_CF_API_TOKEN` | — | Cloudflare token (Email Routing Addresses: Edit) to manage destination addresses from the app. |
| `MC_CF_ACCOUNT_ID` | — | Cloudflare account ID for the above. |
| `MC_PUBLIC_URL` | — | The app's public URL (tunnel hostname, e.g. `https://inbox.example.com`). Pushed to the Worker as the delivery target, so changing the hostname needs no Worker redeploy within the same parent domain as `INGEST_URL`. |
| `MC_WORKER_URL` | — | Worker URL for sending; empty disables reply/compose/forward. |
| `MC_ADMIN_PASSWORD` | random | First admin's password, used on first start only. |
| `MC_RETENTION_DAYS` | `30` | Delete messages older than this many days (checked hourly); `0` keeps everything. |
| `MC_UPDATE_CHECK` | `true` | Once per interval the app asks GitHub for the latest published release (this sends the server's public IP to GitHub) and shows admins a card when a newer one exists; `false` = no requests at all. |
| `MC_UPDATE_CHECK_INTERVAL` | `24h` | How often to check: Go durations or whole days (`12h`, `7d`); at least `1h`. |
| `MC_TIMEZONE` | UTC | Time zone for times in the UI and on sent mail, as an IANA name (e.g. `Asia/Singapore`); shown at the bottom of the sidebar. |
| `MC_UID`, `MC_GID` | `1000` | Compose only: host user/group that owns `./data`. |
| `MC_DATA_DIR` | `/data` | Database, raw mail and attachments. |
| `MC_LISTEN` | `:8080` | Listen address. |
| `MC_COOKIE_SECURE` | `true` | Set `false` only for plain-http local testing. |

## FAQ

**Why only verified destination addresses?**

Cloudflare sends to verified destinations for free; arbitrary recipients need a paid plan.

---

### Notes

Built and maintained with the help of AI.
