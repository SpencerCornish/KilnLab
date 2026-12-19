// Section ids on /help. Copy links to them as [text](/help#anchor); see copy/README.md.
export const HELP = {
  start: 'getting-started',
  dms: 'turn-on-dms',
  request: 'request-space',
  share: 'share',
  approval: 'approval',
  propose: 'propose',
  private: 'private-proposals',
  kilnDays: 'kiln-days',
  waiting: 'waiting-firings',
  full: 'full-firings',
  kiln: 'at-the-kiln',
  unload: 'unloading',
  notifications: 'notifications',
  glossary: 'glossary',
  statuses: 'statuses',
  faq: 'faq',
  tours: 'tours',
  km: 'kiln-masters',
  kmOwner: 'owning-a-firing',
  kmRequests: 'deciding-requests',
  kmStart: 'starting',
  kmFix: 'fixing-times',
  kmHold: 'hold-and-release',
  admin: 'admins',
} as const

export type HelpKey = keyof typeof HELP

export const helpLink = (k: HelpKey) => `/help#${HELP[k]}`
