// Consistency checks so editing copy can't quietly break the app.
import { describe, expect, it } from 'vitest'
import { HELP } from '../help/anchors'
import { TOUR_STEPS } from '../tours/keys'
import * as admin from './admin'
import { COPY_VARS, linksIn, placeholders } from './format'
import * as help from './help'
import * as hints from './hints'
import { tours } from './tours'

function strings(v: unknown): string[] {
  if (typeof v === 'string') return [v]
  if (Array.isArray(v)) return v.flatMap(strings)
  if (v && typeof v === 'object') return Object.values(v).flatMap(strings)
  return []
}

const all: [string, string[]][] = [
  ['help', strings(help)],
  ['hints', strings(hints)],
  ['tours', strings(tours)],
  ['admin', strings(admin)],
]

describe('copy', () => {
  it.each(all)('%s only uses available {placeholders}', (_name, list) => {
    const bad = list.flatMap(placeholders).filter((p) => !COPY_VARS.includes(p))
    expect(bad).toEqual([])
  })

  it.each(all)('%s only links to real /help sections', (_name, list) => {
    const ids = new Set<string>(Object.values(HELP))
    const bad = list
      .flatMap(linksIn)
      .filter((l) => l.startsWith('/help#'))
      .filter((l) => !ids.has(l.slice('/help#'.length)))
    expect(bad).toEqual([])
  })

  it('has an entry for every help section', () => {
    expect(Object.keys(help.sections).sort()).toEqual(Object.keys(HELP).sort())
  })

  it('has copy for every tour step', () => {
    for (const [key, steps] of Object.entries(TOUR_STEPS)) {
      const t = tours[key as keyof typeof TOUR_STEPS]
      expect(Object.keys(t.steps).sort()).toEqual([...steps].sort())
    }
  })
})
