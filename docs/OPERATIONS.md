# KilnLab operations

How to deploy, upgrade, back up and configure the running app. For local development see the [README](../README.md).

## Deploy and upgrade

Production is one Docker image plus Postgres, run with `docker-compose.prod.yml`, behind a TLS reverse proxy (Caddy or nginx)
that forwards to `127.0.0.1:8080`.

First deploy:

```bash
cp .env.example .env    # fill in real values; DEV_LOGIN=false, NOTIFICATIONS_DRY_RUN=false, APP_BASE_URL=https://...
docker compose -f docker-compose.prod.yml up -d --build --pull always
```

Upgrade:

```bash
git pull
# 1. Back up first if the release adds a migration (see "Backup and restore").
docker compose -f docker-compose.prod.yml up -d --build --pull always
docker compose -f docker-compose.prod.yml logs -f app   # watch for "db migrate" errors
```

`--pull always` refreshes the `postgres:18-alpine` base image and the build's base images. The app runs pending migrations on
startup; if a migration fails the app exits and keeps restarting, so check the logs after every upgrade. Rolling back code
after a migration has run needs a restore from backup (migrations are forward-only; see below).

## Environment reference

Loaded by `internal/config`; examples in `.env.example`.

| Variable | Default | Meaning |
|---|---|---|
| `DATABASE_URL` | required | Postgres URL. The prod compose file sets it for you. |
| `POSTGRES_PASSWORD` | required in prod | Password for the bundled Postgres. |
| `POSTGRES_DATA_PATH` | `./data/postgres` | Host directory for the Postgres data (prod compose). |
| `PORT` | `8080` | HTTP port inside the container. |
| `APP_PUBLISH_PORT` | `8080` | Host port bound on 127.0.0.1 (prod compose). |
| `APP_BASE_URL` | `http://localhost:8080` | Public URL, no trailing slash. Builds OAuth redirect URIs and the QR codes. https turns on secure cookies. |
| `CORS_ALLOWED_ORIGINS` | empty | Extra allowed origins (only needed for local Vite). |
| `TRUSTED_PROXIES` | loopback + private ranges | Proxies whose `X-Forwarded-For` is trusted (rate limiting). |
| `DISCORD_CLIENT_ID`, `DISCORD_CLIENT_SECRET` | empty | Discord OAuth login. |
| `DISCORD_BOT_TOKEN` | empty | Discord notifications and the hourly role re-check. |
| `ARTLAB_GUILD_ID` | empty | ArtLab server ID. Required when Discord login is on. |
| `DISCORD_KILN_MASTER_ROLE_ID` | empty | Role that makes someone a kiln master. Required when Discord login is on. |
| `DISCORD_CHANNEL_ID` | empty | Fallback notifications channel (admins can also set it in settings). |
| `SLACK_CLIENT_ID`, `SLACK_CLIENT_SECRET` | empty | Sign in with Slack. |
| `SLACK_BOT_TOKEN` | empty | Slack notifications, guest check at login, hourly re-check. |
| `SLACK_TEAM_ID` | empty | BMS workspace ID (`T...`). Required when Slack login is on. |
| `SLACK_CHANNEL_ID` | empty | Fallback notifications channel. |
| `SLACK_ALLOW_GUESTS` | `false` | Guests are rejected at login when a Slack bot token is set, unless this is true. |
| `ADMIN_USER_IDS` | empty | Comma-separated `provider:id` values (e.g. `discord:123,slack:U0ABC`) made admin at login. |
| `DEV_LOGIN` | `false` | See "DEV_LOGIN and NOTIFICATIONS_DRY_RUN". |
| `NOTIFICATIONS_DRY_RUN` | `false` | See below. |

The server refuses to start if no login method is configured, if Discord or Slack login is on without its guild/team ID (and
the Discord role ID), or if `DEV_LOGIN` is on while `APP_BASE_URL` is https.

## Discord and Slack setup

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

## Backup and restore

All state is in Postgres. Back up the database; the app container holds nothing.

Nightly dump (cron on the host, keep 14 days, copy off the machine):

```cron
15 3 * * * cd /srv/kilnlab && docker compose -f docker-compose.prod.yml exec -T db pg_dump -U kilnlab -Fc kilnlab > /srv/backups/kilnlab-$(date +\%F).dump && find /srv/backups -name 'kilnlab-*.dump' -mtime +14 -delete
```

Take a manual dump right before any upgrade that adds a migration, using the same `pg_dump` command.

Restore drill (do this once before go-live, then now and then, on a scratch database, never on the live one first):

```bash
docker compose -f docker-compose.prod.yml exec -T db psql -U kilnlab -d postgres -c 'CREATE DATABASE restore_test OWNER kilnlab'
docker compose -f docker-compose.prod.yml exec -T db pg_restore -U kilnlab -d restore_test --no-owner < /srv/backups/kilnlab-YYYY-MM-DD.dump
docker compose -f docker-compose.prod.yml exec -T db psql -U kilnlab -d restore_test -c 'SELECT count(*) FROM users; SELECT count(*) FROM firings; SELECT max(version) FROM schema_migrations;'
docker compose -f docker-compose.prod.yml exec -T db psql -U kilnlab -d postgres -c 'DROP DATABASE restore_test'
```

The counts should look right and `schema_migrations` should show the version you expect. To recover for real: stop the app
(`docker compose -f docker-compose.prod.yml stop app`), drop and recreate the `kilnlab` database, `pg_restore` the dump into
it, then start the app again. Anything after the dump (new firings, requests) is lost.

## Migration policy

- `001_initial` is frozen. It has run on the deployed database; never edit it, or any migration that has been applied anywhere.
- A schema change is a new pair `internal/db/migrations/00N_name.up.sql` and `.down.sql` (next number), then `make sqlc`.
- Migrations run automatically on app start (golang-migrate, embedded in the binary). They are forward-only in production:
  the `.down.sql` files exist for dev and tests. Back out a bad release by restoring the pre-upgrade dump.
- Write changes so the previous release still works against the new schema where you can (add columns/tables, don't rename or drop
  in the same release).
- `make db-reset` wipes the local dev database. It is dev-only.
- Every migration needs an integration test that takes a database at the previous version, with data in it, up to the new
  version and checks the data survived. `internal/db/migrate_test.go` has the helpers (`migrateSchema`, `migrateTo`): each test
  walks the migrations in its own schema, so the shared test tables aren't touched.

## Hourly role re-check

Every hour the server asks Discord and Slack about every account that has a live session or the kiln master flag (needs
`DISCORD_BOT_TOKEN` / `SLACK_BOT_TOKEN`). People who left the server or workspace are signed out; a changed Kiln Master role is
applied; if someone is no longer a kiln master, their active firings become unclaimed. If a provider can't answer (outage,
missing permission), nothing changes for that account until the next check. So role changes in Discord take up to an hour to
show in KilnLab; an admin can also sign someone out at once from `/admin`.

## DEV_LOGIN and NOTIFICATIONS_DRY_RUN in production

- `DEV_LOGIN=true` adds `/api/auth/dev`, which signs in as anyone with any role, including admin. The server refuses to start
  with it on when `APP_BASE_URL` is https, and the compose file forces it to `false`. Never enable it on a real deployment.
- `NOTIFICATIONS_DRY_RUN=true` writes Discord/Slack messages to the server log instead of sending them (still visible in the
  `/admin` outbox). It is not blocked in production, so a leftover `true` means nobody gets DMs and nothing looks broken.
  Keep it `false` (or unset) in production `.env`.
