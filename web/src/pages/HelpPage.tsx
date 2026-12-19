import { useEffect, useMemo } from 'react'
import { useLocation } from 'react-router'
import { Alert } from '../components/firing'
import { KilnDays, KmDay, Lifecycle, ShareKiln, Steps } from '../components/helpDiagrams'
import { Copy } from '../copy/Copy'
import { chapters, diagrams, faq, glossary, intro, sections, startByCommunity, type Chapter } from '../copy/help'
import type { CopyVars } from '../copy/format'
import { HELP, type HelpKey } from '../help/anchors'
import { getRules } from '../lib/api'
import { PageSpinner, useSession } from '../lib/session'
import { useLoad } from '../lib/useLoad'

/** Sections that show something beyond their body text (a diagram, list or the FAQ). */
const HAS_EXTRAS = new Set<HelpKey>(['start', 'glossary', 'statuses', 'faq', 'request', 'private', 'waiting', 'kilnDays', 'share', 'kmStart'])

/** Public help page: every word comes from copy/help.ts, with the studio's current rules filled in. */
export default function HelpPage() {
  const { me } = useSession()
  const { data: rules, error } = useLoad(getRules, [])
  const { hash } = useLocation()

  const vars: CopyVars = useMemo(
    () => ({
      ...rules,
      community: me ? (me.community === 'artlab' ? 'ArtLab' : 'BMS') : 'your community',
      platform: me ? (me.community === 'artlab' ? 'Discord' : 'Slack') : 'Discord or Slack',
    }),
    [rules, me],
  )

  // Jump to the section named in the URL once the page is on screen; open a collapsed group around it.
  useEffect(() => {
    if (!rules || !hash) return
    const el = document.getElementById(decodeURIComponent(hash.slice(1)))
    if (!el) return
    // Open every collapsed level around it (a KM chapter, then the section).
    for (let d = el.closest('details'); d; d = d.parentElement?.closest('details') ?? null) d.open = true
    el.scrollIntoView({ block: 'start' })
  }, [rules, hash])

  if (error) return <Alert kind="error">Couldn’t load the help page: {error}</Alert>
  if (!rules) return <PageSpinner />

  const isKM = !!me && (me.roles.kiln_master || me.roles.admin)
  const isAdmin = !!me?.roles.admin
  const forReader = (c: Chapter) => !c.audience || (c.audience === 'km' ? isKM : isAdmin)

  // Extras that some sections carry beyond their text.
  const extras = (key: HelpKey) => (
    <>
      {key === 'start' && <Communities signedIn={me?.community} vars={vars} />}
      {key === 'glossary' && (
        <dl className="space-y-2">
          {glossary.map((g) => (
            <div key={g.term}>
              <dt className="font-semibold">{g.term}</dt>
              <dd>
                <Copy text={g.definition} vars={vars} />
              </dd>
            </div>
          ))}
        </dl>
      )}
      {key === 'statuses' && <Lifecycle vars={vars} />}
      {key === 'request' && <Steps steps={diagrams.request} />}
      {key === 'private' && <Steps steps={diagrams.privacy} />}
      {key === 'waiting' && <Steps steps={diagrams.waiting} joiners={['+', '=']} />}
      {key === 'kilnDays' && <KilnDays />}
      {key === 'share' && <ShareKiln vars={vars} />}
      {key === 'kmStart' && <KmDay vars={vars} />}
      {key === 'faq' && (
        <div>
          {faq.map((f) => (
            <details key={f.q} className="kc-disclose border-t border-[var(--rule)] last:border-b">
              <summary className="flex min-h-12 cursor-pointer items-center py-2 font-semibold">{f.q}</summary>
              <Copy text={f.a} vars={vars} className="space-y-3 pb-3" />
            </details>
          ))}
        </div>
      )}
    </>
  )

  // A section on its own (the only one in its chapter) is shown open; otherwise it's a row that opens on tap.
  const section = (key: HelpKey, solo: boolean) => {
    const s = sections[key]
    const content = (
      <>
        {s.body && <Copy text={s.body} vars={vars} />}
        {extras(key)}
      </>
    )
    if (!s.body && !HAS_EXTRAS.has(key)) {
      // Nothing more to show: a plain row, so there's no + that opens to nothing.
      return (
        <div key={key} id={HELP[key]} className="scroll-mt-20 border-t border-[var(--rule)] py-2 first:border-t-0">
          <span className="font-semibold">{s.title}</span>
          {s.summary && <Copy text={s.summary} vars={vars} className="kc-caption kc-caption--body" />}
        </div>
      )
    }
    if (solo) {
      return (
        <section key={key} id={HELP[key]} className="scroll-mt-20 space-y-3">
          {content}
        </section>
      )
    }
    return (
      <details key={key} id={HELP[key]} className="kc-disclose scroll-mt-20 border-t border-[var(--rule)] first:border-t-0">
        <summary className="flex min-h-12 cursor-pointer flex-col justify-center gap-0.5 py-2">
          <span className="font-semibold">{s.title}</span>
          {s.summary && <Copy text={s.summary} vars={vars} className="kc-caption kc-caption--body" />}
        </summary>
        <div className="space-y-3 pb-4 pt-1">{content}</div>
      </details>
    )
  }

  const chapter = (c: Chapter) => {
    const solo = c.sections.length === 1
    const inner = <div>{c.sections.map((k) => section(k, solo))}</div>
    if (c.audience) {
      // Collapsed for people it isn't for; key remounts it when the role arrives so the default applies.
      return (
        <details key={`${c.id}-${forReader(c)}`} id={c.id} open={forReader(c)} className="kc-plate scroll-mt-20 p-4">
          <summary className="kc-title flex min-h-12 cursor-pointer items-center">{c.title}</summary>
          <div className="mt-4">{inner}</div>
        </details>
      )
    }
    return (
      <article key={c.id} id={c.id} className="kc-plate scroll-mt-20 space-y-3 p-4">
        <h2 className="kc-title">{c.title}</h2>
        {inner}
      </article>
    )
  }

  return (
    <div className="space-y-4">
      <header className="space-y-2">
        <h1 className="kc-title">Help</h1>
        <p className="kc-caption kc-caption--body">{intro}</p>
      </header>
      <nav aria-label="Help topics" className="kc-keys kc-keys--grid">
        {chapters.filter((c) => forReader(c) && c.id !== 'basics').map((c) => (
          <a key={c.id} href={`#${c.id}`} className="kc-key kc-key--sm">
            {c.title}
          </a>
        ))}
      </nav>
      {chapters.map(chapter)}
    </div>
  )
}

function Communities({ signedIn, vars }: { signedIn?: 'artlab' | 'bms'; vars: CopyVars }) {
  const shown = signedIn ? [signedIn] : (['artlab', 'bms'] as const)
  return (
    <div className="space-y-1">
      {shown.map((c) => (
        <Copy key={c} text={`**${startByCommunity[c].title}:** ${startByCommunity[c].body}`} vars={vars} />
      ))}
    </div>
  )
}
