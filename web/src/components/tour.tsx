import { createContext, use, useCallback, useEffect, useMemo, useRef, useState, type ReactNode } from 'react'
import { useLocation, useNavigate } from 'react-router'
import { Copy } from '../copy/Copy'
import { tours } from '../copy/tours'
import { markTourSeen, resetTour } from '../lib/api'
import { useSession } from '../lib/session'
import { INLINE_TOURS, stepsFor, type StepDef } from '../tours/definitions'
import type { TourKey } from '../tours/keys'
import { nextTour, TOUR_ROUTE } from '../tours/next'

// ── Replay ──────────────────────────────────────────────────────────────────

interface TourControl {
  /** Forget a finished tour and show it now (on its own page when it has one). */
  replay: (key: TourKey) => void
}
const TourContext = createContext<TourControl | null>(null)

/** Lets /help restart a tour. Does nothing outside the layout. */
export function useTourReplay(): TourControl['replay'] {
  return use(TourContext)?.replay ?? (() => {})
}

const ForcedContext = createContext<{ forced: TourKey | null; clear: () => void }>({ forced: null, clear: () => {} })

export function TourProvider({ children }: { children: ReactNode }) {
  const { setTourSeen } = useSession()
  const navigate = useNavigate()
  const [forced, setForced] = useState<TourKey | null>(null)
  const clear = useCallback(() => setForced(null), [])

  const replay = useCallback(
    (key: TourKey) => {
      setTourSeen(key, false)
      resetTour(key).catch(() => {}) // a failed reset must not stop the replay
      setForced(key)
      const route = TOUR_ROUTE[key]
      if (route) navigate(route)
    },
    [navigate, setTourSeen],
  )

  const control = useMemo(() => ({ replay }), [replay])
  const forcedValue = useMemo(() => ({ forced, clear }), [forced, clear])
  return (
    <TourContext value={control}>
      <ForcedContext value={forcedValue}>{children}</ForcedContext>
    </TourContext>
  )
}

// ── Host: decides what to show on this page ─────────────────────────────────

const NEVER = ['/login', '/upcoming', '/help']

export function TourHost() {
  const { me, setTourSeen } = useSession()
  const { pathname } = useLocation()
  const { forced, clear } = use(ForcedContext)

  // Fixed per page view: finishing a tour must not roll straight into the next one.
  const [shown, setShown] = useState<{ path: string; key: TourKey | null; finished?: boolean } | null>(null)
  const seen = me?.tours_seen
  const picked = useMemo(() => {
    if (!me) return null
    if (forced) return forced // a replay shows even on /help
    return NEVER.includes(pathname) ? null : nextTour(me, seen ?? [], pathname)
  }, [me, seen, pathname, forced])

  useEffect(() => {
    setShown((cur) => {
      if (forced) return { path: pathname, key: forced }
      if (cur?.path === pathname && (cur.key || cur.finished)) return cur
      return { path: pathname, key: picked }
    })
  }, [pathname, picked, forced])

  const key = shown?.path === pathname ? shown.key : null
  if (!me || !key) return null

  function finish(k: TourKey) {
    setTourSeen(k, true) // optimistic: never trap the user on a failed call
    markTourSeen(k).catch(() => {})
    clear()
    setShown({ path: pathname, key: null, finished: true })
  }

  const vars = { community: me.community === 'artlab' ? 'ArtLab' : 'BMS', platform: me.community === 'artlab' ? 'Discord' : 'Slack' }
  return <Tour key={key} tourKey={key} steps={stepsFor(key, me)} vars={vars} onFinish={() => finish(key)} />
}

// ── The card ────────────────────────────────────────────────────────────────

const selectorFor = (t: string) => `[data-tour="${t}"]`

function Tour({
  tourKey,
  steps,
  vars,
  onFinish,
}: {
  tourKey: TourKey
  steps: StepDef[]
  vars: Record<string, string>
  onFinish: () => void
}) {
  const [index, setIndex] = useState(0)
  const [target, setTarget] = useState<Element | null>(null)
  const [ready, setReady] = useState(false)
  const card = useRef<HTMLDivElement>(null)
  const inline = INLINE_TOURS.includes(tourKey)
  const step = steps[index]
  const copy = step ? (tours[tourKey].steps as Record<string, { title: string; body: string }>)[step.id] : undefined

  // Nothing to show for this person: just mark it done.
  const empty = !step || !copy
  useEffect(() => {
    if (empty) onFinish()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [empty])

  // Find the target; pages load their data after mounting, so look for a couple of seconds, then give up.
  useEffect(() => {
    setTarget(null)
    if (!step?.target) return setReady(true)
    setReady(false)
    const sel = selectorFor(step.target)
    const found = () => document.querySelector(sel)
    const now = found()
    if (now) {
      setTarget(now)
      setReady(true)
      return
    }
    let tries = 0
    const timer = window.setInterval(() => {
      const el = found()
      if (el || ++tries >= 10) {
        window.clearInterval(timer)
        setTarget(el)
        setReady(true)
      }
    }, 200)
    return () => window.clearInterval(timer)
  }, [step])

  // Outline the target and bring it into view.
  useEffect(() => {
    if (!target) return
    target.classList.add('kc-tour-target')
    const calm = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    target.scrollIntoView({ block: 'center', behavior: calm ? 'auto' : 'smooth' })
    return () => target.classList.remove('kc-tour-target')
  }, [target])

  // Move focus to the card, except for the inline hints so the form keeps its focus.
  useEffect(() => {
    if (ready && !inline) card.current?.focus({ preventScroll: true })
  }, [ready, index, inline])

  // Esc skips.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && onFinish()
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  })

  if (empty || !ready) return null
  const last = index === steps.length - 1
  const centred = !!step.target && !target ? true : !step.target && !inline
  const cls = ['kc-plate kc-tour', centred ? 'kc-tour--center' : '', inline ? 'kc-tour--inline' : ''].join(' ')

  return (
    <div
      ref={card}
      tabIndex={-1}
      role="dialog"
      aria-modal="false"
      aria-labelledby="kc-tour-title"
      className={cls}
    >
      <p className="kc-caption">
        {tours[tourKey].title} · {index + 1} of {steps.length}
      </p>
      <h2 id="kc-tour-title" className="kc-title kc-title--sm mt-1">
        {copy.title}
      </h2>
      <Copy text={copy.body} vars={vars} className="kc-caption kc-caption--body mt-2 space-y-2" />
      <div className="kc-keys kc-keys--fill mt-4">
        {index > 0 && (
          <button type="button" className="kc-key" onClick={() => setIndex(index - 1)}>
            Back
          </button>
        )}
        <button type="button" className="kc-key kc-key--fire" onClick={() => (last ? onFinish() : setIndex(index + 1))}>
          {last ? 'Done' : 'Next'}
        </button>
        {!last && (
          <button type="button" className="kc-key" onClick={onFinish}>
            Skip
          </button>
        )}
      </div>
    </div>
  )
}
