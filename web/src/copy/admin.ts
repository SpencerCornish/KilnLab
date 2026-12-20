// Wording for the admin go-live checklist and the printed QR posters.
export const CHECKLIST_IDS = ['channels', 'bots', 'baseUrl', 'profiles', 'dimensions', 'timezone', 'qr'] as const
export type ChecklistId = (typeof CHECKLIST_IDS)[number]

export const checklistHeading = {
  title: 'Go-live checklist',
  done: 'All set. Ready for the studio!',
  progress: 'of',
  fixLink: 'Fix it',
}

export const checklist: Record<ChecklistId, { label: string; fix: string }> = {
  channels: {
    label: 'Announcement channel is set',
    fix: 'Add a channel ID in the studio settings for a platform whose bot is connected (Discord or Slack), so firings get announced.',
  },
  bots: {
    label: 'A chat bot is connected',
    fix: 'Add a Discord or Slack bot token to the server settings. Without one, nobody gets messages.',
  },
  baseUrl: {
    label: 'Links point to the real website',
    fix: 'Set APP_BASE_URL to your https address. Phones can’t open localhost links.',
  },
  profiles: {
    label: 'Every kiln has a firing profile',
    fix: 'Add at least one active profile for each active kiln.',
  },
  dimensions: {
    label: 'Kiln sizes are filled in',
    fix: 'Enter the inside width, depth and height of each active kiln.',
  },
  timezone: {
    label: 'Studio timezone is set',
    fix: 'Pick your timezone so times and reminders land on the right day.',
  },
  qr: {
    label: 'QR posters are printed and posted',
    fix: 'Print the posters and put them up by the wheel and the kilns. Tick this when done.',
  },
}

export const posters: Record<
  'wheel' | 'kiln',
  { title: string; tagline: string; steps: string[] }
> = {
  wheel: {
    title: 'Kiln firings',
    tagline: 'See what’s firing · Request space · Propose a new firing',
    steps: [
      'Scan the code with your phone camera.',
      'Sign in with Discord or Slack.',
      'Pick a firing and request space, or propose your own.',
    ],
  },
  kiln: {
    title: 'Kiln check-in',
    tagline: 'Kiln masters: START FIRING · Your work inside: Mark as unloaded when complete',
    steps: [
      'Scan the code with your phone camera.',
      'Kiln masters: tap START FIRING once the kiln is on.',
      'Work in this firing? Tap Unloaded when you’ve emptied a cool kiln.',
    ],
  },
}

export const posterFooter = {
  stuck: 'Stuck? Help and how it works:',
  steps: 'Steps',
}
