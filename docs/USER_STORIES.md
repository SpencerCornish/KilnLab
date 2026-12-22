# User stories: proposing, accepting and running a firing

These stories describe the **current build**, after the M5 workflow rework (D59–D73 in
[DECISIONS.md](DECISIONS.md)). The app is pre-production; the schema is a single clean
baseline and `make db-reset` is the supported way to rebuild a local database.

For diagrams of the same flows (page map, state machines, per-role journeys, the kiln QR,
notifications, jobs) and a list of friction points, see [WORKFLOWS.md](WORKFLOWS.md).

---

## The cast and the rules

| Person | Community | Role | Sign-in platform |
|---|---|---|---|
| Sam | ArtLab | Member | Discord |
| Carol | ArtLab | Member | Discord |
| Alice | BMS | Member | Slack |
| Bob | BMS | Member | Slack |
| Kim | ArtLab | Kiln master | Discord |
| Lee | ArtLab | Kiln master | Discord |

A **member** is anyone in the ArtLab Discord or the BMS Slack workspace. A **kiln master** has
the Kiln Master role in ArtLab. Admins can do everything a kiln master can.

### Firing profiles

Each kiln has a list of **firing profiles**:

- name (the firing's displayed name, e.g. "Cone 06 Bisque — fast")
- firing type and cone
- rough firing time (start → kiln off)
- rough cooldown time (kiln off → unloadable)

A proposer picks a preset for the selected kiln, or **Other** for a one-off custom firing.
The firing copies all the values, so later profile edits don't change it. KMs and admins
can save an "Other" firing as a new preset for that kiln.

### Kiln days

A firing books **its day and the next day** on its kiln, because it fires sometime that day
and needs the next day to cool and unload. Live firings on one kiln (proposed, scheduled,
on hold, firing or cooling) must be at least two days apart. This binds everyone, kiln
masters included, the same way blackout days do.

### Notifications

| Kind | What it is | Who sees it |
|---|---|---|
| **Main message** | One message per firing per platform (Discord + Slack), edited in place. Posted once a KM accepts the firing, including one that was full when accepted (shown as full, D87) | Everyone in the notification channel(s) |
| **Threaded reply** | A short reply under the main message (on Discord, the first reply creates the thread) | People following that thread |
| **DM** | A direct message from the bot | The named person, on the platform of their first account |

- The actor is never DMed about their own action.
- While a firing is a **proposal**, or after its owner has dropped it, routine kiln-master
  alerts go to **every KM**.
- Once a KM **owns** the firing, routine alerts go to **the owner only**. Other KMs can
  still act, but they aren't pinged.
- A missed start or unload first goes to the owner. After `escalation_grace_minutes` it goes
  to every KM and admin.
- Changes are committed first, and every send goes through `notification_outbox`. Failed
  sends are retried and never roll back the change.

### Defaults

| Setting | Default |
|---|---|
| Studio timezone | `America/Denver` |
| Minimum notice | 48 hours (members) |
| Requests close | 12 hours before the start of the scheduled day (noon the day before) |
| Under-filled alert threshold | 50% |
| Day-of reminder | 8:00am studio time |
| Missed-start grace | 120 minutes after the day ends |
| Missed-unload grace | 180 minutes after `unloadable_at` |
| Escalation grace | 120 minutes after the first missed reminder |
| Auto-complete after | 24 hours after the escalation is due |

Firings are booked for a **day**. "Thursday" means the kiln runs sometime on Thursday.

---

## Story 1 — Sam proposes a firing

> **As Sam**, I want to pick a firing preset for the kiln, add my own work, and have a kiln
> master pick it up.

> **As Kim**, I want to hear about every new proposal and decide whether we run it before
> anyone else is told.

### Flow

1. Sam opens **Propose a firing** and selects a kiln.
2. The **Firing profile** list shows that kiln's active presets, plus **Other**.
3. Picking a preset shows its type, cone, firing time and cooldown. Picking **Other** asks
   for those values; KMs and admins also see "Save this as a preset for this kiln".
4. Sam picks a day. The form shows the earliest allowed day, blackout days, and the days
   already booked on this kiln (each firing's day plus its cooling day), and it disables
   submit on a clash.
5. Sam describes their work, picks a share, and can add a clay body and notes.
6. The server checks the notice, blackouts, the kiln days, the share and the profile, then
   creates the firing as `proposed`.

### What happens

- **The proposal is private.** Only Sam and kiln masters can see it. It isn't on
  `/upcoming` or `/calendar.ics`, nothing is posted to the channels, and nobody can request
  space yet. Anyone else who opens its link gets "not found".
- **Every kiln master is DMed**: "🆕 Sam proposed Cone 6 Glaze (Thu Dec 17). Accept it to run
  it, or decline it with a reason."
- KMs see it under **"Waiting for a kiln master"** at the top of their home page.

### Variants

| Situation | Result |
|---|---|
| Less than 48h notice, from a member | Rejected: ask a kiln master |
| Less than 48h notice, from a KM or admin | Allowed |
| Kiln blacked out that day | Rejected for everyone |
| The day or the next day is booked on this kiln | Rejected for everyone; the message names the other firing's day and title, never its proposer |
| Unknown or inactive profile, or a profile for another kiln | Rejected |
| A matching firing is waiting for more work | Sam's proposal joins it (Story 4) |

---

## Story 2 — Kim accepts it, and Alice asks to join

> **As Kim**, I want accepting a proposal to make me responsible for it and announce it,
> or to turn it down with a reason.

> **As Alice**, I want to request space and get a DM when my request is approved or declined.

### Accepting or declining

1. Kim opens the firing and taps **Accept & take this firing**.
2. The server checks Kim is a KM, moves `proposed → scheduled`, and makes Kim the owner.
3. The firing is **announced**: the main message is posted, and it appears on `/upcoming` and
   in the calendar. If it's already 100% full, it's booked publicly as "Full" (the card says
   "Full: not taking requests") and takes no requests, even if its fullness is lowered later (D87).
4. Sam gets a DM: "✅ Kim accepted your proposal … and will run it." If Kim accepts their own
   proposal, nobody is DMed.
5. Kim could instead tap **Decline** and give a reason. The firing becomes `declined`, Sam
   gets the reason by DM, and it's never posted anywhere. Only Sam (in their list) and KMs
   (by link) can see it.
6. If nobody accepts or declines it by the end of its day, the system declines it ("No kiln
   master took this firing in time") and DMs Sam.

### Ownership after acceptance

- Another KM can **Take over from Kim**; Kim gets a DM.
- Kim can **Drop this firing** before the kiln starts. It **stays scheduled, announced and
  open for requests**, now without an owner. The card says "Needs a kiln master", and every
  KM gets a DM. Any KM can take it again.

### Requesting space

Alice scans the wheel QR, opens `/upcoming`, taps **Request space**, signs in if she needs
to, and submits her work, share, cone, glazed flag and clay body.

Requests are open only while the firing is scheduled or on hold, announced, before the
cutoff, and not closed by a KM. Each person can have one live request; the proposer can't
request in their own firing.

**Notifications:**

- The **owner** gets "📩 Alice requested 10% in …", or every KM if nobody owns the firing.
- The channel card usually doesn't change, because fullness and the participant count only
  include approved requests.
- Alice sees any compatibility or overfill warning straight away.

### Kim decides

- **Approve:** the request counts toward fullness. Alice gets a DM with Kim's optional note,
  and the card is edited to show the new fullness and participant count.
- **Decline:** Alice gets a DM with the note; the card usually stays the same.
- Members see live requests (name, work, share). Decision notes and compatibility flags are
  visible only to the requester and KMs.
- Editing an approved request sends it back to `pending`, so it needs approval again.

### Card after approval

```
Status: Scheduled · ~85% full · room for ~15%
Proposed by Sam · 3 participants
Run by Kim
```

---

## Story 3 — The firing happens

> **As Kim**, I want to start the kiln in one tap, and be told when it's cool.

> **As Carol**, I want to unload when the kiln is actually cool, even if that's earlier than
> the estimate.

> **As Alice**, I want a DM when the work is ready for pickup.

### Flow

1. **Day-of reminder:** at 8am studio time, the owner gets "🌅 … is today." If nobody runs
   it, every KM gets the reminder.
2. **Start:** a KM taps **START FIRING**. The server sets `started_at`,
   `firing_ends_at = started_at + firing_minutes` and
   `unloadable_at = firing_ends_at + cooldown_minutes`. The card is edited and a thread
   reply is posted.
3. **Automatic cooling:** the 5-minute job sets `cooling` at `firing_ends_at`. The card is
   edited; **nothing else is sent**.
4. **Cooled:** once `unloadable_at` passes, a thread reply says "🧊 Cooled — ready to
   unload", and the owner (or every KM) gets a DM. The status stays `cooling`, and the UI
   says "ready to unload".
5. **Unload:** anyone signed in can tap **Unloaded: ready for pickup**, from `firing` or
   `cooling`. Unloading early is allowed (the confirm screen warns). This records
   `unloaded_at`, sets `completed`, edits the card, posts "✅ Ready for pickup!" in the
   thread, and DMs the proposer and every approved requester.
6. **Missed start / unload:** a scheduled firing not started by the end of its day plus the
   grace, or one not unloaded by `unloadable_at` plus the grace, DMs the owner. After the
   escalation grace, every KM and admin is DMed.
7. **Auto-complete:** if nobody marks it unloaded 24 hours after the escalation is due, the
   system completes it ("assumed unloaded"). **Nobody is DMed**, since people have
   probably collected their work; only the card changes.

### Fixing the record

- KMs can back-date a status change (up to 7 days, and not before the previous step).
- Correcting `started_at` recomputes `firing_ends_at` and `unloadable_at`. If that moves the
  ready time into the future, the cooled notice and the missed-unload reminders go out again
  at the new time.
- Corrections don't rewind the status.

---

## Story 4 — A small firing waits for more work

> **As Kim**, I want to put a small firing on hold rather than cancel it, and have it come
> back on when someone proposes the same kind of firing.

> **As Bob**, I want my proposal to just join that firing.

1. On the day, Kim's cone 10 glaze firing is only 15% full. Kim taps **Put on hold** with a
   reason. Participants are told, and `/upcoming` shows it as "Waiting for more work".
2. Weeks later, Bob proposes a cone 10 glaze firing on the same kiln. The propose form
   already says: "A matching firing is waiting for more work. Your proposal will join it and
   move it to the day you pick."
3. On submit, the server runs the usual checks for Bob's day. Then, instead of creating a
   new proposal, it:
   - moves the waiting firing to Bob's day (the requests window and reminders re-arm)
   - puts it back to `scheduled`, keeping its owner and profile
   - adds Bob's work as an **approved** request
4. The card is edited, the thread gets "🔥 Back on for <day>", existing participants get a
   DM, and the owner gets a DM (or every KM, if it has no owner).
5. Bob lands on the firing page with "You've been added to a firing that was waiting for
   more work".

"Matching" means an on-hold firing on the same kiln, with the same firing type and cone. If
several match, the oldest wins. Waiting firings the proposer is already in (as proposer, or
with a live request) are skipped; with no other match, they get a normal private proposal.
The join can push fullness past 100%; the owner sees the share in their DM and can still
decline the request before START. Proposal notes are added to the request's description.

---

## Who can do what

| Action | Who |
|---|---|
| Propose | Anyone signed in |
| Accept and take / decline a proposal | Any KM or admin |
| Take a dropped firing / take over | Any KM or admin |
| Drop / change profile | The owner, or an admin |
| Approve or decline requests | Any KM or admin |
| Hold (scheduled) / release / reschedule / cancel (scheduled or on hold) | Any KM or admin |
| Start the kiln | Any KM or admin |
| Unload | Anyone signed in |
| Correct a recorded time | Any KM or admin |

---

## Notification cheat sheet

| Event | Main message | Thread | DMs |
|---|---|---|---|
| Proposed | — (private) | — | Every KM except the actor |
| Accepted | Posted (unless full) | — | Proposer |
| Declined (by a KM or at day end) | — | — | Proposer, with the reason |
| Taken over | Edited | — | Previous owner |
| Dropped | Edited ("Needs a kiln master") | — | Every KM except the actor |
| Request submitted | (usually no change) | — | Owner, or every KM if no owner |
| Request approved | Edited (fullness/count) | — | Requester |
| Request declined | (usually no change) | — | Requester |
| Requests closed | Edited | — | Owner if under-filled; every KM if there's no owner |
| Day of firing | — | — | Owner, or every KM if no owner |
| Firing started | Edited | 🔥 Firing started … | — |
| Cooling (automatic) | Edited | — | — |
| Cooled, ready to unload | — | 🧊 Cooled — ready to unload | Owner, or every KM |
| Unloaded | Edited | ✅ Ready for pickup! | Proposer and approved requesters |
| Missed start or unload | — | — | Owner; then every KM and admin |
| Auto-completed | Edited ("assumed unloaded") | — | — |
| Joined by a matching proposal | Edited | 🔥 Back on for <day> | Owner (or every KM) and participants |
| Hold / reschedule / cancel | Edited | Reschedule/cancel reply | Participants |

"Participants" means the proposer plus pending and approved requesters.

---

## Behaviours worth knowing

1. **A proposal is invisible until it's accepted.** Kiln masters hear about it by DM; nobody
   else does.
2. **A full firing is booked but never announced.** It shows as "Full" on `/upcoming` and in
   the calendar, and takes no requests.
3. **Dropping doesn't un-announce.** A dropped firing stays scheduled and open; it just needs
   a new owner.
4. **A pending request is invisible in the channel.** Only approved requests count toward
   fullness and the participant count; the owner's DM is the signal.
5. **A pending request can be forgotten.** If nobody decides before START, it stays pending
   and the requester isn't told.
6. **Cooling is an estimate.** Auto-cooling and the cooled notice use the profile's times. If
   the kiln runs longer, correct the start time; the notices re-arm.
7. **Unloading early is allowed.** The estimate is a warning, not a gate.
8. **The 5-minute job is the clock.** Automatic steps can lag by up to one tick.
9. **A profile change before start re-checks every live request.** Warnings are
   recomputed; requests aren't auto-declined.
10. **Auto-complete is silent.** No pickup DMs, because people have likely collected their work
    already.
11. **The actor rule.** Nobody is DMed about their own action, so a KM who accepts their own
    proposal, or unloads their own firing, gets no DM about it.
12. **Notification failures are silent to users.** Admins can inspect the outbox on
    `/admin`, and the change still succeeds.
