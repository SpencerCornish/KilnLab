import type { ExplainKey } from '../copy/hints'
import type { FiringDetail } from './types'

/**
 * Why a signed-in user has no "Request space" button on this firing, mirroring the server's `can.request`
 * (open window, no live request of their own, not the proposer). Null when there's nothing to explain.
 */
export function requestBlock(detail: FiringDetail, meId: number | undefined): ExplainKey | null {
  const { firing: f, can } = detail
  if (can.request || detail.my_request) return null
  if (f.status === 'proposed') return 'requestProposed'
  if (f.status === 'firing' || f.status === 'cooling') return 'requestStarted'
  if (f.status !== 'scheduled' && f.status !== 'on_hold') return null
  if (meId !== undefined && f.proposer.id === meId) return 'requestOwn'
  if (!f.announce) return 'requestFull'
  if (f.requests_closed_manually) return 'requestClosedByKm'
  if (!f.requests_open) return 'requestCutoff'
  return null
}
