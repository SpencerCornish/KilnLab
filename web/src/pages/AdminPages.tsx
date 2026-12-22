import { useState } from 'react'
import { checklist, checklistHeading } from '../copy/admin'
import { readiness } from '../lib/readiness'
import { Link, Navigate } from 'react-router'
import { Alert } from '../components/firing'
import { getNotificationLog, getSettings, listUsers, resendNotification, signOutUser, updateUser } from '../lib/api'
import { PageSpinner, useSession } from '../lib/session'
import { relative } from '../lib/time'
import type { AdminUser, OutboxItem } from '../lib/types'
import { useLoad } from '../lib/useLoad'

export function AdminIndexPage() {
  const { me } = useSession()
  if (!me?.roles.admin) return <Navigate to="/" replace />
  return (
    <div className="space-y-4">
      <h1 className="kc-title">Admin</h1>
      <GoLiveChecklist />
      <Link to="/admin/users" className="kc-key kc-key--block">
        People
      </Link>
      <Link to="/admin/settings" className="kc-key kc-key--block">
        Studio settings &amp; kilns
      </Link>
      <Link to="/admin/qr" className="kc-key kc-key--block">
        Printable QR codes
      </Link>
      <Link to="/admin/activity" className="kc-key kc-key--block kc-key--sub">
        Activity log
        <span className="kc-key__sub">Who did what: firings, sign-ins, admin changes</span>
      </Link>
      <NotificationLogSection />
    </div>
  )
}

const QR_TICK_KEY = 'kilnlab.qrPrinted'

function GoLiveChecklist() {
  const { data } = useLoad(getSettings, [])
  const [qr, setQr] = useState(() => localStorage.getItem(QR_TICK_KEY) === '1')
  if (!data) return null // quiet while loading or if it fails: the rest of /admin still works
  const items = readiness(data, qr)
  const done = items.filter((i) => i.ok).length
  const toggleQr = () => {
    const next = !qr
    setQr(next)
    if (next) localStorage.setItem(QR_TICK_KEY, '1')
    else localStorage.removeItem(QR_TICK_KEY)
  }
  return (
    <section className="kc-plate kc-plate--pad space-y-3" aria-labelledby="golive-title">
      <div className="flex items-center justify-between gap-3">
        <h2 id="golive-title" className="kc-title kc-title--sm">
          {checklistHeading.title}
        </h2>
        <span className={`kc-tag ${done === items.length ? 'kc-tag--go' : 'kc-tag--flag'}`}>
          {done} {checklistHeading.progress} {items.length}
        </span>
      </div>
      {done === items.length && <p className="kc-caption kc-caption--body">{checklistHeading.done}</p>}
      <ul className="space-y-2">
        {items.map((i) => (
          <li key={i.id} className="flex min-h-12 items-start gap-3">
            {i.id === 'qr' ? (
              <input
                type="checkbox"
                checked={qr}
                onChange={toggleQr}
                aria-label={checklist.qr.label}
                className="mt-1 h-6 w-6 shrink-0"
              />
            ) : (
              <span className={`kc-tag shrink-0 ${i.ok ? 'kc-tag--go' : 'kc-tag--stop'}`} aria-hidden>
                {i.ok ? '✓' : '!'}
              </span>
            )}
            <div className="min-w-0 space-y-1">
              <p className="kc-label">
                {checklist[i.id].label}
                <span className="sr-only">{i.ok ? ' (done)' : ' (to do)'}</span>
              </p>
              {!i.ok && (
                <p className="kc-caption kc-caption--body">
                  {checklist[i.id].fix}{' '}
                  {i.to && (
                    <Link to={i.to} className="underline">
                      {checklistHeading.fixLink}
                    </Link>
                  )}
                </p>
              )}
            </div>
          </li>
        ))}
      </ul>
    </section>
  )
}

const OUTBOX_STATUS: Record<OutboxItem['status'], string> = {
  pending: 'kc-tag--flag',
  sent: 'kc-tag--go',
  failed: 'kc-tag--stop',
}

const PLATFORM: Record<OutboxItem['platform'], string> = { discord: 'Discord', slack: 'Slack' }

const FILTERS: { label: string; status?: OutboxItem['status'] }[] = [
  { label: 'All' },
  { label: 'Failed', status: 'failed' },
  { label: 'Pending', status: 'pending' },
  { label: 'Sent', status: 'sent' },
]

function NotificationLogSection() {
  const [filter, setFilter] = useState<OutboxItem['status'] | undefined>()
  const { data, error, reload } = useLoad(() => getNotificationLog(filter), [filter])
  const [busy, setBusy] = useState<number | null>(null)
  const [notice, setNotice] = useState<{ kind: 'info' | 'error'; text: string } | null>(null)
  if (error) return <Alert kind="error">{error}</Alert>
  if (!data) return <PageSpinner />
  const mode = data.dry_run
    ? 'Dry run: messages are logged, not sent.'
    : [data.discord ? 'Discord on' : 'Discord off (no bot token)', data.slack ? 'Slack on' : 'Slack off (no bot token)'].join(' · ')
  const channel = (p: OutboxItem['platform']) => data.channels[p] || 'not set'

  async function resend(o: OutboxItem, repost: boolean) {
    if (
      repost &&
      !window.confirm(
        `Post a new card for this firing in ${PLATFORM[o.platform]} channel ${channel(o.platform)}? ` +
          'The old card (if any) stays where it is, and future updates go to the new one.',
      )
    )
      return
    setBusy(o.id)
    setNotice(null)
    try {
      const res = await resendNotification(o.id, repost)
      setNotice({ kind: 'info', text: `Queued as #${res.id}. Tap Refresh in a few seconds to see how it went.` })
      await reload()
    } catch (e) {
      setNotice({ kind: 'error', text: e instanceof Error ? e.message : String(e) })
    } finally {
      setBusy(null)
    }
  }

  return (
    <section className="space-y-3">
      <div className="flex items-center justify-between gap-3">
        <h2 className="kc-title kc-title--sm">Notifications</h2>
        <button onClick={() => void reload()} className="kc-key kc-key--sm">
          Refresh
        </button>
      </div>
      <p className="kc-caption kc-caption--body">{mode}</p>
      <p className="kc-caption kc-caption--body">
        New firing cards go to Discord channel {channel('discord')} and Slack channel {channel('slack')}. Direct messages
        go to each person on the platform they signed in with.
      </p>
      <div className="kc-keys" role="group" aria-label="Show">
        {FILTERS.map((f) => (
          <button
            key={f.label}
            type="button"
            aria-pressed={filter === f.status}
            onClick={() => setFilter(f.status)}
            className="kc-key kc-key--sm"
          >
            {f.label}
          </button>
        ))}
      </div>
      {notice && <Alert kind={notice.kind}>{notice.text}</Alert>}
      {data.items.length === 0 && (
        <p className="kc-caption kc-caption--body">{filter ? `No ${filter} notifications.` : 'Nothing sent yet.'}</p>
      )}
      <ul className="space-y-2">
        {data.items.map((o) => (
          <NotificationItem
            key={o.id}
            o={o}
            configuredChannel={data.channels[o.platform]}
            busy={busy === o.id}
            onResend={(repost) => void resend(o, repost)}
          />
        ))}
      </ul>
    </section>
  )
}

/** One outbox row: what it was, who or where it went to, what it was about, and what happened. */
function NotificationItem({
  o,
  configuredChannel,
  busy,
  onResend,
}: {
  o: OutboxItem
  configuredChannel: string
  busy: boolean
  onResend: (repost: boolean) => void
}) {
  const dm = o.kind === 'dm'
  const what = dm
    ? 'Direct message'
    : o.payload.repost
      ? 'New card (repost)'
      : o.payload.thread
        ? 'Card + thread reply'
        : 'Channel card'
  const notAnnounced = !dm && o.status === 'sent' && !!o.detail?.startsWith('Not posted')
  // The query returns the firing's current card, not this row's historical
  // destination. A pending repost instead targets the channel configured now.
  const pendingRepost = !dm && o.status === 'pending' && !!o.payload.repost
  const cardChannel = pendingRepost ? configuredChannel : (o.card_channel_id ?? configuredChannel)
  const destination = dm
    ? (o.recipient_name ?? (o.payload.user_id ? `user #${o.payload.user_id}` : 'unknown'))
    : `${PLATFORM[o.platform]} channel ${cardChannel || '(not set)'}` +
      (!pendingRepost && o.payload.thread && o.card_thread_id && o.platform === 'discord'
        ? `, thread ${o.card_thread_id}`
        : '')
  const message = dm ? o.payload.text : o.payload.thread
  const outcome =
    o.status === 'pending'
      ? o.attempts > 0
        ? `Will try again ${relative(o.next_attempt_at)}`
        : 'Waiting to send'
      : o.status === 'failed'
        ? 'Gave up'
        : o.detail
  return (
    <li className="kc-plate kc-plate--pad space-y-2">
      <div className="flex flex-wrap items-center gap-2">
        <span className={`kc-tag ${OUTBOX_STATUS[o.status]}`}>{o.status}</span>
        <span className="kc-label">{what}</span>
        <span className="kc-caption">
          {PLATFORM[o.platform]} · #{o.id}
          {o.payload.resend_of && ` · resend of #${o.payload.resend_of}`}
        </span>
        <span className="kc-caption ml-auto" title={new Date(o.created_at).toLocaleString()}>
          {relative(o.created_at)}
        </span>
      </div>
      <dl className="kc-caption kc-caption--body grid grid-cols-[auto_1fr] gap-x-3 gap-y-1">
        <dt className="kc-muted">{dm || pendingRepost ? 'To' : 'Current card'}</dt>
        <dd className="min-w-0 break-words text-[var(--ink)]">{destination}</dd>
        {o.payload.firing_id && (
          <>
            <dt className="kc-muted">About</dt>
            <dd className="min-w-0 break-words">
              <Link to={`/firings/${o.payload.firing_id}`} className="underline">
                {o.firing_title ?? `Firing #${o.payload.firing_id}`}
              </Link>
            </dd>
          </>
        )}
        {outcome && (
          <>
            <dt className="kc-muted">Result</dt>
            <dd className="min-w-0 break-words">{outcome}</dd>
          </>
        )}
      </dl>
      {message ? (
        <p className="kc-caption kc-caption--body whitespace-pre-wrap break-words border-l-2 border-[var(--rule)] pl-3">
          {message}
        </p>
      ) : (
        !dm && (
          <p className="kc-caption kc-caption--body">
            {o.payload.repost
              ? 'Posts a fresh card for the firing in the channel set now.'
              : 'Refreshes the firing’s card with its latest details.'}
          </p>
        )
      )}
      {o.last_error && (
        <p className="kc-warning break-words">
          {o.attempts} attempt{o.attempts === 1 ? '' : 's'}: {o.last_error}
        </p>
      )}
      {notAnnounced && (
        <p className="kc-caption kc-caption--body">
          Cards are only posted for announced firings: accepted, and not already full when accepted. Resending won’t
          change that.
        </p>
      )}
      {o.status !== 'pending' && (
        <div className="kc-keys">
          <button type="button" disabled={busy} onClick={() => onResend(false)} className="kc-key kc-key--sm">
            {dm ? 'Send again' : o.payload.thread ? 'Resend card + reply' : 'Update card again'}
          </button>
          {!dm && (
            <button type="button" disabled={busy} onClick={() => onResend(true)} className="kc-key kc-key--sm">
              Post as new card
            </button>
          )}
        </div>
      )}
    </li>
  )
}

/** /admin/users: admins toggle admin access. */
export function AdminUsersPage() {
  const { me, refresh } = useSession()
  const { data, error, setData } = useLoad(listUsers, [])
  const [busy, setBusy] = useState<number | null>(null)
  const [err, setErr] = useState<string | null>(null)
  const [query, setQuery] = useState('')

  if (!me || !me.roles.admin) return <Navigate to="/" replace />
  if (error) return <Alert kind="error">{error}</Alert>
  if (!data) return <PageSpinner />

  async function toggle(u: AdminUser, patch: { admin: boolean }) {
    setBusy(u.id)
    setErr(null)
    try {
      await updateUser(u.id, patch)
      setData(data!.map((x) => (x.id === u.id ? { ...x, is_admin: patch.admin } : x)))
      if (u.id === me!.id) await refresh()
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy(null)
    }
  }

  async function signOut(u: AdminUser) {
    if (!window.confirm(`Sign ${u.display_name} out on all their devices?`)) return
    setBusy(u.id)
    setErr(null)
    try {
      await signOutUser(u.id)
      if (u.id === me!.id) await refresh()
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy(null)
    }
  }

  const q = query.trim().toLowerCase()
  const users = q ? data.filter((u) => u.display_name.toLowerCase().includes(q)) : data

  return (
    <div className="space-y-4">
      <Link to="/admin" className="kc-back">
        ← Admin
      </Link>
      <h1 className="kc-title">People</h1>
      <p className="kc-caption kc-caption--body">
        Admins can manage studio settings and other admins. Kiln masters come from the Kiln Master role in Discord.
        People who leave the Discord server or Slack workspace are signed out automatically within about an hour.
      </p>
      <input
        type="search"
        value={query}
        onChange={(e) => setQuery(e.target.value)}
        placeholder="Search names"
        className="kc-input"
      />
      {err && <Alert kind="error">{err}</Alert>}
      <ul className="space-y-3">
        {users.map((u) => (
          <li key={u.id} className="kc-plate kc-plate--pad space-y-3">
            <div className="flex items-center gap-3">
              {u.avatar_url && <img src={u.avatar_url} alt="" className="kc-avatar size-10" />}
              <div className="min-w-0">
                <p className="kc-label kc-label--lg truncate">{u.display_name}</p>
                <p className="kc-caption kc-caption--body">
                  {u.community === 'artlab' ? 'ArtLab · Discord' : 'BMS · Slack'} · last seen {relative(u.last_login_at)}
                  {u.is_kiln_master && ' · Kiln master'}
                </p>
              </div>
            </div>
            <div className="kc-keys">
              <Toggle
                label="Admin"
                on={u.is_admin}
                disabled={busy === u.id || u.id === me.id}
                onChange={(v) => toggle(u, { admin: v })}
              />
              <button
                type="button"
                disabled={busy === u.id}
                onClick={() => signOut(u)}
                className="kc-key kc-key--sm"
              >
                Sign out
              </button>
            </div>
          </li>
        ))}
      </ul>
    </div>
  )
}

function Toggle({ label, on, disabled, onChange }: { label: string; on: boolean; disabled?: boolean; onChange: (v: boolean) => void }) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={on}
      disabled={disabled}
      onClick={() => onChange(!on)}
      className={`kc-key kc-key--sm${on ? ' kc-key--selected' : ''}`}
    >
      {on ? '✓ ' : ''}
      {label}
    </button>
  )
}
