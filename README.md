# KilnLab

Firing coordinator for a shared studio kiln used by two communities: ArtLab (Discord) and BMS (Slack).
Members propose firings from per-kiln presets and request space in them. A kiln master takes
responsibility for each firing, decides requests, starts the kiln, and anyone can unload it — mostly
from a phone after scanning a QR code on the studio wall. Cooling and the ready-to-unload phase are
driven automatically by the profile's rough firing and cooldown times.
Product spec: [KILN_APP_SPEC.md](KILN_APP_SPEC.md).

## Stack

The structure follows BookLab, with current dependency versions.

- **Backend:** Go 1.27 (`cmd/server`, `cmd/seed`, plus `internal/{api,auth,config,db,firing,ical,jobs,notify,policy,webembed}`), chi router
- **Database:** PostgreSQL 18 via pgx. A single clean baseline migration is embedded and run on startup (golang-migrate). Queries are generated with **sqlc** from `internal/db/queries/*.sql`. The app is still pre-production, so schema changes replace the baseline and databases are reset; there is no migration path for old data yet.
- **Frontend:** React 19 + TypeScript 7 SPA (Vite 8, Tailwind 4, react-router 8), embedded into the Go binary
- **Auth:** Discord OAuth2 (ArtLab guild membership + Kiln Master role) and Sign in with Slack (OIDC, BMS workspace check), using `golang.org/x/oauth2`. Sessions are stored in the DB behind a cookie, with double-submit CSRF. With the bot tokens set, membership and the Kiln Master role are re-checked every hour, and people who have left are signed out.
- **Deploy:** one Docker image plus Postgres (`docker-compose.prod.yml`) behind a TLS reverse proxy

### Deviations from the spec's default stack (§3)

| Spec default | KilnLab | Why |
|---|---|---|
| Next.js server rendering | Go API + embedded React SPA | Matches BookLab, the owner's existing app |
| Auth.js | `x/oauth2` + hand-rolled membership checks (§5) | Go stack |
| `/api/cron/tick` hit by external cron | In-process ticker goroutine (M4) | Single binary, no external cron to configure. Jobs stay idempotent through the `*_sent_at` columns. |

## Local development

```bash
make install-tools   # asdf: Go, Node, pnpm from .tool-versions
make setup           # creates .env (DEV_LOGIN=true) and installs web deps
make dev             # Postgres on :5433, API on :8080, Vite on :5173
```

Run `make seed` once for sample users, per-kiln firing profiles, and firings in various states. If the
schema has changed, run `make db-reset` first — it drops the dev Postgres volume and recreates it. With
`NOTIFICATIONS_DRY_RUN=true` (the default in `.env.example`), Discord and Slack messages are written to
the server log instead of being sent; admins can also see them on `/admin`. With `DEV_LOGIN=true`, sign
in as one of the seeded users (Kim the kiln master, Sam, Alice, Bob on BMS, Carol) by typing their name.
The login page shows a form for signing in as any fake user and role, with no Discord or Slack app
needed. To test real OAuth through Vite, set `APP_BASE_URL=http://localhost:5173` so the callbacks come
back via the Vite proxy.

```bash
make test        # Go unit + Postgres integration tests (uses kilnlab_test DB)
make lint        # go vet, gofmt, tsc
make sqlc        # regenerate internal/db after editing migrations or queries
make build       # SPA + ./kilnlab binary
```

Dev Postgres listens on host port **5433**, so it can run alongside BookLab's on 5432.

### Scheduled jobs, public pages, settings

- The server runs the §10 jobs itself every 5 minutes (and once at startup): auto-cooling at the profile's firing end, requests closing at the cutoff, under-filled / needs-a-kiln-master DMs, day-of reminders, and missed-start / missed-unload reminders with escalation to all KMs + admins after a second grace period. Nothing external (cron) is needed.
- `/upcoming` (the wheel QR) and `/calendar.ics` are public.
- Admins edit studio settings, kilns, and per-kiln firing profiles on `/admin/settings`, and print the wheel and kiln QR codes from `/admin/qr`. Set `APP_BASE_URL` to the real address first, since the codes encode it.

### Guides for the studio

- [docs/ADMIN_GUIDE.md](docs/ADMIN_GUIDE.md): every admin setting, the timing cascades, profiles, blackouts, QR codes, the outbox, roles, and the go-live checklist.
- [docs/rollout/KM_CHEAT_SHEET.md](docs/rollout/KM_CHEAT_SHEET.md): a one-page printable guide for kiln masters.
- [docs/rollout/KM_WALKTHROUGH.md](docs/rollout/KM_WALKTHROUGH.md): a 20-minute live session agenda on seed data, with a feedback checklist. Index: [docs/rollout/](docs/rollout/README.md).

## Setting up Discord and Slack

**Discord (ArtLab)**: https://discord.com/developers/applications
1. Create an application. Under **OAuth2**, add the redirect `https://<APP_BASE_URL>/api/auth/discord/callback`.
2. Copy the Client ID and Secret into `DISCORD_CLIENT_ID` and `DISCORD_CLIENT_SECRET`.
3. Enable Developer Mode in Discord, then right-click to copy IDs: the server → `ARTLAB_GUILD_ID`, the Kiln Master role → `DISCORD_KILN_MASTER_ROLE_ID`.
4. Notifications: under **Bot**, copy the token into `DISCORD_BOT_TOKEN`. Invite the bot (OAuth2 → URL Generator, scope `bot`) with **Send Messages, Embed Links, Create Public Threads, Send Messages in Threads, Read Message History**. Put the channel ID in `DISCORD_CHANNEL_ID`. Members only get DMs if they allow DMs from server members.

**Slack (BMS)**: https://api.slack.com/apps
1. Create an app in the BMS workspace. Under **OAuth & Permissions**, add the redirect `https://<APP_BASE_URL>/api/auth/slack/callback`.
2. User token scopes: `openid profile email`. Bot token scopes: `users:read` (guest check at login), `chat:write` and `im:write` (notifications). Invite the bot to the notifications channel (`/invite @YourApp`) and put the channel ID in `SLACK_CHANNEL_ID`.
3. Install the app to the workspace. Set `SLACK_CLIENT_ID`, `SLACK_CLIENT_SECRET`, `SLACK_BOT_TOKEN`, and `SLACK_TEAM_ID` (the `T…` ID).

**Admins**: set `ADMIN_USER_IDS` to your provider ID, e.g. `discord:123456789012345678`. You can also find it by signing in once and running `SELECT provider, provider_user_id FROM accounts;`.

## Production

```bash
cp .env.example .env    # fill in real values; set DEV_LOGIN=false, APP_BASE_URL=https://…
docker compose -f docker-compose.prod.yml up -d --build
```

The app binds to `127.0.0.1:8080`. Put Caddy or nginx in front for TLS. The server refuses to start if `DEV_LOGIN` is on while `APP_BASE_URL` is https.

## Mobile sign-in notes

On phones, OAuth can bounce through the Discord or Slack app and return in a different browser.
OAuth state is therefore stored server-side, and the sign-in completes in whichever browser receives the callback.
A browser-binding cookie is checked when present, which blocks state reuse inside one browser.
The trade-off is a weaker defence against login CSRF; that's acceptable for this app.
