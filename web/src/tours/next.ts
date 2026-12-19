import type { Me } from '../lib/types'
import { isKilnMaster } from './definitions'
import type { TourKey } from './keys'

/**
 * The one tour (if any) to show on this page. Kiln masters and admins get km-v1 before member-v1.
 * Nothing on the public pages, and nothing when signed out.
 */
export function nextTour(me: Pick<Me, 'roles'> | null, toursSeen: readonly string[], route: string): TourKey | null {
  if (!me) return null
  const path = route.split(/[?#]/)[0]!.replace(/\/+$/, '') || '/'
  const todo = (k: TourKey) => !toursSeen.includes(k)

  if (path === '/') {
    if (isKilnMaster(me) && todo('km-v1')) return 'km-v1'
    if (todo('member-v1')) return 'member-v1'
    return null
  }
  if (path === '/firings/new') return todo('propose-v1') ? 'propose-v1' : null
  if (/^\/kiln\/\d+$/.test(path)) return todo('kiln-v1') ? 'kiln-v1' : null
  return null
}

/** Where to take someone to replay a tour (kiln-v1 needs a real firing, so it replays in place). */
export const TOUR_ROUTE: Partial<Record<TourKey, string>> = {
  'member-v1': '/',
  'km-v1': '/',
  'propose-v1': '/firings/new',
}
