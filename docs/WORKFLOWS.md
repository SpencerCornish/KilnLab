# Workflows: how people actually move through KilnLab

These are diagrams of the **current build**, after the M5 workflow rework (D59–D73). They're traced from the code
(routes, `can.*` flags, the `internal/firing` state machine, `internal/jobs/Due`), not just the spec. Use them to click
through the app and mark where the flow should change. The prose version, with the named cast (Sam, Alice, Kim, …), is
[USER_STORIES.md](USER_STORIES.md).

Terms used throughout:
- **member**: anyone signed in.
- **KM**: kiln master. Admins count as KMs.
- **owner**: the KM who took the firing.
- **announced**: the firing was accepted while it still had room, so it was posted to Discord/Slack and takes requests.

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
13. [Friction: what M5 fixed and what's left](#13-friction-what-m5-fixed-and-whats-left)

---

## 1. Ways in and the page map

_M6 adds `/help` (public) with a "?" key in the header, "What's this?" links beside confusing things, and explanations wherever a button is missing or a page is empty (D80–D81)._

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
    HELPQ(["? in the header, What's this? links"])
  end

  WQR --> UP["/upcoming<br/>public: calendar + accepted firings"]
  KQR --> KILN["/kiln<br/>which firing?"]
  CARD --> FP["/firings/:id<br/>firing page"]
  DM --> FP
  BOOK --> HOME["/<br/>home"]
  ICS --> CAL["/calendar.ics"]
  HELPQ --> HELP["/help<br/>public: guides, glossary, FAQ"]

  UP -- "Request space" --> FP
  UP -- "Details (closed or Full)" --> FP
  UP -- "+ Propose a firing" --> NEW["/firings/new"]
  HOME -- "+ Propose a firing" --> NEW
  HOME -- "firing card<br/>(KMs: 'Waiting for a kiln master' list first)" --> FP
  HOME -- "Admin (admins only)" --> ADMIN["/admin"]
  HOME -- "Sign out" --> UP
  NEW -- "submitted (private proposal,<br/>or joined a waiting firing)" --> FP
  FP -- "← All firings" --> HOME

  KILN -- "exactly one relevant: auto-redirect" --> KF["/kiln/:id<br/>big buttons"]
  KILN -- "several: pick one" --> KF
  KILN -- "none: See the schedule" --> HOME
  KF -- "Firing details" --> FP
  KF -- "Other firings" --> KILN

  ADMIN --> USERS["/admin/users"]
  ADMIN --> SET["/admin/settings"]
  ADMIN --> QR["/admin/qr"]
  ADMIN --> ACT["/admin/activity"]

  LOGIN["/login<br/>Discord or Slack"]
  HOME -. "signed out" .-> LOGIN
  FP -. "signed out" .-> LOGIN
  NEW -. "signed out" .-> LOGIN
  KILN -. "signed out" .-> LOGIN
  LOGIN -. "back to return_to" .-> FP
```

Only `/upcoming`, `/help` and `/calendar.ics` work signed out. Everything else bounces through `/login` and comes back to the page
you asked for. A **proposed** or **declined** firing is "not found" for everyone except its proposer and KMs (D59).

---

## 2. Firing lifecycle

Statuses are defined in `internal/firing/statemachine.go`. Who can press each button is in brackets.

```mermaid
stateDiagram-v2
  [*] --> proposed : Propose [any member], private
  [*] --> scheduled : Propose matching a waiting firing, joins it (M5c)

  proposed --> scheduled : Accept and take [any KM], announced unless full
  proposed --> declined : Decline with a reason [any KM]
  proposed --> declined : day ended, nobody accepted [job]

  scheduled --> on_hold : Put on hold [any KM]
  on_hold --> scheduled : Release hold [any KM]
  on_hold --> scheduled : a matching proposal joins it, takes its date [M5c]

  scheduled --> firing : START FIRING [any KM]
  firing --> cooling : automatic at firing end [job]
  firing --> completed : Unloaded, early [anyone]
  cooling --> completed : Unloaded [anyone]
  cooling --> completed : nobody unloaded, auto-complete [job, silent]

  scheduled --> cancelled : Cancel firing [any KM]
  on_hold --> cancelled : Cancel firing [any KM]

  completed --> [*]
  cancelled --> [*]
  declined --> [*]

  note right of proposed
    Seen only by the proposer and KMs.
    No channel card and no requests.
    Every KM is DMed when it's created.
  end note
  note right of scheduled
    Only a scheduled firing can start.
    Reschedule [any KM] keeps the status
    (proposed, scheduled or on hold).
    Change profile [owner or admin]
    is allowed before start.
  end note
  note right of cooling
    "Ready to unload" is not a status.
    The UI derives it from unloadable_at,
    when the cooled notice also goes out.
  end note
```

The happy path takes four taps by people: **Propose → Accept → START → Unloaded**. Cooling, the cooled notice and
expiry happen on their own.

---

## 3. Who runs a firing (ownership)

Ownership (`managed_by_user_id`) runs alongside the status and decides who gets pinged. Since D63, dropping a firing no
longer un-announces it.

```mermaid
stateDiagram-v2
  [*] --> Unclaimed : proposed (private)
  Unclaimed --> Owned : Accept and take [any KM], proposer DMed
  Owned --> Owned : Take over from X [another KM], X is DMed
  Owned --> Dropped : Drop this firing [owner or admin, before start], all KMs DMed
  Owned --> Dropped : owner loses the KM role
  Dropped --> Owned : Take this firing [any KM]

  note right of Unclaimed
    Still a proposal. Routine alerts
    (cutoff, day-of) go to every KM.
  end note
  note right of Dropped
    Still scheduled and announced,
    still open for requests. Card says
    "Needs a kiln master"; alerts go
    to every KM.
  end note
  note right of Owned
    Routine alerts go to the owner only.
    Other KMs can still act on it
    but aren't pinged.
  end note
```

---

## 4. Request lifecycle

A request is someone (not the proposer) asking for space in an **accepted, announced** firing.

```mermaid
stateDiagram-v2
  [*] --> pending : Request space [member]
  [*] --> approved : proposal joined a waiting firing [M5c]
  [*] --> approved : Add someone [any KM, accepted until unloaded, D83]

  pending --> approved : Approve [any KM, before start]
  pending --> declined : Decline [any KM, before start]
  approved --> declined : Decline
  declined --> approved : Approve
  approved --> pending : Requester edits it
  pending --> pending : Requester edits it

  pending --> withdrawn : Withdraw [requester, requests open]
  approved --> withdrawn : Withdraw [requester, requests open]
  withdrawn --> [*] : can request again while open

  note right of pending
    Requests are open only while the firing
    is scheduled or on hold, announced,
    before the cutoff, and not closed by a KM.
    One live request per person; the proposer
    can't request in their own firing.
  end note
  note left of approved
    Only approved requests count toward
    fullness and the channel card, and only
    approved requesters get the "ready for
    pickup" DM. A request still pending when
    the kiln starts stays pending for good.
  end note
```

---

## 5. Member: getting work into a firing

Alice is at the wheel. This is the most common path in the app.

```mermaid
flowchart TD
  A(["Scan the wheel QR"]) --> B["/upcoming<br/>calendar + accepted firings"]
  B --> C{"Card says?"}
  C -- "Full" --> C0["Details only<br/>(accepted while full: no requests)"]
  C -- "Requests closed /<br/>In the kiln now" --> C1["Details only"]
  C -- "Requests open" --> D["Request space"]
  D --> E{"Signed in?"}
  E -- "no" --> E1["/login<br/>Discord or Slack"] --> F
  E -- "yes" --> F["/firings/:id<br/>request sheet opens on its own"]
  F --> G{"Already have a<br/>live request?"}
  G -- "yes" --> G1["See 'Your request'<br/>Edit / Withdraw"]
  G -- "no" --> H["Fill in: what, share %, cone,<br/>glazed?, clay body"]
  H --> H1["Live warnings:<br/>cone mismatch · glazed in bisque · may not fit"]
  H1 --> I["Send request"]
  I --> J["Status: pending<br/>owner DMed (all KMs if nobody runs it)<br/>channel card unchanged"]
  J --> K{"KM decides"}
  K -- "approve" --> L["DM: approved + note<br/>card shows new fullness"]
  K -- "decline" --> M["DM: declined + note"]
  K -- "never decides before start" --> N["Stays pending.<br/>No DM, ever."]
  L --> O["Bring work, load it"]
  O --> P["DM: ✅ Ready for pickup<br/>(not sent if it auto-completed)"]
  P --> Q(["Collect work"])
```

The calendar shades the day after each firing as its cooling/unload day. A proposal Alice can't see never appears here.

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
  D2 --> E["Pick a day. The form shows:<br/>earliest day (min notice, members) ·<br/>blackouts · booked days (firing + cooling day) ·<br/>'will join a waiting firing' note"]
  E --> F["Your work: what, share %, cone,<br/>clay body · Notes"]
  F --> G["Submit"]
  G --> H{"Server checks"}
  H -- "too soon (member)" --> X1["Rejected: ask a kiln master"]
  H -- "blackout · day or next day booked ·<br/>bad profile · duplicate preset" --> X2["Rejected"]
  H -- "ok" --> W{"A waiting (on hold) firing<br/>on this kiln, same type + cone?"}
  W -- "yes (M5c)" --> J1["Joined: the waiting firing moves to Sam's day,<br/>is back on (scheduled), Sam's work is an approved request.<br/>Owner (or all KMs) + participants told; thread: 🔥 Back on"]
  W -- "no" --> I["Private proposal<br/>Every KM is DMed. No channel card,<br/>not on /upcoming, no requests"]
  I --> K{"Kiln masters"}
  K -- "Accept and take" --> K1["DM: ✅ Kim accepted your proposal<br/>Posted to Discord/Slack unless it's already full"]
  K -- "Decline + reason" --> K2["DM: declined, with the reason<br/>Only Sam (and KMs) can see it"]
  K -- "nobody, by the end of its day" --> K3["Auto-declined<br/>DM: no kiln master took it in time"]
```

---

## 7. Kiln master: running a firing end to end

This is Kim's view. Slanted boxes are things the app does to Kim, not things Kim does.

```mermaid
flowchart TD
  subgraph Before["Before the day"]
    S1[/"DM: Sam proposed Cone 6 glaze (Thu)"/] --> V["/firings/:id<br/>(home: 'Waiting for a kiln master')"]
    V --> T["Accept and take this firing"]
    V --> T2["Decline (reason sent to Sam)"]
    T --> T1["scheduled · card posted unless full · Sam DMed"]
    T1 --> R[/"DM per new request"/]
    R --> R1["Approve / Decline each one<br/>(sheet with optional note)"]
    R1 --> R
    T1 -.-> OPT["Optional: Change profile ·<br/>Reschedule · Put on hold ·<br/>Set fullness · Close requests ·<br/>Cancel · Drop"]
    C1[/"Noon the day before:<br/>requests close automatically"/]
    C1 --> C2[/"DM if under-filled (owner),<br/>or 'needs a kiln master' (all KMs)"/]
  end

  subgraph Day["Firing day"]
    D1[/"8am DM: firing is today<br/>(all KMs if nobody runs it)"/] --> D2["At the kiln: scan kiln QR"]
    D2 --> D3["/kiln/:id → START FIRING"]
    D3 --> D4["Confirm screen: when (back-date ok),<br/>note · shows kiln-off + unload estimates"]
    D4 --> D5["firing · thread reply posted"]
    D5 --> D6[/"Auto → cooling at firing end<br/>(card edit only)"/]
    MS[/"Not started by end of day + 2h:<br/>DM owner → +2h all KMs + admins"/]
  end

  subgraph After["Cooling and unload"]
    CN[/"Cooled: thread '🧊 ready to unload'<br/>+ DM owner (or all KMs)"/] --> U1["Anyone: Unloaded: ready for pickup"]
    U1 --> U2["completed<br/>DM proposer + approved requesters"]
    MU[/"Not unloaded by estimate + 3h:<br/>DM owner → +2h all KMs + admins"/]
    AC[/"Still not unloaded 24h after that:<br/>auto-complete, silently"/]
    FIX["Later: History → Fix a recorded time<br/>(a later start re-arms the notices)"]
  end

  S1 ~~~ C1
  R1 --> D1
  C2 --> D1
  D6 --> CN
  MU -.-> AC
  U2 -.-> FIX
```

---

## 8. At the kiln: the kiln QR

What shows on `/kiln` and `/kiln/:id` depends on the status and who is holding the phone. "Relevant" means in the kiln
now, or scheduled or on hold within ±24h of its day. Proposals never appear at the kiln.

```mermaid
flowchart TD
  A(["Scan the kiln QR<br/>/kiln?k=ID"]) --> B{"Signed in?"}
  B -- "no" --> B1["/login"] --> C
  B -- "yes" --> C{"Relevant firings<br/>on this kiln"}
  C -- "0" --> C0["'No active firing'<br/>→ See the schedule"]
  C -- "1" --> K["/kiln/:id"]
  C -- "2+" --> C2["Which firing? pick list"] --> K

  K --> S{"Status"}
  S -- "on hold" --> H1["No buttons for anyone.<br/>KM: Firing details → Release hold"]
  S -- "scheduled" --> Q{"KM?"}
  Q -- "yes" --> Q1["START FIRING<br/>(plus 'Take this firing' if nobody runs it)"]
  Q -- "no" --> Q2["'Only kiln masters can start the kiln.'"]
  S -- "firing / cooling" --> U["Unloaded: ready for pickup<br/>(anyone; warns if before estimate)"]
  Q1 --> DONE["✓ Saved placard → Next step"]
  U --> DONE
```

---

## 9. Notifications over one firing

This is the happy path, showing who hears what. "Channel" is the Discord and Slack main message, which is edited in
place.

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
  App-->>Kim: DM "Sam proposed …"
  App-->>Lee: DM "Sam proposed …"
  Note over Ch: Nothing posted yet (private)
  Kim->>App: Accept and take
  App->>Ch: Post card "Run by Kim"
  App-->>Sam: DM "Kim accepted your proposal"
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
  App->>Ch: Edit "Cooling" (no reply, no DM)
  Jobs->>App: Ready to unload
  App->>Ch: Thread "🧊 Cooled — ready to unload"
  App-->>Kim: DM "has cooled"
  Alice->>App: Unloaded: ready for pickup
  App->>Ch: Edit "Ready for pickup" + thread reply
  App-->>Sam: DM ready for pickup
  Note over Alice: Actor is never DMed about her own action
```

Other events:

| Event | Main message | Thread | DMs |
|---|---|---|---|
| Declined (by a KM or at day end) | — | — | Proposer, with the reason |
| Accepted while full | Posted, "Full: not taking requests" (D87) | — | Proposer ("announced as full, won't take requests") |
| Dropped | Edited ("Needs a kiln master") | — | All KMs except the actor |
| Joined by a matching proposal (M5c) | Edited | 🔥 Back on for <day> | Owner (or all KMs) + existing participants |
| Auto-completed | Edited ("Completed (assumed unloaded)") | — | — |
| Hold / reschedule / cancel | Edited | Reschedule/cancel reply | Participants |
| KM adds someone (D83) | Edited (count, fullness) | — | The person added |

Every row in the outbox is listed on `/admin` with its recipient (DMs), firing, and the channel/thread of the card;
once sent it records what was done (posted / updated / unchanged, thread reply, DM'd platform user, not announced,
dry run) (D84). Admins can resend any sent or failed row: DMs as they were, cards refreshed (or posted as a new card
in the current channel) (D85).

---

## 10. The clock: automatic jobs

This is everything the 5-minute runner does, measured from the firing's day **D**. The defaults come from
`/admin/settings`.

```mermaid
flowchart LR
  P["Proposed<br/>≥ 48h before D (members)<br/>KMs DMed"] --> RC["D-1 12:00<br/>Requests close<br/>proposal: 'needs a KM' DM<br/>accepted: under-filled DM"]
  RC --> DR["D 08:00<br/>Day-of DM<br/>owner, or all KMs"]
  DR --> DE["D ends 24:00"]
  DE --> AD["still proposed:<br/>auto-declined, proposer DMed"]
  DE --> MS["scheduled, not started:<br/>+2h missed start DM<br/>+2h more: escalate"]

  DR -. "KM taps START" .-> ST["started_at"]
  ST --> FE["+ firing time<br/>auto → cooling (silent)"]
  FE --> UL["+ cooldown = unloadable_at<br/>cooled notice: thread + DM"]
  UL --> MU["+3h: missed unload DM<br/>+2h more: escalate"]
  MU --> AC["+24h after that (setting):<br/>auto-complete, silent"]
```

---

## 11. Admin: setting the studio up

```mermaid
flowchart TD
  A(["Home → Admin<br/>(admins only)"]) --> I["/admin<br/>+ notification outbox"]
  I --> U["/admin/users<br/>toggle admin · sign someone out"]
  I --> S["/admin/settings"]
  I --> Q["/admin/qr<br/>print wheel + per-kiln codes"]
  I --> L["/admin/activity<br/>who did what: firings, sign-ins,<br/>admin edits, automatic"]
  S --> S1["Studio rules: min notice, requests close,<br/>timezone, public days ahead, under-filled %"]
  S --> S1b["KM alerts: missed start/unload, escalation,<br/>day-of hour, auto-complete after (hours)"]
  S --> S2["Firing types · cones"]
  S --> S3["Discord / Slack channel IDs"]
  S --> S4["Kilns: add / edit / deactivate"]
  S --> S5["Firing profiles per kiln"]
  S --> S6["Blackout dates per kiln"]

  R1(["Discord 'Kiln Master' role"]) -. "synced at sign-in + hourly" .-> KM["KM in the app"]
  R2(["Bootstrap env var or /admin/users"]) -.-> AD["Admin in the app"]
```

---

## 12. Who can press what

The owner/other-KM split matters: some controls belong to the owner, others to any KM.

| Button | Member | Any KM | Owner | Admin |
|---|:-:|:-:|:-:|:-:|
| Propose a firing | ✓ | ✓ (can skip min notice) | | ✓ |
| Request space / edit / withdraw (own) | ✓ (accepted, announced firings; not your own proposal) | ✓ | | ✓ |
| Accept and take a proposal / Take a dropped firing / Take over | | ✓ | | ✓ |
| Decline a proposal | | ✓ | | ✓ |
| Drop this firing | | | ✓ | ✓ (only if someone owns it) |
| Change profile | | | ✓ | ✓ |
| Approve / Decline requests | | ✓ | ✓ | ✓ |
| Add someone (approved, ignores the requests window; scheduled → cooling) | | ✓ | ✓ | ✓ |
| Put on hold (scheduled) / Release / Reschedule / Cancel (scheduled or on hold) | | ✓ | ✓ | ✓ |
| Set fullness / Close-reopen requests | | ✓ | ✓ | ✓ |
| START FIRING | | ✓ | ✓ | ✓ |
| Unloaded: ready for pickup | ✓ | ✓ | ✓ | ✓ |
| Fix a recorded time | | ✓ | ✓ | ✓ |
| Settings, profiles, blackouts, users, QR | | | | ✓ |

Rules that bind everyone, KMs included: blackout days, and the kiln-day rule (a firing books its day and the next, so
live firings on one kiln are 2+ days apart).

---

## 13. Friction: what M5 fixed and what's left

This is the original list from the first mapping, re-checked against the code after M5.

**Fixed or changed by M5**

- ✅ **An unclaimed firing slipped past its day silently (was #4).** Proposals now expire at the end of their day,
  and the proposer is told (D62).
- ✅ **Starting an unclaimed firing at the kiln took two taps (was #5).** Proposals are accepted before they reach the
  kiln. A dropped firing can be started without taking it first.
- 🟡 **There was no "what needs me" view (was #8).** KMs now get a "Waiting for a kiln master" list on home.
  Requests waiting on a decision still only arrive by DM.
- 🟡 **Members saw no reason for missing buttons at the kiln (was #11).** Proposals no longer appear there, but an on-hold
  firing still shows nothing (see 3 below).

**Still open**

**Proposers and requesters**

1. **A proposer can't change or withdraw their own proposal.** There's no edit for the proposer's work, and only a KM
   can decline it.
2. **A pending request can be forgotten.** If no KM decides before START, it stays pending forever and the requester
   gets no DM.
3. **Requesters aren't told about requests closing.**

**Kiln masters**

4. **An on-hold firing is a dead end at the kiln.** A KM has to open Firing details → Release hold → come back →
   START.
5. **The rules for who can press what are still mixed.** Any KM can hold, reschedule or cancel someone else's
   firing, but only the owner (or an admin) can drop it or change its profile.
6. **Approvals are one at a time.** There's no bulk approve.
7. **KMs can't manage profiles or blackouts** (admin only), though they can save an "Other" firing as a preset.

**At the kiln and navigation**

8. **"No active firing" points to the full schedule,** not to anything for this kiln.
9. **Signed-in people can't easily get back to `/upcoming`.**
10. **Signed-out visitors who tap the logo land on the login screen.**
11. **Firing and cooling cards on `/upcoming` have no link.**

**New with M5 (by design, but worth watching)**

12. **A firing accepted while full can never be announced** (D69), even if space opens up later.
13. **A proposal that joins a waiting firing skips KM review** and is approved as is (D65). A large share could overfill
    the firing; the KM is told and can still decline the request before START (D75).
14. **Declined firings aren't in KMs' home lists.** The owner decided to keep it that way (D77).
