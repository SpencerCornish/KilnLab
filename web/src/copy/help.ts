// Wording for /help. Owned by the help page; edit freely. See README.md for the markup.
// Every HELP section needs an entry (a test checks), so don't delete keys.
// Numbers that the studio can change are {placeholders}, so the text stays true when settings change.
import type { HelpKey } from '../help/anchors'
import type { FiringStatus } from '../lib/types'

export interface Section {
  title: string
  body: string
}

export const intro = `How the studio's kilns are shared: finding a firing, getting your work in, and what to do at the kiln. Pick a topic, or jump to Questions.`

export interface Chapter {
  /** Used in links, e.g. /help#joining. Keep it short and lowercase. */
  id: string
  title: string
  /** Sections shown in this chapter, in order. Every section must be in exactly one chapter (a test checks). */
  sections: HelpKey[]
  /** Who it's for. KM and admin chapters start collapsed for everyone else. */
  audience?: 'km' | 'admin'
}

/** The order of the help page. Move lines to reorder it. */
export const chapters: Chapter[] = [
  { id: 'basics', title: 'Getting started', sections: ['start'] },
  { id: 'joining', title: 'Getting your work in', sections: ['request', 'share', 'approval', 'full'] },
  { id: 'proposing', title: 'Proposing a firing', sections: ['propose', 'private', 'kilnDays', 'waiting'] },
  { id: 'using-the-kiln', title: 'At the kiln', sections: ['kiln', 'unload'] },
  { id: 'messages', title: 'Messages', sections: ['notifications', 'dms'] },
  { id: 'questions', title: 'Questions', sections: ['faq'] },
  { id: 'reference', title: 'Statuses and terms', sections: ['statuses', 'glossary'] },
  { id: 'for-kiln-masters', title: 'For kiln masters', audience: 'km', sections: ['km', 'kmOwner', 'kmRequests', 'kmStart', 'kmFix', 'kmHold'] },
  { id: 'for-admins', title: 'For admins', audience: 'admin', sections: ['admin'] },
]

/** Extra "getting started" notes for each community, shown under the general ones. */
export const startByCommunity = {
  artlab: {
    title: 'If you\'re in ArtLab (Discord)',
    body: `- Sign in with **Discord**, using the account that's in the ArtLab server.
- Firing news is posted in the studio channel on Discord. Open a post's thread to follow its updates.
- Kiln masters are ArtLab members with the Kiln Master role. Their role is picked up from Discord, so if you've just been given it, sign out and back in.`,
  },
  bms: {
    title: 'If you\'re in BMS (Slack)',
    body: `- Sign in with **Slack**, using your BMS workspace account.
- Firing news is posted in the studio channel on Slack. Open a post's replies to follow its updates.
- Kiln masters hold the Kiln Master role in ArtLab. If you need something only a kiln master can do, ask one in the chat.`,
  },
} as const

export const sections: Record<HelpKey, Section> = {
  start: {
    title: 'Getting started',
    body: `KilnLab is where the studio plans its kiln firings. You can see what's firing, ask to put your work in, and say when you've unloaded.

- **Look.** The [Upcoming](/upcoming) page lists announced firings and how full they are. You don't need to sign in to look.
- **Sign in.** Use the same Discord or Slack account you use for the studio. You're signed in as a member automatically.
- **Let the bot DM you.** It sends you a direct message when something happens to your work, so make sure your chat app allows it. [How to check](/help#turn-on-dms).
- **Join a firing, or start one.** [Request space](/help#request-space) in a firing that's announced, or [propose a new one](/help#propose).`,
  },
  dms: {
    title: 'Not getting DMs?',
    body: `The bot can only message you if your chat app allows it. If you never get a message, check this first.

**On Discord (ArtLab)**

- Open the ArtLab server, tap the server name, then **Privacy Settings**.
- Switch on **Direct Messages** (it may be worded "Allow direct messages from server members").
- If you've blocked the bot, unblock it.

**On Slack (BMS)**

- Messages arrive from the KilnLab app, in its **Messages** tab under **Apps** in the sidebar.
- If you can't find it, search for "KilnLab", open it once and send it any message. That lets it write back to you.
- Make sure Slack isn't set to hide DMs from apps.

Messages come to you on {platform}, the account you signed in with. If a message still doesn't turn up, the [FAQ](/help#faq) has more.`,
  },
  request: {
    title: 'Request space',
    body: `Found a firing with room? Ask to join it.

- Open it from [Upcoming](/upcoming) and tap **Request space**.
- Say what you're firing, how much of the kiln you think it'll take (your [share](/help#share)), and the cone.
- A kiln master looks at it. You get a DM when they approve or decline, sometimes with a note.

You can ask while a firing is announced and still open. Requests close **{request_cutoff_hours} hours** before the start of its day, and a kiln master can close them sooner. You can have one live request per firing, and you can't request space in a firing you proposed, because you're already in it.

If the button isn't there, the [FAQ](/help#faq) lists the usual reasons.`,
  },
  share: {
    title: 'Share',
    body: `Your **share** is the part of the kiln your work takes up, as a percentage. A full kiln is 100%.

- Think in shelves: half the kiln is 50%, a single shelf out of four is about 25%.
- The meter on a firing shows approved shares added together. Waiting requests don't count yet.
- It's an honest guess. Kiln masters can see how the numbers add up, and they'll tell you if something doesn't fit.
- If your work and the firing don't match (the wrong cone, say), you'll see a warning when you send the request. A kiln master decides what to do about it.`,
  },
  approval: {
    title: 'Approval',
    body: `A kiln master decides on every request.

- **Approved.** Your share now counts in the firing, and you get a DM, sometimes with a note.
- **Declined.** You get a DM with their note, so you know why. You can ask again in another firing.
- **Still waiting.** Nothing's happened yet. Requests are decided by people, so give it a day. If the firing is soon, ask in chat.

If you change an approved request, it goes back to waiting and needs approving again. Once the kiln has started, no more changes are possible. If a request was never decided before the kiln started, it stays waiting, so check in with the kiln master.`,
  },
  propose: {
    title: 'Propose a firing',
    body: `Can't find a firing that suits your work? Propose one.

- Tap **Propose a firing** on the home page.
- Pick the kiln, then a **firing profile**: a ready-made recipe with the type, cone and times already filled in. Choose **Other** for something custom.
- Pick the day, describe your work, and say how much of the kiln it takes.

You need at least **{min_notice_hours} hours** of notice. Kiln masters can book sooner, so ask one if you're in a hurry.

A proposal is only a suggestion until a kiln master accepts it, and [it stays private until then](/help#private-proposals).`,
  },
  private: {
    title: 'Private proposals',
    body: `When you propose a firing, **only you and the kiln masters can see it**. Nobody else can request space, and it isn't posted in the channel or on Upcoming.

- Every kiln master gets a DM about it.
- When one **accepts**, they become its owner and the firing is announced. You get a DM.
- If one **declines**, you get a DM with their reason. You can propose again on another day.
- If nobody accepts or declines by the end of its day, it's **declined automatically**, and you get a DM. Propose early so someone has time to look.

A firing that's already full when it's accepted is booked but not announced, since it has no room for anyone.`,
  },
  kilnDays: {
    title: 'Kiln days',
    body: `A firing books **its day and the next day** on its kiln: it fires sometime that day and needs the next day to cool.

- Firings on one kiln must be at least two days apart.
- When you pick a day, the form shows booked days and blackout days, and won't let you choose a clash.
- **Blackout days** are days when a kiln can't be used (maintenance, a holiday). Nobody can book them, kiln masters included.
- Booked days apply to everyone, including kiln masters.`,
  },
  waiting: {
    title: 'Waiting for more work',
    body: `Sometimes a firing is too small to be worth running. A kiln master can put it **on hold** so it isn't cancelled, and it shows as "Waiting for more work".

If you propose a firing that **matches** one (same kiln, same firing type, same cone), your proposal **joins it** instead of starting a new one:

- The waiting firing moves to **the day you pick** and goes back on the schedule.
- Your work is added to it as approved, so you don't need to ask.
- Everyone already in it is told by DM, and so is its owner.

The form tells you when this will happen. Check the day suits you before you send it.`,
  },
  full: {
    title: 'Full firings',
    body: `A firing is **full** when approved shares add up to 100% or more.

- A full firing shows as **Full**, and nobody can request space.
- If a firing was already full when a kiln master accepted it, it's booked but never announced.
- If you really need in, ask the owner. They can change what's approved.
- Under-filled firings are fine. A kiln master gets a nudge when requests close with the kiln less than {underfilled_threshold_pct}% full, and decides whether to run it or hold it.`,
  },
  kiln: {
    title: 'Scanning the kiln code',
    body: `Each kiln has a QR code on it. Scan it and you land straight on that kiln's page, showing what's in it now.

- **Kiln masters** start the kiln there with **START FIRING**. Members can't start it.
- **Anyone** signed in can tell the app the firing has been unloaded.
- If the kiln has an owner, the page shows who's running it.

The day of a firing, the kiln master gets a reminder at {day_reminder_hour}:00 in the morning ({timezone} time). The firing happens sometime that day, not at a set hour.`,
  },
  unload: {
    title: 'Unloading',
    body: `When the work is out of the kiln, tap **Unloaded: ready for pickup**. Anyone signed in can do this.

- Everyone in that firing is DMed that their work is ready.
- **Early is fine.** The app estimates when a firing is cool, but it's a guess. If you open the kiln and it's ready, unload and tap the button. The confirmation screen reminds you it hasn't reached the estimate.
- You don't have to be the person who proposed it.
- Never unload a hot kiln. The estimate is only a guide, so check with your own hands and eyes.

If nobody taps it, the firing finishes by itself about **{auto_complete_hours} hours** after the last reminder. It's assumed to be unloaded, and nobody is messaged.`,
  },
  notifications: {
    title: 'Notifications',
    body: `Messages come in three kinds:

- **The firing card.** One message per firing in the studio channel, edited as things change instead of repeated. It appears once a kiln master accepts the firing.
- **A reply under the card.** Short updates, like "Firing started" or "Ready for pickup". Open the card's thread to see them.
- **A DM.** Sent only to the people it concerns.

**What you'll get as a member**

- A kiln master accepted or declined your proposal.
- Your request was approved or declined.
- A firing you're in was put on hold, moved or cancelled, or was rejoined by a new proposal.
- Your work is ready for pickup.

You won't get a message about something you did yourself. If DMs don't arrive, see [Not getting DMs?](/help#turn-on-dms) below.`,
  },
  glossary: {
    title: 'Glossary',
    body: `Words you'll see around the app.`,
  },
  statuses: {
    title: 'Statuses',
    body: `Every firing has a status, shown as a coloured label. This is what each one means.`,
  },
  faq: {
    title: 'Questions',
    body: `Short answers to the questions people ask most.`,
  },
  km: {
    title: 'Kiln masters',
    body: `Kiln masters keep the kilns running. What you can do that members can't:

- **Accept or decline** proposals. Every KM is told about new proposals.
- **Own a firing**, and decide the requests for it.
- **START** the kiln.
- **Fix** recorded times, **hold** or **release** firings, and **drop** or **take over** ownership.

Admins can do everything a kiln master can. The sections below go through the day-to-day.`,
  },
  kmOwner: {
    title: 'Owning a firing',
    body: `Tap **Accept & take this firing** on a proposal and it becomes **yours**. It's announced, and the proposer gets a DM. If it's already full it's booked without an announcement.

- **Only the owner is pinged for routine news:** new requests, the day-of reminder and the cooled notice. While a proposal is unaccepted, or a firing has no owner, **every kiln master** is pinged.
- Other kiln masters can still act on your firing, they just won't be messaged about it.
- **Decline** a proposal with a reason, which the proposer is sent. A proposal nobody answers is declined at the end of its day.
- **Drop this firing** before it starts if you can't run it. It stays scheduled and open for requests, but with no owner, and every kiln master is told. Any KM can **Take over** (including from someone else), and the old owner gets a DM.
- If you can't run it at all, tell the others, or drop it early enough for someone else to take it.`,
  },
  kmRequests: {
    title: 'Deciding requests',
    body: `You get a DM when someone asks for space in a firing you own. Open it, then:

- **Approve** to count the share in the firing. The requester is told, with your note if you add one.
- **Decline** with a note saying why. They're told too.
- Warnings (wrong cone, doesn't fit) are advice. You decide.
- Close requests early if you've got enough, or if the firing is going on hold.
- Requests close on their own **{request_cutoff_hours} hours** before the day. If the firing is less than {underfilled_threshold_pct}% full then, you get a nudge to run it or hold it.
- Decide before you START. A request left waiting isn't dealt with afterwards, and the requester doesn't hear.`,
  },
  kmStart: {
    title: 'Starting the kiln',
    body: `On the day you get a DM at {day_reminder_hour}:00 ({timezone} time), the "day-of reminder". Then:

- Load, then scan the kiln's QR (or open the kiln page) and tap **START FIRING**.
- The firing's status becomes **Firing**. The firing time and cooling time set the estimates for when it's done and cool.
- The status changes to **Cooling** on its own once the kiln should be off.
- When the cooling estimate passes, you get a DM: **Cooled, ready to unload**. The status stays on Cooling, but the card says it's ready.
- If the day ends without a START, you're DMed **{missed_start_grace_minutes} minutes** later. If that goes unanswered, after another **{escalation_grace_minutes} minutes** every kiln master and admin is told.
- The same two-step reminder applies if nobody has unloaded **{missed_unload_grace_minutes} minutes** after it was ready.
- If nobody marks it unloaded, it completes by itself **{auto_complete_hours} hours** after that last escalation, quietly.`,
  },
  kmFix: {
    title: 'Fixing recorded times',
    body: `Forgot to tap START, or tapped it late? You can correct it.

- On the firing page, change the recorded **start**, or a later step, to what really happened. You can go back up to 7 days, and not earlier than the step before it.
- Changing the start time recalculates when the firing ends and when it's cool.
- If that puts the ready time back into the future, the cooled notice and the reminders go out again at the new time.
- Fixing a time doesn't move the status backwards.`,
  },
  kmHold: {
    title: 'Hold and release',
    body: `If a firing is too small to run, **Put on hold** with a reason. Everyone in it is told, and it shows as [waiting for more work](/help#waiting-firings).

- A matching proposal will join it and bring it back automatically.
- **Release** puts it back on the schedule, on its day.
- You can also **reschedule** it to another day, or **cancel** it with a reason. Participants get a DM either way.
- On hold, a firing keeps its owner, but its days are still reserved on the kiln until it moves or is cancelled.`,
  },
  admin: {
    title: 'Admins',
    body: `Admins can do everything a kiln master can, plus the studio setup. Most of it lives on the **Admin** page.

- **Settings:** timezone, notice and request deadlines, reminder hour, grace times, how far ahead the public page looks, and the notification channels.
- **Firing profiles:** the presets for each kiln. Changing one doesn't change firings that already exist.
- **Blackouts:** days a kiln is unavailable.
- **Kilns:** add, rename or deactivate kilns, with their sizes.
- **QR codes:** printable codes for the wheel and each kiln.
- **Notification outbox:** every message the bot tried to send, and whether it worked.
- **Users:** who's a kiln master or admin, and a way to sign someone out.

There's a separate admin guide in the project's repository, with every setting explained.`,
  },
}

export const glossary: { term: string; definition: string }[] = [
  {
    term: 'Owner',
    definition: `The kiln master running a firing. Routine news goes to them; while nobody owns it, every kiln master is told.`,
  },
  {
    term: 'Announced',
    definition: `A firing that a kiln master has accepted and posted. Only announced firings show on [Upcoming](/upcoming) and accept requests. A firing that was already full is booked, but not announced.`,
  },
  {
    term: 'Share',
    definition: `How much of the kiln your work takes, as a percentage. See [Share](/help#share).`,
  },
  {
    term: 'Kiln days',
    definition: `The day a firing is on, plus the next day for cooling. See [Kiln days](/help#kiln-days).`,
  },
  {
    term: 'Waiting for more work',
    definition: `A small firing on hold. A matching proposal joins it and brings it back. See [Waiting for more work](/help#waiting-firings).`,
  },
  {
    term: 'Full',
    definition: `Approved shares add up to 100% or more. No more requests.`,
  },
  {
    term: 'Cooling',
    definition: `The kiln is off and cooling down. The label stays "Cooling" until someone unloads.`,
  },
  {
    term: 'Ready to unload',
    definition: `The estimated cooling time has passed. The status still says Cooling, but the firing is marked ready.`,
  },
  {
    term: 'Firing profile',
    definition: `A preset for a kiln with a type, cone and rough times. Pick **Other** to enter your own.`,
  },
  {
    term: 'Blackout',
    definition: `A day a kiln is unavailable. Nobody can book it.`,
  },
]

/** One line per status, shown beside the real status label. Order is the usual life of a firing. */
export const statusGuide: { status: FiringStatus; text: string }[] = [
  {
    status: 'proposed',
    text: `Suggested by someone and **waiting for a kiln master**. Private: only the proposer and kiln masters see it. Not on Upcoming, and nobody can request space yet.`,
  },
  {
    status: 'scheduled',
    text: `Accepted and booked for its day. If it's announced, it's on Upcoming and open for requests until they close. Not started yet.`,
  },
  {
    status: 'on_hold',
    text: `Paused, usually because it's small. Shown as **Waiting for more work**. A matching proposal joins it, or a kiln master releases or cancels it.`,
  },
  {
    status: 'firing',
    text: `The kiln has been started. Only kiln masters start it. Please leave the kiln alone.`,
  },
  {
    status: 'cooling',
    text: `The kiln is off. It stays cooling until someone unloads. When the estimated time has passed, the firing page says **ready to unload**.`,
  },
  {
    status: 'completed',
    text: `Unloaded. Work is ready for pickup. This also happens by itself if nobody records it, so it can mean "assumed unloaded".`,
  },
  {
    status: 'cancelled',
    text: `Called off by a kiln master, with a reason. Everyone in it was told.`,
  },
  {
    status: 'declined',
    text: `A proposal a kiln master turned down, or that nobody accepted by the end of its day. The proposer gets the reason by DM.`,
  },
]

export const faq: { q: string; a: string }[] = [
  {
    q: `Why isn't my firing on Upcoming?`,
    a: `A proposal is **private** until a kiln master accepts it, and Upcoming only shows announced firings. If one was already full when it was accepted, it's booked but not announced. Upcoming also only looks {public_page_days_ahead} days ahead. See [Private proposals](/help#private-proposals).`,
  },
  {
    q: `Why can't I request space in a firing?`,
    a: `There's no **Request space** button when:

- the firing is [full](/help#full-firings);
- requests have closed ({request_cutoff_hours} hours before its day), or a kiln master closed them;
- it isn't announced yet, or it's a proposal;
- it's your own firing, because you're already in it;
- you already have a request waiting or approved in it;
- it has already started, been cancelled or finished.`,
  },
  {
    q: `I didn't get a DM. What now?`,
    a: `Most likely DMs are off. See [Not getting DMs?](/help#turn-on-dms). Also check you're signed in with the account you use for the studio. You never get a message about your own actions. If it still doesn't work, tell an admin; they can see whether the bot tried to send it.`,
  },
  {
    q: `Can I unload early?`,
    a: `Yes. The cooling time is only an estimate, and anyone signed in can mark a firing unloaded at any time after it starts. The app warns you if it's before the estimate, so check the kiln yourself first.`,
  },
  {
    q: `Why was my proposal declined?`,
    a: `The reason is in the DM, and on the firing page. If you didn't get one, the end of its day passed and no kiln master picked it up, so it was declined automatically. Propose again earlier, or ask a kiln master first.`,
  },
  {
    q: `Who can start the kiln?`,
    a: `Only **kiln masters** (and admins). Everyone else can look, request, and unload. If you're at a firing that hasn't started, find a kiln master.`,
  },
  {
    q: `Why can't I pick that day for a firing?`,
    a: `Each firing books its day and the next. Another firing might be there, or the kiln may be blacked out. Members also need {min_notice_hours} hours' notice. See [Kiln days](/help#kiln-days).`,
  },
  {
    q: `My request is still waiting. What happens?`,
    a: `A kiln master has to approve or decline it, and they get a DM when you ask. Give them a day. If the firing is close, message them in chat. If the kiln starts first, the request stays unanswered, so ask.`,
  },
  {
    q: `Can I change or cancel my request?`,
    a: `You can edit it while the firing is still open. An approved request that you change goes back to waiting for approval. If you no longer need the space, withdraw it so the room frees up.`,
  },
  {
    q: `What does "Waiting for more work" mean?`,
    a: `The firing was too small to run, so a kiln master put it on hold. Propose the same kiln, firing type and cone and yours joins it. See [Waiting for more work](/help#waiting-firings).`,
  },
  {
    q: `The status says Cooling but the app says ready to unload. Which is it?`,
    a: `Both. The status stays on Cooling until someone unloads, and the "ready" note shows when the estimated time has passed.`,
  },
  {
    q: `Do I need to be signed in?`,
    a: `Not to look at Upcoming, the calendar or this page. You need to sign in to request space, propose, or unload.`,
  },
  {
    q: `Who do I ask if I'm stuck?`,
    a: `Ask a kiln master in the studio chat. For sign-in problems or the bot not responding, ask an admin.`,
  },
]
