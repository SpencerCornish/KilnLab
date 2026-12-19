import { useEffect, useMemo, type ReactNode } from 'react'
import { Link, useLocation } from 'react-router'
import { Alert, StatusBadge } from '../components/firing'
import { Copy } from '../copy/Copy'
import { faq, glossary, intro, sections, startByCommunity, statusGuide } from '../copy/help'
import type { CopyVars } from '../copy/format'
import { HELP, type HelpKey } from '../help/anchors'
import { getRules } from '../lib/api'
import { PageSpinner, useSession } from '../lib/session'
import { useLoad } from '../lib/useLoad'
import { useTourReplay } from '../components/tour'
import { tours } from '../copy/tours'
import { TOUR_KEYS } from '../tours/keys'

const MEMBER_KEYS: HelpKey[] = [
  'start', 'dms', 'request', 'share', 'approval', 'propose', 'private', 'kilnDays', 'waiting', 'full',
  'kiln', 'unload', 'notifications', 'glossary', 'statuses', 'faq', 'tours',
]
const KM_KEYS: HelpKey[] = ['km', 'kmOwner', 'kmRequests', 'kmStart', 'kmFix', 'kmHold']

/** Public help page: every word comes from copy/help.ts, with the studio's current rules filled in. */
export default function HelpPage() {
  const { me } = useSession()
  const { data: rules, error } = useLoad(getRules, [])
  const { hash } = useLocation()
  const replay = useTourReplay()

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

  const body = (key: HelpKey) => {
    const s = sections[key]
    return (
      <section key={key} id={HELP[key]} className="kc-plate scroll-mt-20 space-y-3 p-4">
        <h2 className="kc-title">{s.title}</h2>
        <Copy text={s.body} vars={vars} />
        {key === 'start' && <Communities signedIn={me?.community} vars={vars} />}
        {key === 'tours' && me && (
          <div className="kc-keys kc-keys--grid">
            {TOUR_KEYS.filter((k) => k !== 'km-v1' || isKM).map((k) => (
              <button key={k} type="button" className="kc-key" onClick={() => replay(k)}>
                Replay: {tours[k].title}
              </button>
            ))}
          </div>
        )}
        {key === 'tours' && !me && (
          <p className="kc-caption kc-caption--body">
            <Link to="/login" className="underline">Sign in</Link> to replay them.
          </p>
        )}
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
          <div className="space-y-2">
            {faq.map((f) => (
              <details key={f.q} className="kc-plate p-3">
                <summary className="min-h-12 cursor-pointer py-2 font-semibold">{f.q}</summary>
                <Copy text={f.a} vars={vars} className="space-y-3 pt-2" />
              </details>
            ))}
          </div>
        )}
      </section>
    )
  }

  return (
    <div className="space-y-4">
      <header className="space-y-2">
        <h1 className="kc-title">Help</h1>
        <p className="kc-caption kc-caption--body">{intro}</p>
      </header>
      <nav aria-label="Help sections" className="flex flex-wrap gap-2">
        {(['start', 'request', 'propose', 'unload', 'faq'] as HelpKey[]).map((k) => (
          <a key={k} href={`#${HELP[k]}`} className="kc-key kc-key--sm">
            {sections[k].title}
          </a>
        ))}
      </nav>
      {MEMBER_KEYS.map(body)}
      <Group id="for-kiln-masters" title="For kiln masters" open={isKM}>
        {KM_KEYS.map(body)}
      </Group>
      <Group id="for-admins" title="For admins" open={isAdmin}>
        {body('admin')}
      </Group>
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

function Group({ id, title, open, children }: { id: string; title: string; open: boolean; children: ReactNode }) {
  // key remounts when the role arrives, so the default open state applies.
  return (
    <details key={String(open)} id={id} open={open} className="space-y-4 scroll-mt-20">
      <summary className="kc-key kc-key--block cursor-pointer">{title}</summary>
      <div className="mt-4 space-y-4">{children}</div>
    </details>
  )
}
