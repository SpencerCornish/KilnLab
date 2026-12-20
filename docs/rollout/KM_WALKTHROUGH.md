# Kiln master walkthrough: a 20-minute live session

For the facilitator running the first session with new kiln masters. The group watches (or follows on their phones) while you
drive a practice copy of the app. Nothing here touches real data or sends real messages.

## Before the session (10 minutes)

1. `make db-reset && make seed && make dev`. Keep `NOTIFICATIONS_DRY_RUN=true`, so DMs are shown in the app instead of sent.
2. Open `http://localhost:5173/login`. Sign in with the dev login as **Kim**: type `Kim`, ArtLab, tick **Kiln master**.
3. Open a second browser window (private/incognito) and leave the login page up. You'll use it for **Sam** and **Lee**.
4. Open **/admin** in a third tab (sign in as an admin there, or tick **Admin** for Kim). The Notifications list there is where the
   "DMs" show up.
5. Phone check: if the group uses phones, run `make dev` with the Vite `--host` URL and give them that address.

The seed data gives you:

| Firing | State | Use |
|---|---|---|
| Sam's "Dinnerware set", cone 6, in 11 days | Private proposal | Step 1: accept |
| Alice's cone 6 glaze, in 5 days | Scheduled. Bob (25%) and Carol (20%, **cone 5**, a mismatch) are pending | Steps 2 and 5 |
| Kim's cone 06 bisque, in 2 days | Scheduled, Alice approved, Bob pending | Step 3 |
| Alice's cone 6 glaze, started 3 hours ago | Firing now | Step 3 (unload it first) |
| Bob's cone 10 glaze, in 8 days | On hold | Mention in step 5 |
| Sam's bisque, in 14 days | Scheduled and **full** | Mention: booked, never announced |

Only Kim is a kiln master in the seed. You'll make a second one (**Lee**) in step 6.

## Agenda

| Time | Step |
|---|---|
| 0:00 | Welcome and the one-picture overview |
| 0:02 | 1. Accept a proposal |
| 0:05 | 2. Approve a request |
| 0:08 | 3. START at the kiln |
| 0:11 | 4. Fix a time, and the cooled notice |
| 0:14 | 5. Hold, then a matching proposal joins it |
| 0:17 | 6. Drop and take over |
| 0:19 | Wrap-up and the cheat sheet |

### 0:00 Welcome (2 minutes)

**Say:** "Four taps by people: Propose, Accept, START, Unloaded. Everything else (cooling, the cooled notice, reminders)
happens on its own. You'll be the owner of a firing: you get the routine DMs for it, and other KMs aren't pinged."

Hand out [KM_CHEAT_SHEET.md](KM_CHEAT_SHEET.md).

### 1. Accept a proposal (3 minutes)

**Do (as Kim):** Home → **Waiting for a kiln master** → Sam's *Dinnerware set* → **Accept & take this firing**.

**Say:** "Until now this was private. Only Sam and the KMs could see it. Accepting makes me the owner, posts the card in the
channels, and Sam gets a DM. If I couldn't run it, I'd tap **Decline** and give a reason, and Sam would get that reason by DM."

**Click through:**
- The firing page now says "Run by Kim".
- `/upcoming` (open it signed out) now shows the firing, with **Request space**.
- `/admin` → Notifications shows the DM to Sam.

### 2. Approve a request (3 minutes)

**Do:** Open Alice's cone 6 firing (in 5 days). Show the two pending requests.

**Say:** "Carol's request has a warning: she picked cone 5 for a cone 6 firing. Warnings never decline anything. I decide."

**Click:**
1. Bob's request → **Approve 25%** → type a note ("Thanks, bring it Thursday") → confirm.
2. Carol's request → **Decline** → note ("Wrong cone, try the next cone 5 firing").
3. In `/admin` → Notifications, show both DMs. Point out that the note went to the requester only.

**Say:** "Only approved requests count toward fullness. A request nobody decides stays pending forever, and the person never
hears. Decide before START."

### 3. START at the kiln (3 minutes)

The seed has a firing in the kiln already, and a kiln day is two days, so first clear the day:

**Do:**
1. Open `/kiln` (this is where the kiln QR leads). Tap **Unloaded: ready for pickup** on the firing that's already in the kiln.
   **Say:** "Anyone signed in can do this. Early is allowed, but it warns you." (Alice and Carol get a pickup DM.)
2. Open Kim's cone 06 bisque (in 2 days) → **Reschedule** → pick **today**.
   **Say:** "KMs can book short notice. Members can't."
3. Go back to `/kiln`. With one relevant firing it jumps straight to it. Tap **START FIRING**.
4. On the confirm screen show the time field and the two estimates, then confirm.

**Say:** "A member who opens this page sees 'Only kiln masters can start the kiln.' The card now says Firing, and a thread reply
was posted. Cooling starts by itself when the estimate runs out. Nothing is sent when it does."

### 4. Fix a time, and the cooled notice (3 minutes)

**Say:** "Say I forgot to tap START until later, or the kiln actually started yesterday. I can fix the record."

**Do:** On the firing page → **History** → next to **Started** tap **Fix** → pick a time about **21 hours ago** → save.

**Say:** "The estimated kiln-off and 'ready to unload' times moved with it. The ready time is now in the past, so the app will
send the cooled notice on its next 5-minute check."

Carry on to step 5. When the tick runs (up to 5 minutes), show `/admin` → Notifications: a **thread reply** "🧊 Cooled — ready to
unload" and a **DM** to Kim.

**Say:** "Fixing a start time into the future would re-arm all the reminders for the new time."

### 5. Hold, then a matching proposal joins it (3 minutes)

**Do (Kim):** Open Alice's cone 6 firing (in 5 days) → **Put on hold** → reason "Only 30% full, waiting for more work".

**Say:** "I didn't cancel it. `/upcoming` now calls it 'Waiting for more work'. Alice, Bob and everyone in it get a DM."

**Do (second window, as Sam, ArtLab, not a kiln master):** `/firings/new` → pick the kiln, **Cone 6 Glaze — standard**, a day
about 18 days from now (not within a day of the other firings) → fill in the work → read the note on the form → submit.

**Say:** "Before Sam even submits, the form says 'A matching firing is waiting for more work. Your proposal will join it and move
it to the day you pick.' Matching means the same kiln, firing type and cone."

**Click:**
- Sam lands on the firing with "You've been added to a firing that was waiting for more work".
- Kim's window: the firing is back to **Scheduled**, on Sam's day, still run by Kim. Sam's work is already an approved request.
- Notifications: a thread reply "🔥 Back on for …", DMs to Kim and the earlier participants.

**Say:** "Sam's request skipped review. Check the share. If it pushes the firing over 100% I can still decline the request
before START." (Bob's cone 10 firing in the seed is on hold the same way. A cone 10 glaze proposal would join it.)

### 6. Drop and take over (2 minutes)

**Do (Kim):** Open the firing Sam joined → **Drop this firing** → confirm.

**Say:** "It doesn't disappear. It stays announced and open for requests, but the card says 'Needs a kiln master', and every KM gets a DM.
Use this when you can't make it."

**Do:** In the second window sign in with dev login as **Lee**, ArtLab, tick **Kiln master**. Open the firing → **Take this
firing**. In `/admin`, show Lee was told, then Kim was told of the take-over.

**Say:** "If Lee had been the owner and I needed it, I'd use **Take over from Lee**, and Lee would get a DM."

### 0:19 Wrap-up (1 minute)

- Hand out the cheat sheet again. Point at the "If X, then Y" table.
- "Settings (notice, grace times, profiles) belong to the admins. Tell them if something looks wrong."
- Mention `/help` and the **?** key for the full guide.

## After the session: feedback checklist

Ask each person, and write down the answers:

- [ ] Could you find **Waiting for a kiln master** without help?
- [ ] Was the difference between **Accept**, **Take** and **Take over** clear?
- [ ] Did you understand who gets which DM, and why you weren't pinged for firings you don't own?
- [ ] Would you have tapped **START** at the kiln on your own? What stopped you?
- [ ] Is the "ready to unload" wording clear to a member who isn't a KM?
- [ ] What would you have expected a pending request to do if you never decided it?
- [ ] Which DM was confusing or too noisy?
- [ ] Did the hold → matching proposal flow make sense? Would you expect to be asked first?
- [ ] Did anything on the phone feel too small, too slow, or too far down the page?
- [ ] What would you want on the cheat sheet that isn't there?
- [ ] Do you know who to contact when something looks wrong?

Facilitator notes to capture: where people hesitated, what they asked twice, what you'd reword in `/help`, and any bug.
