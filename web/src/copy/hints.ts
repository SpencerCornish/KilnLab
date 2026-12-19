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
  share: { more: `What's this?`, about: 'How much of the kiln to ask for', help: 'share' },
  booked: { more: `What's this?`, about: 'Why days are booked on the kiln', help: 'kilnDays' },
  waitingNote: { more: `What's this?`, about: 'What a firing waiting for more work is', help: 'waiting' },
  blackout: { more: `What's this?`, about: 'What unavailable days are', help: 'kilnDays' },
  full: { more: `What's this?`, about: 'Why a firing is full', help: 'full' },
  kmDrop: { more: `What's this?`, about: 'What dropping a firing does', help: 'kmOwner' },
  kmHold: { more: `What's this?`, about: 'What putting a firing on hold does', help: 'kmHold' },
  kmTakeOver: { more: `What's this?`, about: 'What taking over a firing does', help: 'kmOwner' },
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
    text: `Requests open once a kiln master accepts this firing.`,
    more: 'How proposals work',
    help: 'propose',
  },
  requestFull: {
    text: `It was full when it was accepted, so it isn't taking requests. Propose another day instead.`,
    more: 'About full firings',
    help: 'full',
  },
  requestClosedByKm: {
    text: `A kiln master closed requests, usually because there's enough in it already. Ask them if you think there's room.`,
    more: 'How requests work',
    help: 'request',
  },
  requestCutoff: {
    text: `Requests closed {request_cutoff_hours} hours before the firing day so the kiln master can plan the load. You can still propose another firing.`,
    more: 'How requests work',
    help: 'request',
  },
  requestStarted: {
    text: `This firing has already started, so it can't take more work.`,
    more: 'About statuses',
    help: 'statuses',
  },
  kilnNoActive: {
    text: `Nothing is loading or running, and nothing scheduled starts within a day. Firings show up here from the day before until they're unloaded.`,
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
    text: `Only you and the kiln masters see a proposal until one accepts it. Then it's announced and others can ask to join.`,
    more: 'How proposals work',
    help: 'private',
  },
  kilnScheduledMember: {
    text: `Only kiln masters start the kiln. Once it's going, you can unload it here when it's cool.`,
    more: 'Unloading',
    help: 'unload',
  },
}

/** Tapped on the on-hold explanation for kiln masters. */
export const openFiringLabel = 'Open the firing'

export const howItWorksTitle = 'How it works'

export const howItWorks: { title: string; body: string }[] = [
  { title: 'Look', body: `See what's firing and how full each firing is. You don't need to sign in to look.` },
  {
    title: 'Ask',
    body: `Request space in a firing that has room, or propose a new one. Requests close {request_cutoff_hours} hours before the day.`,
  },
  {
    title: 'Pick up',
    body: `You get a direct message when a kiln master decides. When the firing is cool, anyone at the kiln can tap **Unloaded** to tell everyone their work is ready.`,
  },
]
