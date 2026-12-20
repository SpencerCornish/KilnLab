// The tiny markup used in copy/*.ts. Pure functions, so they're easy to test.
//   blank line  -> new paragraph        - item   -> list item
//   **bold**                            [text](/help#anchor) -> in-app link (paths starting with "/" only)
//   {name}      -> filled from vars (see COPY_VARS)
import type { PublicRules } from '../lib/types'

type RuleKey = keyof PublicRules
export const RULE_VARS: RuleKey[] = [
  'timezone',
  'min_notice_hours',
  'request_cutoff_hours',
  'underfilled_threshold_pct',
  'missed_start_grace_minutes',
  'missed_unload_grace_minutes',
  'escalation_grace_minutes',
  'day_reminder_hour',
  'public_page_days_ahead',
  'auto_complete_hours',
]
/** Every {placeholder} copy may use: studio rules, plus who's reading. */
export const COPY_VARS: string[] = [...RULE_VARS, 'community', 'platform']

export type CopyVars = Partial<Record<string, string | number>>

export type Inline = { t: 'text'; text: string } | { t: 'bold'; text: string } | { t: 'link'; text: string; href: string }
export type Block = { t: 'p'; inline: Inline[] } | { t: 'ul'; items: Inline[][] }

const PLACEHOLDER = /\{([a-z_]+)\}/g

export function placeholders(text: string): string[] {
  return [...text.matchAll(PLACEHOLDER)].map((m) => m[1]!)
}

/** Replace known {placeholders}; unknown or missing ones are left as written. */
export function fill(text: string, vars: CopyVars): string {
  return text.replace(PLACEHOLDER, (whole, name: string) => (vars[name] === undefined ? whole : String(vars[name])))
}

const INLINE = /\*\*(.+?)\*\*|\[([^\]]+)\]\((\/[^)\s]*)\)/g

export function parseInline(text: string): Inline[] {
  const out: Inline[] = []
  let last = 0
  for (const m of text.matchAll(INLINE)) {
    if (m.index > last) out.push({ t: 'text', text: text.slice(last, m.index) })
    if (m[1] !== undefined) out.push({ t: 'bold', text: m[1] })
    else out.push({ t: 'link', text: m[2]!, href: m[3]! })
    last = m.index + m[0].length
  }
  if (last < text.length) out.push({ t: 'text', text: text.slice(last) })
  return out
}

export function parseCopy(text: string): Block[] {
  const blocks: Block[] = []
  for (const chunk of text.trim().split(/\n\s*\n/)) {
    const lines = chunk.split('\n').map((l) => l.trimEnd())
    if (lines.every((l) => l.startsWith('- '))) {
      blocks.push({ t: 'ul', items: lines.map((l) => parseInline(l.slice(2))) })
    } else {
      blocks.push({ t: 'p', inline: parseInline(lines.join(' ').trim()) })
    }
  }
  return blocks
}

/** Every in-app link in a piece of copy. */
export function linksIn(text: string): string[] {
  return [...text.matchAll(INLINE)].flatMap((m) => (m[3] ? [m[3]] : []))
}
