# Admin guide

For the people who run KilnLab for the studio. No coding needed, except the few spots that mention the server's `.env` file
(ask whoever hosts the app). Admins can do everything a kiln master can, plus everything on this page.

All the settings are on **`/admin/settings`** (Home → Admin → Studio settings & kilns). Press **Save settings** at the bottom
of the form; kilns, profiles and blackouts save on their own buttons.

Contents: [Settings](#settings) · [Timing cascades](#how-the-timings-add-up) · [Firing profiles](#firing-profiles) ·
[Blackout dates](#blackout-dates) · [Kilns](#kilns) · [QR codes](#printing-qr-codes) · [Notification outbox](#reading-the-notification-outbox) ·
[Activity log](#activity-log) · [People and sign-out](#people-admins-and-signing-people-out) · [Role sync](#how-roles-sync) · [Go-live checklist](#go-live-checklist)

---

## Settings

The page has four groups. "Default" is what a fresh database starts with.

### Scheduling

| Setting | What it does | Default |
|---|---|---|
| **Minimum notice (hours)** | How far ahead a **member** must propose. Kiln masters and admins can skip it | 48 |
| **Requests close (hours before start)** | Requests for space close this long before the start of the firing's day (midnight, studio time). 12 means **noon the day before**. Applies only to firings proposed or rescheduled **after** you change it | 12 |
| **Timezone** | Every date and time in the app and in messages uses this zone (a name like `America/Denver`) | `America/Denver` |
| **Public page shows the next (days)** | How far ahead `/upcoming` and `/calendar.ics` look. It also limits how far ahead the propose form lists booked days (the server still refuses clashes at any distance) | 30 |

### Kiln master alerts

| Setting | What it does | Default |
|---|---|---|
| **Under-filled below (%)** | When requests close and the firing is under this fullness, its owner gets a DM | 50 |
| **Missed start after (min)** | If a scheduled firing isn't started this long **after its day ends**, the owner is DMed | 120 |
| **Missed unload after (min)** | If a firing isn't unloaded this long **after its ready-to-unload time**, the owner is DMed | 180 |
| **Escalate again after (min)** | If the owner still hasn't acted this long after that first reminder, **every kiln master and admin** is DMed | 120 |
| **Day-of reminder (hour)** | The hour (0–23, studio time) the owner is DMed "it's today" | 8 |
| **Auto-complete after (hours)** | How long after the escalation is **due** a never-unloaded firing is marked complete, silently (see below). 1–720 | 24 |

### Firing options

| Setting | What it does | Default |
|---|---|---|
| **Firing types** | The types people choose from. Comma-separated | `bisque, glaze, other` |
| **Cones** | The cones people choose from. Comma-separated, shown in this order | `022, 018, 010, 06, 04, 5, 6, 10` |

Types and cones feed the profile forms and the "matching proposal" rule (same kiln, same type, same cone), so spell them the
same way everywhere.

### Notifications

| Setting | What it does | Default |
|---|---|---|
| **Discord channel ID** | Where main firing cards are posted. Blank falls back to `DISCORD_CHANNEL_ID` in the server config | blank |
| **Slack channel ID** | Same, for Slack (`SLACK_CHANNEL_ID`) | blank |

A changed channel only applies to firings that haven't been announced yet. Cards already posted stay where they are. The box
above the fields says whether each bot is connected, or whether **dry run** is on (messages are logged, not sent).

---

## How the timings add up

Three things are **estimates from the firing's profile**: the firing time and the cooldown, which are counted from when a
kiln master taps START. Everything else counts from a clock:

```
START (started_at)
  + firing time (from the profile)         = kiln off. Status moves to "cooling", silently
  + cooldown (from the profile)            = ready to unload ("unloadable"). Thread reply + DM: "🧊 Cooled"
  + Missed unload after (default 180 min)  = first reminder to the owner
  + Escalate again after (default 120 min) = reminder to every KM and admin
  + Auto-complete after (default 24 h)     = marked complete silently ("assumed unloaded")
```

**Auto-complete** = ready time + missed-unload grace + escalation grace + `auto_complete_hours`. With the defaults that's
3 h + 2 h + 24 h = **29 hours after the firing is ready to unload**. Nobody is DMed when it happens, because people have
almost certainly collected their work. The time counts from when the escalation is *due*, not from when it was sent, so
firings with no owner (which never escalate) still close themselves.

**Starting.** A scheduled firing's "day" ends at midnight (studio time). Not started by then:

```
End of the firing's day
  + Missed start after (default 120 min)   = missed-start DM to the owner
  + Escalate again after (default 120 min) = DM to every KM and admin
```

**Requests.** `Requests close` counts back from the start of the day: with 12 hours, requests close at noon the day before.
When they close, the owner is DMed only if the firing is under the **under-filled** threshold. If nobody owns the firing, every KM is told it needs
one.

**Proposals.** A proposal nobody accepts or declines is auto-declined at the end of its day, and the proposer is told. Every KM also
gets the "needs a kiln master" DM when requests close.

Two details worth knowing:

- Escalation only applies to firings **with an owner**. For an unowned firing the first reminder already goes to every KM.
- Corrections move everything. Fixing a start time later re-arms the cooled notice and both reminders for the new ready time.

The jobs that do all this run **every 5 minutes**, so automatic steps can be up to 5 minutes late.

---

## Firing profiles

A profile is a preset for one kiln: a **name** (it becomes the firing's name, like "Cone 06 Bisque — fast"), a **type**, a **cone**, a
**firing time** (start to kiln off, hours) and a **cooldown** (kiln off to unloadable, hours). The two times drive the automatic
cooling and the cooled notice.

- **Add a profile**: Studio settings → Firing profiles → **+ Add a profile**. Pick the kiln first.
- **Edit** by tapping a profile. **Deactivate** hides it from proposers without deleting anything. Untick **Active** and save to
  do the same.
- Kiln masters can save a one-off "Other" firing as a new preset. Only admins can edit or deactivate profiles.

**Why editing a profile doesn't change existing firings.** Each firing **copies** the profile's name, type, cone and times when
it's created. Changing a profile affects only firings proposed afterwards. This keeps the history honest, and it keeps announced
firings from changing under people. To change an existing firing, the owner (or an admin) uses **Change profile** on the firing
page before START. That re-checks every live request's warnings. It doesn't auto-decline anyone. After START the profile is
frozen; kiln masters fix the recorded times instead.

Tips: times are estimates; set the cooldown to when a typical load is genuinely safe to unload, because that is when people
are told to go.

---

## Blackout dates

Days a kiln can't take **new** firings (element replacement, maintenance, a holiday).

- **Add**: Studio settings → Blackout dates → pick the kiln (shown if you have more than one), **First day**, **Last day**
  (inclusive, same day for a single day), an optional reason → **+ Add blackout**. **Remove** deletes it.
- They apply to **everyone, kiln masters included**. There's no override.
- They stop new proposals, reschedules and joins onto those days. **They never cancel or move existing firings.** Cancel or reschedule
  those yourself, which sends the people involved a DM.
- Blackouts show hatched on the `/upcoming` calendar, and the propose form warns about them.
- Separately, every firing books **its day and the next day** on the kiln (for cooling and unloading), so live firings on one kiln
  are at least two days apart. That's automatic. There's nothing to configure.

---

## Kilns

Studio settings → Kilns. Each kiln has a name and, optionally, interior width/depth/height, shelf count and "1 shelf ≈ %".
The size and shelves show on the propose and request forms to help people estimate their share. Tap a kiln to edit; **+ Add a
kiln** adds one.

**Deactivating a kiln.** Untick **Active** and save. An inactive kiln can't get new firings, and it drops out of the propose
form and the QR page. Firings it already has carry on. At least **one kiln must stay active**. With two or more active kilns, the
kiln name appears throughout the app and each kiln gets its own QR code.

---

## Printing QR codes

**`/admin/qr`** (Home → Admin → Printable QR codes) shows two kinds of code, ready to print:

- **Upcoming firings** → `/upcoming`. Stick it by the wheels. Anyone can scan it, signed in or not.
- **Kiln check-in** → `/kiln` (or `/kiln?k=<id>` when there are several active kilns, one code per kiln). Stick it on the kiln.

Before you print:

1. The codes encode the server's public address (`APP_BASE_URL`). If you see the yellow warning that the address is
   `localhost`, **stop**: phones can't reach it. Fix `APP_BASE_URL` in the server config, restart, and reload the page.
2. Scan each code with a phone once, **before** printing a hundred copies.
3. Tap **Print** (the browser's print dialog; the buttons don't print).

---

## Reading the notification outbox

Every message the app sends (channel cards, thread replies, DMs) is queued first. A failed send never undoes the change that caused
it, so a member sees "Approved" even if the DM didn't land. The outbox is where you find out why.

Open **`/admin`**; the Notifications list is at the bottom (newest first). **Refresh** reloads it, and **All / Failed /
Pending / Sent** filters it. Above the list it says which Discord and Slack channels new firing cards go to. Each row shows:

| Part | Meaning |
|---|---|
| Tag **pending / sent / failed** | Waiting or retrying · delivered · gave up |
| **Direct message / Channel card / Card + thread reply**, platform | What kind of message, on Discord or Slack |
| **To / Current card** | DMs: the person's name. Pending reposts: the channel configured for the new card. Other cards: the channel ID (and Discord thread ID) where the firing's card is now; this can change after a repost |
| **About** | The firing, linked |
| **Result** | What actually happened, e.g. "Posted a new card in channel …", "Updated the card …, then replied in its thread", "Sent as a direct message to Discord user …", "Not posted: proposals are private until a kiln master accepts them", or "Will try again in 2 minutes". Rows sent before this was recorded have none |
| Text | The DM or thread reply, in full |
| Red line `N attempts: …` | The last error and how many tries so far |

**Resending.** Every sent or failed row has buttons to queue a copy (it shows up as "resend of #N"):

- **Send again** (DMs): the same message to the same person.
- **Update card again** / **Resend card + reply** (cards): refreshes the firing's card even if nothing changed, and posts the thread reply again if there was one.
- **Post as new card** (cards): use this when the card went to the wrong channel, was deleted, or never showed up. It posts a fresh card in the channel set now, and future updates go there. The old message isn't deleted.

Proposals are private until a kiln master accepts them, so resending one never posts a card. A firing that was full when accepted is posted like any other (marked "Full: not taking requests").

Failed sends are retried with growing waits (30 seconds, a minute, two, … up to an hour), 8 attempts in all, then marked **failed**.

Common causes:

| Error | Likely cause |
|---|---|
| `Discord bot not set up` / "Discord off" | No bot token in the server config |
| DMs fail for one person | They have DMs from server members turned off (Discord), or never signed in on that platform |
| Channel posts fail | The bot isn't in the channel or lacks permissions. Re-invite it, or check the channel ID |
| Rate limited | Temporary. It retries by itself |
| "Dry run: messages are logged, not sent" | `NOTIFICATIONS_DRY_RUN=true`. Turn it off for go-live |

Notification failures are invisible to members, so look here if someone says "I never got a DM".

---

## Activity log

**`/admin/activity`** (Home → Admin → Activity log) lists everything that changed, newest first, and who did it:

- **Firings**: every change to a firing and its requests (proposed, taken, started, unloaded, requests approved, …), linked to
  the firing. This is the same history as on each firing's page, for all firings at once.
- **Sign-ins**: who signed in (and whether it was their first time), who signed out, and refused sign-ins (someone not in the
  Discord server or Slack workspace, or a Slack guest). Sign-in rows show the IP address they came from.
- **Admin**: admin access given or removed, people signed out by an admin, studio settings, kilns, firing profiles and blackout
  dates. Edits list exactly which fields changed, from what to what.
- **Automatic**: what the app did on its own: closing requests, reminders and escalations, auto-cooling and auto-complete,
  expired proposals, and the hourly role re-check (someone gained or lost the Kiln Master role, or was signed out for leaving).

Tap a name to see only what that person did; **Show everyone** clears it. **Load older** pages back. Saving a form without
changing anything isn't recorded. Messages sent are in the notification outbox (above), not here.

---

## People, admins and signing people out

**`/admin/users`** (People) lists everyone who has signed in, with their community, last seen date and a **Kiln master** tag if they
have the role. You can search by name.

- **Admin** toggle: makes someone an admin or removes it. You can't turn off your own admin switch.
- **Sign out**: ends that person's sessions on every device. Use it for a lost phone or a shared computer. It doesn't block them: they can
  sign in again. To lock someone out, remove them from the Discord server or Slack workspace. They're signed out
  automatically within about an hour (see below).

There's no way to make someone a kiln master in the app. See the next section.

---

## How roles sync

| Role | Where it comes from | How it changes |
|---|---|---|
| **Member** | Being in the ArtLab Discord server or the BMS Slack workspace (guests excluded unless `SLACK_ALLOW_GUESTS=true`) | Checked at every sign-in |
| **Kiln master** | The **Kiln Master** role in the ArtLab Discord server (`DISCORD_KILN_MASTER_ROLE_ID`). Slack users can't be kiln masters | Set at every sign-in, then **re-checked every hour** |
| **Admin** | Set by the app | See below |

**Kiln master.** Give or take away the role in Discord. The app picks up the change at the person's next sign-in, or within an hour for
people already signed in. Someone who loses the role is no longer a kiln master. Firings they owned become **unclaimed**, so
alerts go to every KM until someone takes them.

**Leavers.** When someone leaves the server or workspace, the hourly check signs them out everywhere. If Discord or Slack can't be reached at
that moment, nothing changes until the next hour. The check needs the bot tokens, so in a setup without them the hourly check
doesn't run.

**Admins.** Admin is granted in two ways:
1. **Bootstrap:** list provider IDs in `ADMIN_USER_IDS` in the server config, comma-separated: `discord:123456789012345678,slack:U0ABC`.
   Those people become admins when they next sign in. This **never takes admin away**.
2. **In the app:** an existing admin uses the **Admin** toggle on `/admin/users`.

To remove a bootstrap admin, remove them from `ADMIN_USER_IDS` **and** switch off their toggle. Otherwise they come back at their next
sign-in. Admins can do everything a kiln master can, but being an admin doesn't make someone a kiln master for DMs. Give your admins the Discord role too if they should be pinged as KMs.

Sessions last 7 days.

---

## Go-live checklist

Work top to bottom. Keep this list on screen, tick as you go.

**Server config (the hosting person)**
- [ ] `APP_BASE_URL` is the real `https://` address (no trailing slash).
- [ ] `DEV_LOGIN=false` (the server refuses to start with it on and an https address).
- [ ] `NOTIFICATIONS_DRY_RUN=false`.
- [ ] Discord: client ID/secret, `DISCORD_BOT_TOKEN`, `ARTLAB_GUILD_ID`, `DISCORD_KILN_MASTER_ROLE_ID` set, and the bot is in the server.
- [ ] Slack: client ID/secret, `SLACK_BOT_TOKEN`, `SLACK_TEAM_ID` set, and the bot is invited to the channel.
- [ ] `ADMIN_USER_IDS` lists you. You can sign in and see **Admin** on the home page.
- [ ] A backup of the database exists, and you've seen it restore (see OPERATIONS.md when it lands).

**Studio settings** (`/admin/settings`)
- [ ] Timezone is right.
- [ ] Minimum notice, request cutoff, and the alert times match how the studio really works.
- [ ] Firing types and cones match what people call them.
- [ ] Discord and Slack **channel IDs** are set. The Notifications box shows both bots as connected.
- [ ] Every real kiln is added with its size and shelves. Test or demo kilns are deactivated.
- [ ] Each kiln has profiles with realistic firing and cooldown times.
- [ ] Known closures are entered as blackout dates.

**People**
- [ ] The kiln masters hold the **Kiln Master** role in Discord, and each has signed in once. They show the tag on `/admin/users`.
- [ ] At least two admins.

**Codes and messages**
- [ ] `/admin/qr` shows no localhost warning. Scanned both codes on a phone, signed in and signed out.
- [ ] The wheel and kiln QR codes are printed and posted.
- [ ] One test firing runs end to end (propose, accept, request, approve, START, unload), then is cancelled. Every DM arrived, and
      the Notifications list shows **sent** for each.
- [ ] A phone not in the studio can open `/upcoming`.

**Launch**
- [ ] Kiln masters have done the walkthrough ([KM_WALKTHROUGH.md](rollout/KM_WALKTHROUGH.md)) and have the
      [cheat sheet](rollout/KM_CHEAT_SHEET.md).
- [ ] Announce in Discord and Slack, with the `/upcoming` link.
- [ ] Check `/admin` Notifications daily for the first week.
