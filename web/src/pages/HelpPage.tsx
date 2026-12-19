import { useEffect, useMemo } from 'react'
import { useLocation } from 'react-router'
import { Alert, StatusBadge } from '../components/firing'
import { Copy } from '../copy/Copy'
import { chapters, faq, glossary, intro, sections, startByCommunity, statusGuide, type Chapter } from '../copy/help'
import type { CopyVars } from '../copy/format'
import { HELP, type HelpKey } from '../help/anchors'
import { getRules } from '../lib/api'
import { PageSpinner, useSession } from '../lib/session'
import { useLoad } from '../lib/useLoad'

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
    el.closest('details')?.setAttribute('open', '')
    el.scrollIntoView({ block: 'start' })
  }, [rules, hash])

  if (error) return <Alert kind="error">Couldn’t load the help page: {error}</Alert>
  if (!rules) return <PageSpinner />

  const isKM = !!me && (me.roles.kiln_master || me.roles.admin)
  const isAdmin = !!me?.roles.admin
  const forReader = (c: Chapter) => !c.audience || (c.audience === 'km' ? isKM : isAdmin)

  // One section inside a chapter. A chapter with a single section uses the chapter title instead of repeating it.
  const section = (key: HelpKey, solo: boolean) => {
    const s = sections[key]
    return (
      <section key={key} id={HELP[key]} className="scroll-mt-20 space-y-3">
        {!solo && <h3 className="kc-title kc-title--sm">{s.title}</h3>}
        <Copy text={s.body} vars={vars} />
        {key === 'start' && <Communities signedIn={me?.community} vars={vars} />}
        {key === 'glossary' && (
          <dl className="space-y-3">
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
        {key === 'statuses' && (
          <ul className="space-y-3">
            {statusGuide.map((s) => (
              <li key={s.status} className="space-y-1">
                <StatusBadge status={s.status} label={s.status === 'on_hold' ? 'Waiting for more work' : undefined} />
                <Copy text={s.text} vars={vars} />
              </li>
            ))}
          </ul>
        )}
        {key === 'faq' && (
          <div>
            {faq.map((f) => (
              <details key={f.q} className="border-t border-[var(--rule)] last:border-b">
                <summary className="flex min-h-12 cursor-pointer items-center py-2 font-semibold">{f.q}</summary>
                <Copy text={f.a} vars={vars} className="space-y-3 pb-3" />
              </details>
            ))}
          </div>
        )}
      </section>
    )
  }

  const chapter = (c: Chapter) => {
    const solo = c.sections.length === 1
    const inner = (
      <div className="space-y-5">
        {c.sections.map((k, i) => (
          <div key={k} className="space-y-5">
            {i > 0 && <hr className="kc-rule" />}
            {section(k, solo)}
          </div>
        ))}
      </div>
    )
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
      <article key={c.id} id={c.id} className="kc-plate scroll-mt-20 space-y-4 p-4">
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
        {chapters.filter(forReader).map((c) => (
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
    <>
      {shown.map((c) => (
        <div key={c} className="space-y-2">
          <h3 className="font-semibold">{startByCommunity[c].title}</h3>
          <Copy text={startByCommunity[c].body} vars={vars} />
        </div>
      ))}
    </>
  )
}
