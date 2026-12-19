import { describe, expect, it } from 'vitest'
import { stepsFor } from './definitions'
import { TOUR_STEPS } from './keys'
import { nextTour } from './next'

const member = { roles: { kiln_master: false, admin: false } }
const km = { roles: { kiln_master: true, admin: false } }
const admin = { roles: { kiln_master: false, admin: true } }

describe('nextTour', () => {
  it('shows nothing when signed out or on public pages', () => {
    expect(nextTour(null, [], '/')).toBeNull()
    for (const p of ['/login', '/upcoming', '/help', '/admin', '/kiln', '/firings/3']) {
      expect(nextTour(member, [], p)).toBeNull()
    }
  })
  it('gives members member-v1 on the home page, once', () => {
    expect(nextTour(member, [], '/')).toBe('member-v1')
    expect(nextTour(member, ['member-v1'], '/')).toBeNull()
  })
  it('does not show km-v1 to plain members', () => {
    expect(nextTour(member, ['member-v1'], '/')).toBeNull()
  })
  it('gives kiln masters and admins km-v1 before member-v1', () => {
    expect(nextTour(km, [], '/')).toBe('km-v1')
    expect(nextTour(admin, [], '/')).toBe('km-v1')
    expect(nextTour(km, ['km-v1'], '/')).toBe('member-v1')
    expect(nextTour(km, ['km-v1', 'member-v1'], '/')).toBeNull()
  })
  it('catches a member who gained the role after finishing member-v1', () => {
    expect(nextTour(km, ['member-v1'], '/')).toBe('km-v1')
  })
  it('picks the propose and kiln tours by route', () => {
    expect(nextTour(member, [], '/firings/new')).toBe('propose-v1')
    expect(nextTour(member, ['propose-v1'], '/firings/new')).toBeNull()
    expect(nextTour(member, [], '/kiln/12')).toBe('kiln-v1')
    expect(nextTour(member, ['kiln-v1'], '/kiln/12')).toBeNull()
  })
  it('ignores query strings and trailing slashes', () => {
    expect(nextTour(member, [], '/kiln/12?k=2')).toBe('kiln-v1')
    expect(nextTour(member, [], '/firings/new/')).toBe('propose-v1')
  })
})

describe('stepsFor', () => {
  it('has a step list for every tour id', () => {
    for (const key of Object.keys(TOUR_STEPS) as (keyof typeof TOUR_STEPS)[]) {
      expect(stepsFor(key, admin).map((s) => s.id)).toEqual([...TOUR_STEPS[key]])
    }
  })
  it('hides kiln-master steps from members', () => {
    expect(stepsFor('km-v1', member)).toEqual([])
    expect(stepsFor('member-v1', member).length).toBe(5)
  })
})
