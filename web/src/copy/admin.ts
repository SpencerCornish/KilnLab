// Wording for the admin go-live checklist and the printed QR posters.
export const CHECKLIST_IDS = ['channels', 'bots', 'baseUrl', 'profiles', 'dimensions', 'timezone', 'qr'] as const
export type ChecklistId = (typeof CHECKLIST_IDS)[number]

export const checklist: Record<ChecklistId, { label: string; fix: string }> = {
  channels: { label: 'TODO', fix: 'TODO' },
  bots: { label: 'TODO', fix: 'TODO' },
  baseUrl: { label: 'TODO', fix: 'TODO' },
  profiles: { label: 'TODO', fix: 'TODO' },
  dimensions: { label: 'TODO', fix: 'TODO' },
  timezone: { label: 'TODO', fix: 'TODO' },
  qr: { label: 'TODO', fix: 'TODO' },
}

export const posters: Record<'wheel' | 'kiln', { title: string; steps: string[] }> = {
  wheel: { title: 'TODO', steps: [] },
  kiln: { title: 'TODO', steps: [] },
}
