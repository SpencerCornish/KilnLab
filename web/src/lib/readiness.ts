import type { ChecklistId } from '../copy/admin'
import type { AdminSettings } from './types'

export interface ReadinessItem {
  id: ChecklistId
  ok: boolean
  /** Where to fix it, if it can be fixed in the app. */
  to?: string
}

/** Pure: which go-live checks pass, from the data /admin/settings already returns. `qr` is the manual tick. */
export function readiness(d: AdminSettings, qrTicked: boolean): ReadinessItem[] {
  const { settings, kilns, profiles, env } = d
  const activeKilns = kilns.filter((k) => k.active)
  const base = env.base_url.trim()
  const dim = (n: number | null | undefined) => n != null && n > 0
  const channelSet = (own: string, fallback: string) => own.trim() !== '' || fallback.trim() !== ''
  return [
    {
      // A channel only counts if that platform's bot is connected to post in it.
      id: 'channels',
      ok:
        (env.discord_bot && channelSet(settings.discord_channel_id, env.discord_channel_fallback)) ||
        (env.slack_bot && channelSet(settings.slack_channel_id, env.slack_channel_fallback)),
      to: '/admin/settings',
    },
    { id: 'bots', ok: env.discord_bot || env.slack_bot },
    { id: 'baseUrl', ok: base.startsWith('https://') && !/localhost|127\.0\.0\.1/.test(base) },
    {
      id: 'profiles',
      ok: activeKilns.length > 0 && activeKilns.every((k) => profiles.some((p) => p.kiln_id === k.id && p.active)),
      to: '/admin/settings',
    },
    {
      id: 'dimensions',
      ok:
        activeKilns.length > 0 &&
        activeKilns.every((k) => dim(k.interior_width_in) && dim(k.interior_depth_in) && dim(k.interior_height_in)),
      to: '/admin/settings',
    },
    { id: 'timezone', ok: settings.timezone.trim() !== '', to: '/admin/settings' },
    { id: 'qr', ok: qrTicked, to: '/admin/qr' },
  ]
}
