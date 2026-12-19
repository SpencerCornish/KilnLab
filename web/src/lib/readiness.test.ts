import { describe, expect, it } from 'vitest'
import { readiness } from './readiness'
import type { AdminSettings } from './types'

const good = {
  settings: { timezone: 'America/Denver', discord_channel_id: '123', slack_channel_id: '' },
  kilns: [{ id: 1, name: 'K', active: true, interior_width_in: 20, interior_depth_in: 20, interior_height_in: 20 }],
  profiles: [{ id: 1, kiln_id: 1, active: true }],
  env: {
    base_url: 'https://kiln.example.org',
    discord_bot: true,
    slack_bot: false,
    discord_channel_fallback: '',
    slack_channel_fallback: '',
  },
} as unknown as AdminSettings

const ok = (d: AdminSettings, qr = true) => Object.fromEntries(readiness(d, qr).map((i) => [i.id, i.ok]))

describe('readiness', () => {
  it('passes a configured studio', () => {
    expect(Object.values(ok(good)).every(Boolean)).toBe(true)
  })
  it('flags localhost / http base urls, missing bots and channels', () => {
    const bad = structuredClone(good)
    bad.env.base_url = 'http://localhost:8080'
    bad.env.discord_bot = false
    bad.settings.discord_channel_id = ''
    expect(ok(bad, false)).toMatchObject({ baseUrl: false, bots: false, channels: false, qr: false })
  })
  it('flags kilns without an active profile or dimensions', () => {
    const bad = structuredClone(good)
    bad.profiles[0]!.active = false
    bad.kilns[0]!.interior_depth_in = null
    expect(ok(bad)).toMatchObject({ profiles: false, dimensions: false })
  })
})
