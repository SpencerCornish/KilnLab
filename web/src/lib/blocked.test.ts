import { describe, expect, it } from 'vitest'
import { requestBlock } from './blocked'
import type { FiringDetail } from './types'

function detail(f: Record<string, unknown>, can: Record<string, unknown> = {}, mine = false): FiringDetail {
  return {
    firing: { status: 'scheduled', announce: true, requests_open: false, requests_closed_manually: false, proposer: { id: 1 }, ...f },
    can: { request: false, ...can },
    my_request: mine ? {} : null,
  } as unknown as FiringDetail
}

describe('requestBlock', () => {
  it('says nothing when requests are possible or already made', () => {
    expect(requestBlock(detail({ requests_open: true }, { request: true }), 2)).toBeNull()
    expect(requestBlock(detail({}, {}, true), 2)).toBeNull()
  })
  it('explains each reason', () => {
    expect(requestBlock(detail({ status: 'proposed' }), 2)).toBe('requestProposed')
    expect(requestBlock(detail({ status: 'firing' }), 2)).toBe('requestStarted')
    expect(requestBlock(detail({}), 1)).toBe('requestOwn')
    expect(requestBlock(detail({ announce: false }), 2)).toBe('requestFull')
    expect(requestBlock(detail({ requests_closed_manually: true }), 2)).toBe('requestClosedByKm')
    expect(requestBlock(detail({}), 2)).toBe('requestCutoff')
  })
  it('stays quiet for finished firings', () => {
    expect(requestBlock(detail({ status: 'completed' }), 2)).toBeNull()
    expect(requestBlock(detail({ status: 'cancelled' }), 2)).toBeNull()
  })
})
