# Workflows: how people actually move through KilnLab

Diagrams of the **current build**, traced from the code (routes, `can.*` flags,
`internal/firing` state machine, `internal/jobs/Due`), not just the spec. Use them
to click through the app and mark where the flow should change. The prose version,
with the named cast (Sam, Alice, Kim, …), is [USER_STORIES.md](USER_STORIES.md).

Legend used throughout: **member** = anyone signed in; **KM** = kiln master (admins
count as KMs); **owner** = the KM who took the firing.

1. [Ways in and the page map](#1-ways-in-and-the-page-map)
2. [Firing lifecycle](#2-firing-lifecycle)
3. [Who runs a firing (ownership)](#3-who-runs-a-firing-ownership)
4. [Request lifecycle](#4-request-lifecycle)
5. [Member: getting work into a firing](#5-member-getting-work-into-a-firing)
6. [Member: proposing a firing](#6-member-proposing-a-firing)
7. [Kiln master: running a firing end to end](#7-kiln-master-running-a-firing-end-to-end)
8. [At the kiln: the kiln QR](#8-at-the-kiln-the-kiln-qr)
9. [Notifications over one firing](#9-notifications-over-one-firing)
10. [The clock: automatic jobs](#10-the-clock-automatic-jobs)
11. [Admin: setting the studio up](#11-admin-setting-the-studio-up)
12. [Who can press what](#12-who-can-press-what)
13. [Friction spotted while mapping](#13-friction-spotted-while-mapping)

---

## 1. Ways in and the page map

Most people never type a URL. They arrive from a QR code, a channel card, or a DM.

```mermaid
flowchart LR
  subgraph In["Ways in"]
    WQR(["Wheel QR"])
    KQR(["Kiln QR<br/>/kiln?k=ID"])
    CARD(["Discord / Slack card"])
    DM(["Bot DM"])
    BOOK(["Bookmark / logo"])
    ICS(["Calendar app"])
  end

  WQR --> UP["/upcoming<br/>public: calendar + cards"]
  KQR --> KILN["/kiln<br/>which firing?"]
  CARD --> FP["/firings/:id<br/>firing page"]
  DM --> FP
  BOOK --> HOME["/<br/>home: all active firings"]
  ICS --> CAL["/calendar.ics"]

  UP -- "Request space" --> FP
  UP -- "Details (requests closed)" --> FP
  UP -- "+ Propose a firing" --> NEW["/firings/new"]
  HOME -- "+ Propose a firing" --> NEW
  HOME -- "firing card" --> FP
  HOME -- "Admin (admins only)" --> ADMIN["/admin"]
  HOME -- "Sign out" --> UP
  NEW -- "submitted" --> FP
  FP -- "← All firings" --> HOME

  KILN -- "exactly one relevant: auto-redirect" --> KF["/kiln/:id<br/>big buttons"]
  KILN -- "several: pick one" --> KF
  KILN -- "none: See the schedule" --> HOME
  KF -- "Firing details" --> FP
  KF -- "Other firings" --> KILN

  ADMIN --> USERS["/admin/users"]
  ADMIN --> SET["/admin/settings"]
  ADMIN --> QR["/admin/qr"]

  LOGIN["/login<br/>Discord or Slack"]
  HOME -. "signed out" .-> LOGIN
  FP -. "signed out" .-> LOGIN
  NEW -. "signed out" .-> LOGIN
  KILN -. "signed out" .-> LOGIN
  LOGIN -. "back to return_to" .-> FP
```

Only `/upcoming` and `/calendar.ics` work signed out. Everything else bounces through
`/login` and comes back to the page you asked for.

---

## 2. Firing lifecycle

Statuses are `internal/firing/statemachine.go`. Who can press each button is in
brackets.

```mermaid
stateDiagram-v2
  [*] --> proposed : Propose [any member]

  proposed --> scheduled : Take this firing [any KM]
  scheduled --> proposed : Drop this firing [owner or admin]

  proposed --> on_hold : Put on hold [any KM]
  scheduled --> on_hold : Put on hold [any KM]
  on_hold --> proposed : Release hold, was proposed [any KM]
  on_hold --> scheduled : Release hold, was scheduled [any KM]

  scheduled --> firing : START FIRING [any KM]
  firing --> cooling : automatic at firing end [5-min job]
  firing --> completed : Unloaded, early [anyone]
  cooling --> completed : Unloaded [anyone]

  proposed --> cancelled : Cancel firing [any KM]
  scheduled --> cancelled : Cancel firing [any KM]
  on_hold --> cancelled : Cancel firing [any KM]

  completed --> [*]
  cancelled --> [*]

  note right of scheduled
    Only a scheduled firing can start,
    so a firing must be taken first.
    Reschedule [any KM] and Change profile
    [owner or admin] keep the status.
  end note
  note right of cooling
    "Ready to unload" is not a status.
    The UI derives it from unloadable_at.
  end note
```

The happy path is four taps by people: **Propose → Take → START → Unloaded**.
Cooling happens on its own.

---

## 3. Who runs a firing (ownership)

Ownership (`managed_by_user_id`) runs alongside the status and decides who gets
pinged.

```mermaid
stateDiagram-v2
  [*] --> Unclaimed : proposed
  Unclaimed --> Owned : Take this firing [any KM]
  Owned --> Owned : Take over from X [another KM], X is DMed
  Owned --> Unclaimed : Drop this firing [owner or admin, before start], all KMs DMed
  Owned --> Unclaimed : owner loses the KM role

  note right of Unclaimed
    Routine alerts go to every KM.
    Card says "Needs a kiln master".
  end note
  note right of Owned
    Routine alerts go to the owner only.
    Other KMs can still act on it
    but are not pinged.
  end note
```

---

## 4. Request lifecycle

A request is someone (not the proposer) asking for space in a firing.

```mermaid
stateDiagram-v2
  [*] --> pending : Request space [member, requests open, no other live request]

  pending --> approved : Approve [any KM, before start]
  pending --> declined : Decline [any KM, before start]
  approved --> declined : Decline
  declined --> approved : Approve
  approved --> pending : Requester edits it
  pending --> pending : Requester edits it

  pending --> withdrawn : Withdraw [requester, requests open]
  approved --> withdrawn : Withdraw [requester, requests open]
  withdrawn --> [*] : can request again while open

  note right of approved
    Only approved requests count toward
    fullness and the channel card, and
    only approved requesters get the
    "ready for pickup" DM.
  end note
  note left of pending
    If the kiln starts while a request
    is still pending, it stays pending
    for good and nobody tells the requester.
  end note
```

---

## 5. Member: getting work into a firing

Alice at the wheel. This is the most common path in the app.

```mermaid
flowchart TD
  A(["Scan the wheel QR"]) --> B["/upcoming<br/>calendar + firing cards"]
  B --> C{"Card says<br/>requests open?"}
  C -- "no" --> C1["Details only<br/>(or 'In the kiln now')"]
  C -- "yes" --> D["Request space"]
  D --> E{"Signed in?"}
  E -- "no" --> E1["/login<br/>Discord or Slack"] --> F
  E -- "yes" --> F["/firings/:id<br/>request sheet opens on its own"]
  F --> G{"Already have a<br/>live request?"}
  G -- "yes" --> G1["See 'Your request'<br/>Edit / Withdraw"]
  G -- "no" --> H["Fill in: what, share %, cone,<br/>glazed?, clay body"]
  H --> H1["Live warnings:<br/>cone mismatch · glazed in bisque · may not fit"]
  H1 --> I["Send request"]
  I --> J["Status: pending<br/>owner DMed (all KMs if unclaimed)<br/>channel card unchanged"]
  J --> K{"KM decides"}
  K -- "approve" --> L["DM: approved + note<br/>card shows new fullness"]
  K -- "decline" --> M["DM: declined + note"]
  K -- "never decides before start" --> N["Stays pending.<br/>No DM, ever."]
  L --> O["Bring work, load it"]
  O --> P["DM: ✅ Ready for pickup"]
  P --> Q(["Collect work"])
```

---

## 6. Member: proposing a firing

Sam wants a firing that doesn't exist yet.

```mermaid
flowchart TD
  A(["+ Propose a firing<br/>(from / or /upcoming)"]) --> B["/firings/new"]
  B --> C["Pick a kiln"]
  C --> D{"Firing profile"}
  D -- "a preset" --> D1["See type, cone,<br/>firing + cooldown time"]
  D -- "Other" --> D2["Enter name, type, cone,<br/>firing + cooldown time"]
  D2 -.-> D3["KM/admin only:<br/>Save as a preset for this kiln"]
  D1 --> E
  D2 --> E["Pick a day<br/>earliest = now + min notice for members<br/>blackout days listed; submit disabled on one"]
  E --> F["Your work: what, share %, cone,<br/>clay body · Notes"]
  F --> G["Submit"]
  G --> H{"Server checks"}
  H -- "too soon (member)" --> X1["Rejected: ask a kiln master"]
  H -- "blackout / bad profile /<br/>duplicate preset name" --> X2["Rejected"]
  H -- "ok" --> I["Created as proposed<br/>profile snapshotted onto the firing"]
  I --> J["Channel card posted:<br/>'Needs a kiln master'<br/>no DMs, no @mentions"]
  I --> K["/firings/:id"]
  K --> L(["Wait for a KM to take it.<br/>Sam can't edit or cancel it."])
```

---

## 7. Kiln master: running a firing end to end

Kim's view. Dashed boxes are things the app does to Kim, not things Kim does.

```mermaid
flowchart TD
  subgraph Before["Before the day"]
    S1[/"Sees 'Needs a kiln master'<br/>on the channel card"/] --> T["/firings/:id → Take this firing"]
    T --> T1["scheduled · card: 'Run by Kim'"]
    T1 --> R[/"DM per new request"/]
    R --> R1["Approve / Decline each one<br/>(sheet with optional note)"]
    R1 --> R
    T1 -.-> OPT["Optional: Change profile ·<br/>Reschedule · Put on hold ·<br/>Set fullness · Close requests ·<br/>Cancel · Drop"]
    C1[/"Noon the day before:<br/>requests close automatically"/]
    C1 --> C2[/"DM if under-filled<br/>(or to all KMs if still unclaimed)"/]
  end

  subgraph Day["Firing day"]
    D1[/"8am DM: firing is today<br/>(all KMs if unclaimed)"/] --> D2["At the kiln: scan kiln QR"]
    D2 --> D3["/kiln/:id → START FIRING"]
    D3 --> D4["Confirm screen: when (back-date ok),<br/>note · shows kiln-off + unload estimates"]
    D4 --> D5["firing · thread reply posted"]
    D5 --> D6[/"Auto → cooling at firing end"/]
    MS[/"Not started by end of day + 2h:<br/>DM owner → +2h all KMs + admins"/]
  end

  subgraph After["Unload"]
    U1["Anyone: Unloaded: ready for pickup"] --> U2["completed<br/>DM proposer + approved requesters"]
    MU[/"Not unloaded by estimate + 3h:<br/>DM owner → +2h all KMs + admins"/]
    FIX["Later: History → Fix a recorded time"]
  end

  S1 ~~~ C1
  R1 --> D1
  C2 --> D1
  D6 --> U1
  U2 -.-> FIX
```

---

## 8. At the kiln: the kiln QR

What shows on `/kiln` and `/kiln/:id` depends on the status and who is holding the
phone. "Relevant" means in the kiln now, or proposed/on hold/scheduled within ±24h
of its day.

```mermaid
flowchart TD
  A(["Scan the kiln QR<br/>/kiln?k=ID"]) --> B{"Signed in?"}
  B -- "no" --> B1["/login"] --> C
  B -- "yes" --> C{"Relevant firings<br/>on this kiln"}
  C -- "0" --> C0["'No active firing'<br/>→ See the schedule"]
  C -- "1" --> K["/kiln/:id"]
  C -- "2+" --> C2["Which firing? pick list"] --> K

  K --> S{"Status"}
  S -- "proposed" --> P{"KM?"}
  P -- "yes" --> P1["Take this firing"] --> P2["START FIRING"]
  P -- "no" --> P3["No buttons, no explanation"]
  S -- "on hold" --> H1["No buttons for anyone.<br/>KM must go to Firing details → Release hold"]
  S -- "scheduled" --> Q{"KM?"}
  Q -- "yes" --> Q1["START FIRING"]
  Q -- "no" --> Q2["'Only kiln masters can start the kiln.'"]
  S -- "firing / cooling" --> U["Unloaded: ready for pickup<br/>(anyone; warns if before estimate)"]
  P2 --> DONE["✓ Saved placard → Next step"]
  Q1 --> DONE
  U --> DONE
```

---

## 9. Notifications over one firing

The happy path, showing who hears what. "Channel" is the Discord and Slack main
message, which is edited in place.

```mermaid
sequenceDiagram
  autonumber
  actor Sam as Sam (member)
  actor Alice as Alice (member)
  actor Kim as Kim (KM)
  actor Lee as Lee (other KM)
  participant App
  participant Ch as Channel card
  participant Jobs as 5-min jobs

  Sam->>App: Propose firing
  App->>Ch: Post card "Needs a kiln master"
  Kim->>App: Take this firing
  App->>Ch: Edit "Run by Kim"
  Alice->>App: Request 10%
  App-->>Kim: DM "Alice requested 10%"
  Note over Lee: Not pinged (Kim owns it)
  Kim->>App: Approve (note)
  App-->>Alice: DM approved + note
  App->>Ch: Edit fullness / count
  Jobs->>App: Requests close (noon, day before)
  App->>Ch: Edit "Requests closed"
  App-->>Kim: DM only if under-filled
  Jobs->>App: Day-of (8am)
  App-->>Kim: DM "is today"
  Kim->>App: START FIRING
  App->>Ch: Edit "Firing now" + thread reply
  Jobs->>App: Firing end reached
  App->>Ch: Edit "Cooling"
  Alice->>App: Unloaded: ready for pickup
  App->>Ch: Edit "Ready for pickup" + thread reply
  App-->>Sam: DM ready for pickup
  Note over Alice: Actor is never DMed about her own action
```

---

## 10. The clock: automatic jobs

Everything the 5-minute runner does, measured from the firing's day **D**. Defaults
come from `/admin/settings`.

```mermaid
flowchart LR
  P["Proposed<br/>≥ 48h before D<br/>(members)"] --> RC["D-1 12:00<br/>Requests close<br/>under-filled / unclaimed DM"]
  RC --> DR["D 08:00<br/>Day-of DM<br/>owner, or all KMs"]
  DR --> DE["D ends 24:00"]
  DE --> MS["+2h: missed start DM<br/>owner, scheduled only"]
  MS --> MSE["+2h: escalate<br/>all KMs + admins"]

  DR -. "KM taps START" .-> ST["started_at"]
  ST --> FE["+ firing time<br/>auto → cooling"]
  FE --> UL["+ cooldown<br/>ready to unload"]
  UL --> MU["+3h: missed unload DM<br/>owner"]
  MU --> MUE["+2h: escalate<br/>all KMs + admins"]
```

---

## 11. Admin: setting the studio up

```mermaid
flowchart TD
  A(["Home → Admin<br/>(admins only)"]) --> I["/admin<br/>+ notification outbox"]
  I --> U["/admin/users<br/>toggle admin · sign someone out"]
  I --> S["/admin/settings"]
  I --> Q["/admin/qr<br/>print wheel + per-kiln codes"]
  S --> S1["Studio rules: min notice, requests close,<br/>timezone, public days ahead, under-filled %,<br/>missed start/unload, escalation, day-of hour"]
  S --> S2["Firing types · cones"]
  S --> S3["Discord / Slack channel IDs"]
  S --> S4["Kilns: add / rename / deactivate"]
  S --> S5["Firing profiles per kiln"]
  S --> S6["Blackout dates per kiln"]

  R1(["Discord 'Kiln Master' role"]) -. "synced at each sign-in" .-> KM["KM in the app"]
  R2(["Bootstrap env var or /admin/users"]) -.-> AD["Admin in the app"]
```

---

## 12. Who can press what

The owner/other-KM split matters: some controls belong to the owner, others to any
KM.

| Button | Member | Any KM | Owner | Admin |
|---|:-:|:-:|:-:|:-:|
| Propose a firing | ✓ | ✓ (can skip min notice) | | ✓ |
| Request space / edit / withdraw (own) | ✓ (not on own proposal) | ✓ | | ✓ |
| Take this firing / Take over | | ✓ | | ✓ |
| Drop this firing | | | ✓ | ✓ |
| Change profile | | | ✓ | ✓ |
| Approve / Decline | | ✓ | ✓ | ✓ |
| Put on hold / Release / Reschedule / Cancel | | ✓ | ✓ | ✓ |
| Set fullness / Close-reopen requests | | ✓ | ✓ | ✓ |
| START FIRING | | ✓ | ✓ | ✓ |
| Unloaded: ready for pickup | ✓ | ✓ | ✓ | ✓ |
| Fix a recorded time | | ✓ | ✓ | ✓ |
| Settings, profiles, blackouts, users, QR | | | | ✓ |

---

## 13. Friction spotted while mapping

These are observations from tracing the code, not decisions. Each one may or may not
be a problem; they're starting points for the click-through.

**Proposers and requesters**

1. **A proposer can't change or call off their own proposal.** There's no edit for
   the proposer's description, share or cone, and only a KM can cancel.
2. **A pending request can be forgotten.** If no KM decides before START, the
   request stays pending forever. The requester gets no DM, not even "ready for
   pickup".
3. **Requesters aren't told about requests closing.** After the cutoff the card just
   says "Requests closed".

**Kiln masters**

4. **An unclaimed firing never triggers missed start.** Missed start only checks
   `scheduled`. A `proposed` firing whose day passes gets the day-of DM (to all KMs)
   and then nothing; it sits in the active list as "proposed" after its day.
5. **Starting an unclaimed firing at the kiln takes two taps:** Take, then START.
   There's no single "take and start".
6. **An on-hold firing is a dead end at the kiln.** `/kiln/:id` shows nothing, so a
   KM has to open Firing details → Release hold (a day form) → come back → START.
7. **The rules for who can press what are mixed.** Any KM can hold, reschedule or
   cancel someone else's firing, but only the owner (or an admin) can drop it or
   change its profile.
8. **There's no "what needs me" view.** Home lists every active firing the same way.
   A KM can't filter to "needs a kiln master", "mine" or "requests waiting on me",
   and request DMs are the only queue.
9. **Approvals are one at a time.** Each one needs its own sheet; there's no bulk
   approve.
10. **KMs can't manage profiles or blackouts,** but they can create a preset by
    saving an "Other" firing when proposing. Profiles and blackouts are admin-only
    in settings.

**At the kiln**

11. **A member at a proposed or on-hold firing sees no buttons and no reason why.**
    Only `scheduled` explains "Only kiln masters can start the kiln."
12. **"No active firing" points to the full schedule.** It doesn't offer anything
    for this kiln, like "propose one here" or "next firing on this kiln".

**Navigation**

13. **Signed-in people can't easily get back to `/upcoming`.** The calendar is there,
    but home has no link to it, and the KilnLab logo goes to `/`.
14. **Signed-out visitors who tap the logo land on the login screen,** not the public
    page.
15. **Firing and cooling cards on `/upcoming` have no link at all,** so a visitor
    can't open the firing to see who's in it.
