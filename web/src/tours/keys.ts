// Tour keys, step ids and highlight targets. Titles and text live in copy/tours.ts.
// Bump the suffix (member-v1 -> member-v2) to show a tour again to everyone.
export const TOUR_STEPS = {
  'member-v1': ['firings', 'propose', 'request', 'dms', 'kiln'],
  'km-v1': ['waiting', 'accept', 'requests', 'ownership', 'start'],
  'propose-v1': ['kiln', 'day', 'private'],
  'kiln-v1': ['actions'],
} as const

export type TourKey = keyof typeof TOUR_STEPS
export const TOUR_KEYS = Object.keys(TOUR_STEPS) as TourKey[]
export const TOUR_KEY_PATTERN = /^[a-z0-9-]{1,40}$/

// Put data-tour="<value>" on the element a step should outline. Only the tours package adds these.
export const TOUR_TARGETS = [
  'home-firings',
  'home-propose',
  'home-waiting',
  'firing-actions',
  'firing-requests',
  'firing-accept',
  'kiln-actions',
  'propose-kiln',
  'propose-day',
  'propose-waiting',
] as const
export type TourTarget = (typeof TOUR_TARGETS)[number]
