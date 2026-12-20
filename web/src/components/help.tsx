import { useMemo } from 'react'
import { Link } from 'react-router'
import { Copy } from '../copy/Copy'
import type { CopyVars } from '../copy/format'
import { explain, howItWorks, howItWorksTitle, links, type ExplainKey, type LinkKey } from '../copy/hints'
import { helpLink } from '../help/anchors'
import { getRules } from '../lib/api'
import { useSession } from '../lib/session'
import { useLoad } from '../lib/useLoad'

/** A "What's this?" link to a /help section, with a tap target of at least 48px. Wording is in copy/hints.ts. */
export function HelpLink({ k, className = '' }: { k: LinkKey; className?: string }) {
  const l = links[k]
  return (
    <Link
      to={helpLink(l.help)}
      aria-label={l.about}
      className={`kc-caption inline-flex min-h-12 items-center whitespace-nowrap px-1 underline ${className}`}
    >
      {l.more}
    </Link>
  )
}

/**
 * Studio rules plus who's reading, for filling copy {placeholders}. Null while the rules load. If they fail to
 * load, the reader vars are still returned so explanations show (rule placeholders are left as written).
 */
export function useCopyVars(): CopyVars | null {
  const { me } = useSession()
  const { data: rules, error } = useLoad(getRules, [])
  return useMemo(
    () =>
      rules || error
        ? {
            ...rules,
            community: me ? (me.community === 'artlab' ? 'ArtLab' : 'BMS') : 'your community',
            platform: me ? (me.community === 'artlab' ? 'Discord' : 'Slack') : 'Discord or Slack',
          }
        : null,
    [rules, error, me],
  )
}

/** Why something is missing or empty, with a link to the matching help section. Waits for the rules to load. */
export function Explain({ k, children }: { k: ExplainKey; children?: React.ReactNode }) {
  const vars = useCopyVars()
  const e = explain[k]
  if (!vars) return null
  return (
    <div className="space-y-1">
      <Copy text={e.text} vars={vars} className="kc-caption kc-caption--body space-y-2" />
      {e.help && e.more && (
        <Link to={helpLink(e.help)} className="kc-caption inline-flex min-h-12 items-center underline">
          {e.more}
        </Link>
      )}
      {children}
    </div>
  )
}

/** The three-step "How it works" strip. Open for visitors, tucked into a <details> once signed in. */
export function HowItWorks({ collapsed }: { collapsed: boolean }) {
  const vars = useCopyVars()
  const steps = (
    <ol className="space-y-3">
      {howItWorks.map((s, i) => (
        <li key={s.title} className="flex gap-3">
          <span className="kc-value shrink-0" aria-hidden>
            {i + 1}
          </span>
          <div className="min-w-0">
            <p className="kc-label">{s.title}</p>
            <Copy text={s.body} vars={vars ?? {}} className="kc-caption kc-caption--body" />
          </div>
        </li>
      ))}
    </ol>
  )
  if (!vars) return null
  return (
    <section className="kc-plate">
      {collapsed ? (
        <details>
          <summary className="kc-label flex min-h-12 cursor-pointer items-center px-4">{howItWorksTitle}</summary>
          <div className="px-4 pb-4">{steps}</div>
        </details>
      ) : (
        <>
          <header className="kc-plate__head">
            <span className="kc-label">{howItWorksTitle}</span>
          </header>
          <div className="kc-plate__body kc-plate__body--tight">{steps}</div>
        </>
      )}
    </section>
  )
}
