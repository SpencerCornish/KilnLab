// Wording for "What's this?" links, explanations for missing buttons and empty states, and the /upcoming
// "How it works" steps. See README.md for the markup. Keys are what the code looks up, so change the text, not the key.
// Numbers the studio can change are {placeholders}. Each `help` names a /help section (src/help/anchors.ts).
import type { HelpKey } from '../help/anchors'

/** A small "What's this?" link beside something that needs a word of explanation. */
export interface HelpLinkCopy {
  /** Visible link text. */
  more: string
  /** Read out by screen readers instead of the visible text, so each link says what it's about. */
  about: string
  /** The /help section it opens. */
  help: HelpKey
}

export type LinkKey =
  | 'status'
  | 'share'
  | 'booked'
  | 'waitingNote'
  | 'blackout'
  | 'full'
  | 'kmDrop'
  | 'kmHold'
  | 'kmTakeOver'

export const links: Record<LinkKey, HelpLinkCopy> = {
  status: { more: `What's this?`, about: 'What the firing statuses mean', help: 'statuses' },
  share: { more: `What's this?`, about: 'How much of the kiln should I request?', help: 'share' },
  booked: { more: `What's this?`, about: 'Why are full days booked on the kiln?', help: 'kilnDays' },
  waitingNote: { more: `What's this?`, about: 'What a firing waiting for more work means', help: 'waiting' },
  blackout: { more: `What's this?`, about: 'What unavailable days are', help: 'kilnDays' },
  full: { more: `What's this?`, about: 'Why is a firing marked as full?', help: 'full' },
  kmDrop: { more: `What's this?`, about: 'What happens when a firing is dropped', help: 'kmOwner' },
  kmHold: { more: `What's this?`, about: 'What happens when a firing is put on hold', help: 'kmHold' },
  kmTakeOver: { more: `What's this?`, about: 'What happens when I take over a firing', help: 'kmOwner' },
}

/** An explanation shown where a button or list is missing, or a page is empty. */
export interface ExplainCopy {
  text: string
  /** Link label, shown when `help` is set. */
  more?: string
  help?: HelpKey
}

export type ExplainKey =
  | 'requestOwn'
  | 'requestProposed'
  | 'requestFull'
  | 'requestClosedByKm'
  | 'requestCutoff'
  | 'requestStarted'
  | 'kilnNoActive'
  | 'kilnOnHoldMember'
  | 'kilnOnHoldKm'
  | 'kilnScheduledMember'
  | 'proposePrivate'

export const explain: Record<ExplainKey, ExplainCopy> = {
  requestOwn: {
    text: `This is your firing, so your work is already in it.`,
    more: 'How requests work',
    help: 'request',
  },
  requestProposed: {
    text: `Requests will open once a kiln master approves this firing.`,
    more: 'How proposals work',
    help: 'propose',
  },
  requestFull: {
    text: `This firing is already full, so it isn't taking requests. Propose another day instead.`,
    more: 'About full firings',
    help: 'full',
  },
  requestClosedByKm: {
    text: `A kiln master closed requests, usually because there's enough in it already. Ask them if you think there's room.`,
    more: 'How requests work',
    help: 'request',
  },
  requestCutoff: {
    text: `Requests are closed {request_cutoff_hours} hours before the firing day so the kiln master can plan the load. Propose another firing.`,
    more: 'How requests work',
    help: 'request',
  },
  requestStarted: {
    text: `This firing has already started.`,
    more: 'About statuses',
    help: 'statuses',
  },
  kilnNoActive: {
    text: `Nothing is loading, running, or scheduled to start within a day. Firings will show up here from the day before until they're unloaded.`,
    more: 'What happens at the kiln',
    help: 'kiln',
  },
  kilnOnHoldMember: {
    text: `This firing is on hold, because it was too small to run. It won't start until a kiln master puts it back on the schedule.`,
    more: 'About waiting firings',
    help: 'waiting',
  },
  kilnOnHoldKm: {
    text: `This firing is on hold. To put it back on the schedule, open the firing and tap Release hold.`,
    more: 'Hold and release',
    help: 'kmHold',
  },
  proposePrivate: {
    text: `Only you and the kiln masters see a proposal until it is approved.`,
    more: 'How proposals work',
    help: 'private',
  },
  kilnScheduledMember: {
    text: `Only kiln masters are allowed to start the kiln. Once it's going, anyone with work in the firing can mark it unloaded.`,
    more: 'Unloading',
    help: 'unload',
  },
}

/** Tapped on the on-hold explanation for kiln masters. */
export const openFiringLabel = 'Open the firing'

export const howItWorksTitle = 'How it works'

export const howItWorks: { title: string; body: string }[] = [
  { title: 'Check the schedule', body: `See what's firing and how full each firing is.` },
  {
    title: 'Request a firing',
    body: `Request space in a firing that has room, or propose a new one. Requests close {request_cutoff_hours} hours before the firing is scheduled.`,
  },
  {
    title: 'Pick up',
    body: `You'll get a direct message when your work is unloaded and ready for pickup!`,
  },
]
