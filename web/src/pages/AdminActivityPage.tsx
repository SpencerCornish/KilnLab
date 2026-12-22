import { useEffect, useRef, useState } from 'react'
import { Link, Navigate, useSearchParams } from 'react-router'
import { Alert, STATUS_LABELS } from '../components/firing'
import { getActivity } from '../lib/api'
import { PageSpinner, useSession } from '../lib/session'
import { relative } from '../lib/time'
import type { ActivityCategory, ActivityItem } from '../lib/types'

const FILTERS: { label: string; category?: ActivityCategory }[] = [
  { label: 'All' },
  { label: 'Firings', category: 'firing' },
  { label: 'Sign-ins', category: 'auth' },
  { label: 'Admin', category: 'admin' },
  { label: 'Automatic', category: 'system' },
]

const CATEGORIES = new Set<string>(['firing', 'auth', 'admin', 'system'])

/** /admin/activity: who did what, newest first (firing changes, sign-ins, admin edits, automatic jobs). */
export function AdminActivityPage() {
  const { me } = useSession()
  const [params, setParams] = useSearchParams()
  const rawCategory = params.get('category') ?? ''
  const category = CATEGORIES.has(rawCategory) ? (rawCategory as ActivityCategory) : undefined
  const actor = Number(params.get('actor')) || undefined
  const actorName = params.get('name')

  const [items, setItems] = useState<ActivityItem[] | null>(null)
  const [next, setNext] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const [version, setVersion] = useState(0) // bump to refresh
  const generation = useRef(0)

  useEffect(() => {
    const request = ++generation.current
    setItems(null)
    setNext(null)
    setBusy(false)
    setError(null)
    getActivity({ category, actor })
      .then((p) => {
        if (generation.current !== request) return
        setItems(p.items)
        setNext(p.next)
      })
      .catch((e) => {
        if (generation.current === request) setError(e instanceof Error ? e.message : String(e))
      })
    return () => {
      if (generation.current === request) generation.current++
    }
  }, [category, actor, version])

  if (!me?.roles.admin) return <Navigate to="/" replace />

  async function loadOlder() {
    if (!next || busy) return
    const request = generation.current
    setBusy(true)
    setError(null)
    try {
      const p = await getActivity({ category, actor, before: next })
      if (generation.current !== request) return
      setItems((cur) => [...(cur ?? []), ...p.items])
      setNext(p.next)
    } catch (e) {
      if (generation.current === request) setError(e instanceof Error ? e.message : String(e))
    } finally {
      if (generation.current === request) setBusy(false)
    }
  }

  function setFilter(patch: { category?: ActivityCategory | null; actor?: { id: number; name: string } | null }) {
    const p = new URLSearchParams(params)
    if (patch.category !== undefined) {
      if (patch.category) p.set('category', patch.category)
      else p.delete('category')
    }
    if (patch.actor !== undefined) {
      if (patch.actor) {
        p.set('actor', String(patch.actor.id))
        p.set('name', patch.actor.name)
      } else {
        p.delete('actor')
        p.delete('name')
      }
    }
    setParams(p, { replace: true })
  }

  return (
    <div className="space-y-4">
      <Link to="/admin" className="kc-back">
        ← Admin
      </Link>
      <div className="flex items-center justify-between gap-3">
        <h1 className="kc-title">Activity</h1>
        <button onClick={() => setVersion((v) => v + 1)} className="kc-key kc-key--sm">
          Refresh
        </button>
      </div>
      <p className="kc-caption kc-caption--body">
        Everything that changed, newest first, and who did it: firing changes, sign-ins, admin edits, and what the
        system did on its own. Tap a name to see only what that person did.
      </p>
      <div className="kc-keys" role="group" aria-label="Show">
        {FILTERS.map((f) => (
          <button
            key={f.label}
            type="button"
            aria-pressed={category === f.category}
            onClick={() => setFilter({ category: f.category ?? null })}
            className="kc-key kc-key--sm"
          >
            {f.label}
          </button>
        ))}
      </div>
      {actor && (
        <div className="flex flex-wrap items-center gap-2">
          <span className="kc-label">Only {actorName ?? `person #${actor}`}</span>
          <button type="button" onClick={() => setFilter({ actor: null })} className="kc-key kc-key--sm">
            Show everyone
          </button>
        </div>
      )}
      {error && <Alert kind="error">{error}</Alert>}
      {!items && !error && <PageSpinner />}
      {items && items.length === 0 && <p className="kc-caption kc-caption--body">Nothing recorded yet.</p>}
      {items && items.length > 0 && (
        <ol className="kc-log kc-log--stack">
          {items.map((it) => (
            <ActivityRow key={`${it.kind}-${it.id}`} it={it} onActor={(a) => setFilter({ actor: a })} />
          ))}
        </ol>
      )}
      {next && (
        <button type="button" disabled={busy} onClick={() => void loadOlder()} className="kc-key kc-key--block">
          {busy ? 'Loading…' : 'Load older'}
        </button>
      )}
    </div>
  )
}

function ActivityRow({ it, onActor }: { it: ActivityItem; onActor: (a: { id: number; name: string }) => void }) {
  const changes = it.details?.changes
  return (
    <li>
      <span className="kc-log__time">
        <span title={new Date(it.at).toLocaleString()}>{relative(it.at)}</span>
        {' · '}
        {it.actor ? (
          <button type="button" onClick={() => onActor(it.actor!)} className="underline">
            {it.actor.name}
          </button>
        ) : it.source === 'system' ? (
          'automatic'
        ) : (
          'not signed in'
        )}
        {it.source === 'kiln_qr' && ' · kiln QR'}
        {it.category === 'auth' && it.client_ip && ` · ${it.client_ip}`}
      </span>
      {it.kind === 'firing' ? (
        <p className="kc-label">
          {firingLabel(it)}
          {' · '}
          <Link to={`/firings/${it.firing_id}`} className="underline">
            {it.firing_title ?? `Firing #${it.firing_id}`}
          </Link>
        </p>
      ) : (
        <p className="kc-label">{it.summary}</p>
      )}
      {it.note && <span className="kc-log__note whitespace-pre-wrap break-words">{it.note}</span>}
      {it.occurred_at && <span className="kc-log__note">Happened {new Date(it.occurred_at).toLocaleString()}</span>}
      {changes && changes.length > 0 && (
        <ul className="kc-log__note">
          {changes.map((c) => (
            <li key={c.field} className="break-words">
              {c.field.replaceAll('_', ' ')}: {show(c.from)} → {show(c.to)}
            </li>
          ))}
        </ul>
      )}
    </li>
  )
}

/** Words for firing_events.type (internal/firing/events.go). */
function firingLabel(it: ActivityItem): string {
  const auto = it.source === 'system'
  switch (it.action) {
    case 'created':
      return 'Proposed'
    case 'claimed':
      return 'Took the firing'
    case 'unclaimed':
      return 'Dropped the firing'
    case 'declined':
      return auto ? 'Proposal declined' : 'Declined the proposal'
    case 'joined':
      return 'Joined with their proposal'
    case 'profile_changed':
      return 'Changed the profile'
    case 'status_change':
      return `${it.from_status ? STATUS_LABELS[it.from_status] : '?'} → ${it.to_status ? STATUS_LABELS[it.to_status] : '?'}`
    case 'rescheduled':
      return 'Rescheduled'
    case 'request_submitted':
      return 'Asked to join'
    case 'request_updated':
      return 'Edited their request'
    case 'request_withdrawn':
      return 'Withdrew their request'
    case 'request_approved':
      return 'Approved a request'
    case 'request_declined':
      return 'Declined a request'
    case 'participant_added':
      return 'Added someone'
    case 'fullness_override':
      return 'Changed the fullness'
    case 'requests_closed':
      return auto ? 'Requests closed' : 'Closed requests'
    case 'requests_reopened':
      return 'Reopened requests'
    case 'timestamp_corrected':
      return 'Fixed a time'
    case 'alert_sent':
      return 'Alert sent'
    default:
      return it.action.replaceAll('_', ' ')
  }
}

function show(v: unknown): string {
  if (v === null || v === undefined || v === '') return '—'
  if (Array.isArray(v)) return v.join(', ')
  if (typeof v === 'boolean') return v ? 'yes' : 'no'
  return String(v)
}
