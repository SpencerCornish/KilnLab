// Wording for /help. Owned by the help page; edit freely. See README.md for the markup.
// Every HELP section needs an entry (a test checks), so don't delete keys.
import type { HelpKey } from '../help/anchors'

export interface Section {
  title: string
  body: string
}

export const sections: Record<HelpKey, Section> = {
  start: { title: 'Getting started', body: 'TODO' },
  dms: { title: 'Turn on DMs', body: 'TODO' },
  request: { title: 'Request space', body: 'TODO' },
  share: { title: 'Share', body: 'TODO' },
  approval: { title: 'Approval', body: 'TODO' },
  propose: { title: 'Propose a firing', body: 'TODO' },
  private: { title: 'Private proposals', body: 'TODO' },
  kilnDays: { title: 'Kiln days', body: 'TODO' },
  waiting: { title: 'Waiting for more work', body: 'TODO' },
  full: { title: 'Full firings', body: 'TODO' },
  kiln: { title: 'At the kiln', body: 'TODO' },
  unload: { title: 'Unloading', body: 'TODO' },
  notifications: { title: 'Notifications', body: 'TODO' },
  glossary: { title: 'Glossary', body: 'TODO' },
  statuses: { title: 'Statuses', body: 'TODO' },
  faq: { title: 'FAQ', body: 'TODO' },
  tours: { title: 'Replay the tours', body: 'TODO' },
  km: { title: 'Kiln masters', body: 'TODO' },
  kmOwner: { title: 'Owning a firing', body: 'TODO' },
  kmRequests: { title: 'Deciding requests', body: 'TODO' },
  kmStart: { title: 'Starting the kiln', body: 'TODO' },
  kmFix: { title: 'Fixing recorded times', body: 'TODO' },
  kmHold: { title: 'Hold and release', body: 'TODO' },
  admin: { title: 'Admins', body: 'TODO' },
}

export const glossary: { term: string; definition: string }[] = []
export const faq: { q: string; a: string }[] = []
