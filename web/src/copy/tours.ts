// Wording for the tours: one title and body per step. Step ids come from tours/keys.ts.
import { TOUR_STEPS, type TourKey } from '../tours/keys'

export interface Step {
  title: string
  body: string
}
type StepsOf<K extends TourKey> = Record<(typeof TOUR_STEPS)[K][number], Step>
export type TourCopy = { [K in TourKey]: { title: string; steps: StepsOf<K> } }

const todo: Step = { title: 'TODO', body: 'TODO' }

export const tours: TourCopy = {
  'member-v1': {
    title: 'Welcome to KilnLab',
    steps: { firings: todo, propose: todo, request: todo, dms: todo, kiln: todo },
  },
  'km-v1': {
    title: 'Kiln master basics',
    steps: { waiting: todo, accept: todo, requests: todo, ownership: todo, start: todo },
  },
  'propose-v1': {
    title: 'Proposing a firing',
    steps: { kiln: todo, day: todo, private: todo },
  },
  'kiln-v1': {
    title: 'At the kiln',
    steps: { actions: todo },
  },
}
