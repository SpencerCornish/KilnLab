// Wording for /help. Edit freely; see README.md for the markup.
// Every HELP section needs an entry (a test checks), so don't delete keys.
// Numbers the studio can change are {placeholders}, so the text stays true when settings change.
//
// Keep it short. Each section shows only its title and `summary` until someone taps it, so the summary
// should answer the question on its own; the body is for the details.
import type { HelpKey } from '../help/anchors'
import type { FiringStatus } from '../lib/types'

export interface Section {
  title: string
  /** One line shown before the section is opened. */
  summary: string
  body: string
}

export const intro = `How the studio's kilns are shared. The short version is below; tap a topic for more.`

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
  { id: 'basics', title: 'The short version', sections: ['start'] },
  { id: 'joining', title: 'Getting your work in', sections: ['request', 'share', 'approval', 'full'] },
  { id: 'proposing', title: 'Proposing a firing', sections: ['propose', 'private', 'kilnDays', 'waiting'] },
  { id: 'using-the-kiln', title: 'At the kiln', sections: ['kiln', 'unload'] },
  { id: 'messages', title: 'Messages', sections: ['notifications', 'dms'] },
  { id: 'questions', title: 'Questions', sections: ['faq'] },
  { id: 'reference', title: 'Statuses and terms', sections: ['statuses', 'glossary'] },
  { id: 'for-kiln-masters', title: 'For kiln masters', audience: 'km', sections: ['km', 'kmOwner', 'kmRequests', 'kmStart', 'kmFix', 'kmHold'] },
  { id: 'for-admins', title: 'For admins', audience: 'admin', sections: ['admin'] },
]

/** One line for each community, shown under the short version. */
export const startByCommunity = {
  artlab: { title: 'ArtLab', body: `Sign in with **Discord**. Firing news is posted in the studio's Discord channel.` },
  bms: { title: 'BMS', body: `Sign in with **Slack**. Firing news is posted in the studio's Slack channel.` },
} as const

export const sections: Record<HelpKey, Section> = {
  start: {
    title: 'The short version',
    summary: '',
    body: `- **See what's firing** on [Upcoming](/upcoming). No sign-in needed.
- **Room in a firing?** Tap **Request space**. A kiln master approves it.
- **Nothing suitable?** **Propose a firing**. A kiln master accepts it.
- **At the kiln,** kiln masters start it. Anyone can mark it unloaded.
- **Watch your DMs.** The bot tells you what happens to your work. [Not getting them?](/help#turn-on-dms)`,
  },

  request: {
    title: 'Request space',
    summary: 'Open a firing, tap Request space, and a kiln master approves it.',
    body: `Say what you're firing, the cone, and roughly how much of the kiln it takes. You'll get a DM when it's decided.

Requests close **{request_cutoff_hours} hours** before the firing's day. You can have one request per firing, and none in a firing you proposed.`,
  },
  share: {
    title: 'Share',
    summary: 'How much of the kiln your work takes, as a percentage.',
    body: `Think in shelves: half the kiln is 50%, one shelf of four is about 25%. It's a guess, and kiln masters will tell you if it doesn't fit. Only approved shares count toward how full a firing is.`,
  },
  approval: {
    title: 'Approval',
    summary: 'A kiln master approves or declines each request, and you get a DM.',
    body: `Changing an approved request sends it back for approval. If a firing is soon and you've heard nothing, ask a kiln master in chat; requests aren't decided once the kiln starts.`,
  },
  full: {
    title: 'Full firings',
    summary: 'At 100% a firing takes no more requests.',
    body: `If you really need in, ask its kiln master. Otherwise, propose another day.`,
  },

  propose: {
    title: 'Propose a firing',
    summary: 'Pick a kiln, a firing profile and a day, at least {min_notice_hours} hours ahead.',
    body: `Tap **Propose a firing**, choose the kiln and a **firing profile** (a preset with the type, cone and times; pick **Other** for something custom), then the day and your work.

In a hurry? Kiln masters can book sooner.`,
  },
  private: {
    title: 'Who sees a proposal',
    summary: 'Only you and the kiln masters, until one accepts it.',
    body: `When a kiln master **accepts**, the firing is announced and others can join. If they **decline**, you get their reason. If nobody answers by the end of its day, it's declined automatically, so propose early.`,
  },
  kilnDays: {
    title: 'Kiln days',
    summary: 'A firing books its day and the next, to cool.',
    body: `So firings on one kiln are at least two days apart. **Blackout days** (maintenance, holidays) can't be booked at all. The form shows both and won't let you pick a clash.`,
  },
  waiting: {
    title: 'Waiting for more work',
    summary: 'A small firing on hold. Propose a matching one and you join it.',
    body: `"Matching" means the same kiln, firing type and cone. Instead of a new proposal, the waiting firing moves to **your** day with your work already in it. The form tells you when this will happen.`,
  },

  kiln: {
    title: 'Scanning the kiln code',
    summary: "Scan the QR on the kiln to see what's in it.",
    body: `Kiln masters start the kiln from there. Anyone signed in can mark it unloaded. Firings happen sometime on their day, not at a set hour.`,
  },
  unload: {
    title: 'Unloading',
    summary: 'Anyone can tap Unloaded: ready for pickup, even before the estimate.',
    body: `Everyone in the firing gets a DM that their work is ready. The cooling time is only an estimate, so **check the kiln yourself** and never unload it hot.`,
  },

  notifications: {
    title: 'What you\'ll hear',
    summary: 'A DM when your proposal or request is decided, the firing changes, or your work is ready.',
    body: `Each firing also gets one post in the studio channel, kept up to date, with short updates in its thread. You're never messaged about something you did yourself.`,
  },
  dms: {
    title: 'Not getting DMs?',
    summary: 'Your chat app has to allow messages from the bot.',
    body: `**Discord:** in the ArtLab server's **Privacy Settings**, turn on **Direct Messages**.

**Slack:** find **KilnLab** under **Apps** in the sidebar and open it once.

Still nothing? Ask an admin; they can see whether the bot tried.`,
  },

  faq: {
    title: 'Questions',
    summary: '',
    body: '',
  },

  statuses: {
    title: 'Statuses',
    summary: 'What each coloured label means, in the order a firing goes through them.',
    body: '',
  },
  glossary: {
    title: 'Terms',
    summary: 'Owner, announced, firing profile and a few more.',
    body: '',
  },

  km: {
    title: 'What kiln masters do',
    summary: 'Accept proposals, own firings, decide requests and start the kiln.',
    body: `Admins can do everything a kiln master can.`,
  },
  kmOwner: {
    title: 'Owning a firing',
    summary: 'Accept a proposal and it\'s yours: you get its messages.',
    body: `- **Accept & take** announces it and DMs the proposer. **Decline** needs a reason, which they're sent.
- Only the owner gets routine pings. With no owner, every kiln master does.
- **Drop** it before it starts if you can't run it; it stays open, and any kiln master can **Take over**.`,
  },
  kmRequests: {
    title: 'Deciding requests',
    summary: 'You get a DM per request. Approve or decline, with a note if you like.',
    body: `Warnings (wrong cone, may not fit) are advice. Requests close **{request_cutoff_hours} hours** before the day, and you're nudged if the firing is under {underfilled_threshold_pct}% full. Decide everything before you START.`,
  },
  kmStart: {
    title: 'Starting and after',
    summary: 'A reminder at {day_reminder_hour}:00, then START FIRING at the kiln. The rest is automatic.',
    body: `- Cooling starts on its own, and you get a DM when it should be cool.
- Not started by the end of the day? You're DMed {missed_start_grace_minutes} minutes later, and every kiln master and admin {escalation_grace_minutes} minutes after that.
- The same happens if nobody unloads within {missed_unload_grace_minutes} minutes of ready. After another {auto_complete_hours} hours it completes quietly.`,
  },
  kmFix: {
    title: 'Fixing recorded times',
    summary: 'Tapped START late? Correct it on the firing page.',
    body: `Up to 7 days back. A new start time recalculates the cool-down, and resends the reminders if needed.`,
  },
  kmHold: {
    title: 'Hold, release, reschedule, cancel',
    summary: 'Too small to run? Put it on hold instead of cancelling.',
    body: `Everyone in it is told. A matching proposal brings it back, or **Release** it yourself. Reschedule and cancel DM the participants too.`,
  },

  admin: {
    title: 'For admins',
    summary: '',
    body: `The **Admin** page has the go-live checklist, settings, kilns, firing profiles, blackout days, QR posters, the message log and users. The admin guide in the project repository explains every setting.`,
  },
}

/** Only terms without their own section above. */
export const glossary: { term: string; definition: string }[] = [
  { term: 'Owner', definition: `The kiln master running a firing.` },
  { term: 'Announced', definition: `Accepted and posted, so it's on Upcoming and takes requests.` },
  { term: 'Firing profile', definition: `A kiln preset with a type, cone and rough times.` },
  { term: 'Ready to unload', definition: `The cooling estimate has passed. The status still says Cooling.` },
  { term: 'Blackout', definition: `A day a kiln can't be booked.` },
]

/**
 * The life of a firing, drawn as a diagram in "Statuses". Main steps run top to bottom; a `branch` is a side exit
 * drawn under the step before it. One line each, shown beside the real status label.
 */
export const statusGuide: { status: FiringStatus; text: string; branch?: boolean }[] = [
  { status: 'proposed', text: `Waiting for a kiln master. Only the proposer and kiln masters see it.` },
  { status: 'declined', text: `Not accepted, with a reason.`, branch: true },
  { status: 'scheduled', text: `Accepted and booked.` },
  { status: 'on_hold', text: `Too small to run yet; a matching proposal brings it back.`, branch: true },
  { status: 'cancelled', text: `Called off by a kiln master.`, branch: true },
  { status: 'firing', text: `The kiln is on. Leave it alone.` },
  { status: 'cooling', text: `The kiln is off and cooling.` },
  { status: 'completed', text: `Unloaded and ready for pickup.` },
]

/** Labels for the small diagrams on the help page. Keep each label to a few words. */
export const diagrams = {
  /** Request space: steps left to right. */
  request: [
    { title: 'You ask', note: 'Request space' },
    { title: 'A kiln master decides', note: 'usually within a day' },
    { title: 'You get a DM', note: 'approved or declined' },
  ],
  /** Who sees a proposal. */
  privacy: [
    { title: 'Proposed', note: 'you and the kiln masters' },
    { title: 'Accepted', note: 'announced to everyone' },
  ],
  /** Waiting for more work: two firings become one. */
  waiting: [
    { title: 'Waiting firing', note: 'cone 10 glaze, old day' },
    { title: 'Your proposal', note: 'cone 10 glaze, Friday' },
    { title: 'Back on', note: 'Friday, your work in' },
  ],
  /** Kiln days: a four-day strip. */
  kilnDays: {
    days: ['Mon', 'Tue', 'Wed', 'Thu'],
    fire: 'Fires',
    cool: 'Cools',
    next: 'Next firing can go here',
    blackout: 'Blackout',
  },
  /** Share: a kiln with four shelves, one of them yours. */
  share: {
    yours: 'Your work',
    caption: `One shelf of four is about **25%**. Two shelves, about **50%**.`,
  },
  /** For kiln masters: the firing day, top to bottom. */
  kmDay: [
    { when: '{day_reminder_hour}:00', what: 'Reminder DM' },
    { when: 'You', what: 'START FIRING at the kiln' },
    { when: 'Auto', what: 'Cooling starts' },
    { when: 'Auto', what: 'DM: cooled, ready to unload' },
    { when: 'Anyone', what: 'Unloaded: ready for pickup' },
  ],
}

export const faq: { q: string; a: string }[] = [
  {
    q: `Why isn't my firing on Upcoming?`,
    a: `It's still a proposal, and those are [private](/help#private-proposals) until a kiln master accepts. Upcoming also only looks {public_page_days_ahead} days ahead.`,
  },
  {
    q: `Why can't I request space?`,
    a: `The firing is full, requests have closed, it's not accepted yet, it's your own, or you already asked. The firing page says which.`,
  },
  {
    q: `I didn't get a DM.`,
    a: `See [Not getting DMs?](/help#turn-on-dms)`,
  },
  {
    q: `Can I unload early?`,
    a: `Yes, if the kiln is actually cool. The time is only an estimate.`,
  },
  {
    q: `Why can't I pick that day?`,
    a: `It's booked, blacked out, or less than {min_notice_hours} hours away. See [Kiln days](/help#kiln-days).`,
  },
  {
    q: `Can I change or cancel my request?`,
    a: `Yes, until requests close. Changing an approved one sends it back for approval.`,
  },
  {
    q: `Do I need to sign in?`,
    a: `Only to request space, propose or unload.`,
  },
  {
    q: `Who do I ask if I'm stuck?`,
    a: `A kiln master in the studio chat, or an admin for sign-in trouble.`,
  },
]
