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

export const intro = `All about the Makerspace/ArtLab kiln firing system and workflow!`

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
  { id: 'joining', title: 'Adding your work to firings', sections: ['request', 'share', 'approval', 'full'] },
  { id: 'proposing', title: 'Proposing a new firing', sections: ['propose', 'private', 'kilnDays', 'waiting'] },
  { id: 'using-the-kiln', title: 'At the kiln', sections: ['kiln', 'unload'] },
  { id: 'messages', title: 'Messages', sections: ['notifications', 'dms'] },
  { id: 'questions', title: 'Questions', sections: ['faq'] },
  { id: 'reference', title: 'Statuses and terms', sections: ['statuses', 'glossary'] },
  { id: 'for-kiln-masters', title: 'For kiln masters', audience: 'km', sections: ['km', 'kmOwner', 'kmRequests', 'kmStart', 'kmFix', 'kmHold'] },
  { id: 'for-admins', title: 'For admins', audience: 'admin', sections: ['admin'] },
]

/** One line for each community, shown under the short version. */
export const startByCommunity = {
  artlab: { title: 'ArtLab', body: `Sign in with **Discord**. Firing updates are posted in the studio's Discord channel.` },
  bms: { title: 'BMS', body: `Sign in with **Slack**. Firing updates are posted in the #kiln Slack channel.` },
} as const

export const sections: Record<HelpKey, Section> = {
  start: {
    title: 'The short version',
    summary: '',
    body: `- **See what's firing** on [Upcoming](/upcoming).
- **Want to join a firing?** Tap **Request space**.
- **No existing firings?** **Propose a firing**.
- **At the kiln,** kiln masters start firings. Anyone with work in the firing can mark it as unloaded.
- **Watch your DMs.** The bot will send you updates. [Not getting them?](/help#turn-on-dms)`,
  },

  request: {
    title: 'Request space',
    summary: 'Open an existing firing, tap Request space, and a kiln master approves it.',
    body: `Say what you're firing, the cone, and roughly how much space in the kiln it will take. You'll get a DM when it's approved by a kiln master.

Requests close **{request_cutoff_hours} hours** before the firing's day to allow for others to join the firing.`,
  },
  share: {
    title: 'Share',
    summary: 'How much space in the kiln your work takes, as a rough percentage.',
    body: `Think in shelves: one shelf is about 25%. It's a guess, and we will tell you if it doesn't fit.`,
  },
  approval: {
    title: 'Approval',
    summary: 'A kiln master approves or declines each request.',
    body: `Changing an already-approved request sends it back for approval. If a firing is soon and you've heard nothing, ask a kiln master in chat.`,
  },
  full: {
    title: 'Full firings',
    summary: 'At 100% a firing is full, of course.',
    body: `If you really need in, ask a kiln master and they might be able to sneak your work in. Otherwise, propose another day.`,
  },

  propose: {
    title: 'Propose a firing',
    summary: 'Pick a kiln, a firing profile and a day, at least {min_notice_hours} hours ahead.',
    body: `Tap **Propose a firing**, choose the kiln and a **firing profile** (most common firings have a preset; pick **Other** for something custom), then choose the day and describe your work.`,
  },
  private: {
    title: 'Who sees a proposal',
    summary: 'Only you and the kiln masters, until it is approved.',
    body: `When a kiln master **accepts**, the firing is announced and others can join. If they **decline**, you will be notified with their reasoning.`,
  },
  kilnDays: {
    title: 'Kiln days',
    summary: 'A firing blocks its day, plus the day after to cool and unload.',
    body: `Firings on one kiln are at least two days apart to allow for cooling and unloading. **Blackout days** (maintenance, events) can't be booked.`,
  },
  waiting: {
    title: 'Waiting for more work',
    summary: 'A small firing on hold.',
    body: `Sometimes firings contain too little work to justify running. In this case, the firing will wait for more work, and automatically merge with the next matching firing.`,
  },

  kiln: {
    title: 'Scanning the kiln QR code',
    summary: "Scan the QR code next to the kiln to access the kiln's actions.",
    body: `Kiln masters can start the kiln, and anyone with work in the firing can use it to mark it unloaded.`,
  },
  unload: {
    title: 'Unloading',
    summary: 'Anyone with work in the firing can mark it as unloaded, even before the estimate.',
    body: `Everyone in the firing gets a DM that their work is ready when this happens. The cooling times are only estimates, so **check the kiln yourself** and never unload it hot.`,
  },

  notifications: {
    title: 'Notifications you will receive',
    summary: 'A DM when your proposal or request is decided, when the firing changes, or when it\'s complete and your work is ready.',
    body: `Each firing also gets one post in the studio channel.`,
  },
  dms: {
    title: 'Not getting DMs?',
    summary: 'Your chat app has to allow messages from the bot.',
    body: `**Discord:** in the ArtLab server's **Privacy Settings**, turn on **Direct Messages**.

**Slack:** find **KilnLab** under **Apps** in the sidebar and open it once.

Still nothing? Ask an admin for help.`,
  },

  faq: {
    title: 'Questions',
    summary: '',
    body: '',
  },

  statuses: {
    title: 'Statuses',
    summary: 'What each firing status means, in order.',
    body: '',
  },
  glossary: {
    title: 'Terms',
    summary: 'Owner, announced, firing profiles, etc.',
    body: '',
  },

  km: {
    title: 'What kiln masters do',
    summary: 'Accept proposals, manage firings, decide requests and start the kiln.',
    body: ``,
  },
  kmOwner: {
    title: 'Owning a firing',
    summary: 'When a kiln master accepts a proposal, they are responsible for managing that firing.',
    body: `- **Accept & take** announces it and DMs the proposer. **Decline** needs a reason, which they're sent.
- **Drop** it before it starts if you can't run it. The firing stays open and every kiln master is told automatically, but make sure one of them will **Take over**.`,
  },
  kmRequests: {
    title: 'Deciding requests',
    summary: 'Kiln masters get a DM for each request.',
    body: `Warnings (wrong cone, may not fit) are advice, and may be incorrect. Requests close **{request_cutoff_hours} hours** before the day, and you're nudged if the firing is under {underfilled_threshold_pct}% full.

To work someone in, even after requests close or once the kiln is going, tap **Add someone** under Who's in. Their work goes in already approved, they get a DM, and from then on they hear about changes like everyone else in the firing.`,
  },
  kmStart: {
    title: 'Starting and after',
    summary: 'You\'ll get a reminder at {day_reminder_hour}:00.',
    body: `- The cooling phase starts on its own, and you get a DM when it should be cool, roughly.
- Not started by the end of the day? You're DMed {missed_start_grace_minutes} minutes later as a reminder to start the kiln ASAP, and every kiln master and admin gets notified {escalation_grace_minutes} minutes after that.
- The same happens if nobody unloads within {missed_unload_grace_minutes} minutes of ready. After another {auto_complete_hours} hours it will auto-complete.`,
  },
  kmFix: {
    title: 'Fixing recorded times',
    summary: 'Forgot to tap START? Correct it on the firing page.',
    body: `Times can be corrected for up to 7 days. A new start time recalculates the cool-down, and resends reminders if needed.`,
  },
  kmHold: {
    title: 'Hold, release, reschedule, cancel',
    summary: 'Too small to run? Put it on hold instead of cancelling.',
    body: `A matching proposal can merge into a held firing to meet the threshold for a firing. Rescheduling and cancelling will DM the participants.`,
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
  { term: 'Announced', definition: `An accepted firing, posted in the channel and visible on Upcoming. It takes requests from others unless it was already full when accepted.` },
  { term: 'Firing profile', definition: `A kiln preset with a type, cone and rough times.` },
  { term: 'Ready to unload', definition: `The kiln is probably cool by now and ready to unload.` },
  { term: 'Blackout', definition: `A day a kiln can't be booked, due to maintenance, special events, etc.` },
]

/**
 * The life of a firing, drawn as a diagram in "Statuses". Main steps run top to bottom; a `branch` is a side exit
 * drawn under the step before it. One line each, shown beside the real status label.
 */
export const statusGuide: { status: FiringStatus; text: string; branch?: boolean }[] = [
  { status: 'proposed', text: `Waiting for review.` },
  { status: 'declined', text: `Not accepted, with a reason.`, branch: true },
  { status: 'scheduled', text: `Accepted, booked and announced.` },
  { status: 'on_hold', text: `Too small to run yet. A matching proposal joins it and puts it back on the schedule.`, branch: true },
  { status: 'cancelled', text: `Called off by a kiln master.`, branch: true },
  { status: 'firing', text: `The kiln is on and firing pottery.` },
  { status: 'cooling', text: `The kiln is cooling down.` },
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
    { title: 'Merged firing', note: 'Friday, your work included' },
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
    caption: `One full shelf is about **25%**. Two shelves, about **50%**.`,
  },
  /** For kiln masters: the firing day, top to bottom. */
  kmDay: [
    { when: '{day_reminder_hour}:00', what: 'Reminder DM' },
    { when: 'You', what: 'START FIRING at the kiln' },
    { when: 'Auto', what: 'Cooling starts' },
    { when: 'Auto', what: 'DM: cooled, ready to unload' },
    { when: 'Members', what: 'Unloaded: ready for pickup' },
  ],
}

export const faq: { q: string; a: string }[] = [
  {
    q: `Why isn't my firing on Upcoming?`,
    a: `It's still a proposal, and those are [private](/help#private-proposals) until a kiln master approves the firing. Upcoming also only looks {public_page_days_ahead} days ahead.`,
  },
  {
    q: `I didn't get a DM.`,
    a: `See [Not getting DMs?](/help#turn-on-dms)`,
  },
  {
    q: `Can I unload early?`,
    a: `Yes, if the kiln is actually cool. The time is only an estimate, so please be careful!`,
  },
  {
    q: `Why can't I pick a certain day?`,
    a: `It's booked, blacked out, or less than {min_notice_hours} hours away. See [Kiln days](/help#kiln-days).`,
  },
  {
    q: `Can I change or cancel my request?`,
    a: `Yes, until requests close. Changing an approved request sends it back for approval.`,
  },
  {
    q: `Who do I ask if I'm stuck?`,
    a: `A kiln master in the studio chat, or Spencer for sign-in trouble or anything else.`,
  },
]
