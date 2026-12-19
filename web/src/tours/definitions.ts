// Tour structure only: which steps exist, what each one outlines, and who sees it.
// Titles and text live in copy/tours.ts (keyed by the same ids).
import type { Me } from '../lib/types'
import { TOUR_STEPS, type TourKey, type TourTarget } from './keys'

export type StepFor = 'all' | 'km'

export interface StepDef {
  id: string
  /** The data-tour element to outline. Without one (or if it isn't on screen) the card is shown centred. */
  target?: TourTarget
  for: StepFor
}

const STEP_DEFS: { [K in TourKey]: Record<(typeof TOUR_STEPS)[K][number], { target?: TourTarget; for: StepFor }> } = {
  'member-v1': {
    firings: { target: 'home-firings', for: 'all' },
    propose: { target: 'home-propose', for: 'all' },
    request: { for: 'all' },
    dms: { for: 'all' },
    kiln: { for: 'all' },
  },
  'km-v1': {
    waiting: { target: 'home-waiting', for: 'km' },
    accept: { for: 'km' },
    requests: { for: 'km' },
    ownership: { for: 'km' },
    start: { for: 'km' },
  },
  'propose-v1': {
    kiln: { target: 'propose-kiln', for: 'all' },
    day: { target: 'propose-day', for: 'all' },
    private: { for: 'all' },
  },
  'kiln-v1': {
    actions: { target: 'kiln-actions', for: 'all' },
  },
}

export const isKilnMaster = (me: Pick<Me, 'roles'>): boolean => me.roles.kiln_master || me.roles.admin

/** The steps of a tour that apply to this user, in order. */
export function stepsFor(key: TourKey, me: Pick<Me, 'roles'>): StepDef[] {
  const defs = STEP_DEFS[key] as Record<string, { target?: TourTarget; for: StepFor }>
  return TOUR_STEPS[key]
    .map((id) => ({ id, ...defs[id]! }))
    .filter((s) => s.for === 'all' || isKilnMaster(me))
}

/** propose-v1 shows as hint cards inside the form instead of pinned to the screen. */
export const INLINE_TOURS: readonly TourKey[] = ['propose-v1']
