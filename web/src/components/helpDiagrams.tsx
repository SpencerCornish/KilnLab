// Small diagrams for /help, drawn with Kiln Control styles. Every label comes from copy/help.ts (`diagrams`,
// `statusGuide`), so wording is edited there.
import { Fragment } from 'react'
import { Copy } from '../copy/Copy'
import { fill, type CopyVars } from '../copy/format'
import { diagrams, statusGuide } from '../copy/help'
import { StatusBadge } from './firing'

type Step = { title: string; note: string }

/** Boxes left to right with a joiner between each, e.g. → or +. */
export function Steps({ steps, joiners }: { steps: readonly Step[]; joiners?: readonly string[] }) {
  return (
    <figure className="kc-diagram kc-steps">
      {steps.map((s, i) => (
        <Fragment key={s.title}>
          {i > 0 && (
            <span className="kc-steps__join" aria-hidden>
              {joiners?.[i - 1] ?? '→'}
            </span>
          )}
          <div className="kc-steps__step">
            <span className="kc-steps__title">{s.title}</span>
            <span className="kc-steps__note">{s.note}</span>
          </div>
        </Fragment>
      ))}
    </figure>
  )
}

/** The life of a firing: main path top to bottom, side exits branching off to the right. */
export function Lifecycle({ vars }: { vars: CopyVars }) {
  return (
    <figure className="kc-diagram">
      <ol className="kc-life">
        {statusGuide.map((s) => (
          <li key={s.status} className={s.branch ? 'kc-life__branch' : 'kc-life__step'}>
            <StatusBadge status={s.status} label={s.status === 'on_hold' ? 'Waiting for more work' : undefined} />
            <Copy text={s.text} vars={vars} className="kc-life__text" />
          </li>
        ))}
      </ol>
    </figure>
  )
}

/** Four days on one kiln: a firing day, its cooling day, the next free day, and a blackout. */
export function KilnDays() {
  const d = diagrams.kilnDays
  const cells = [
    { kind: 'fire', label: d.fire },
    { kind: 'cool', label: d.cool },
    { kind: 'next', label: d.next },
    { kind: 'blackout', label: d.blackout },
  ]
  return (
    <figure className="kc-diagram kc-days">
      {cells.map((c, i) => (
        <div key={c.kind} className="kc-days__day" data-kind={c.kind}>
          <span className="kc-days__name">{d.days[i]}</span>
          {c.kind === 'fire' && <span className="kc-days__chip" aria-hidden />}
          <span className="kc-days__label">{c.label}</span>
        </div>
      ))}
    </figure>
  )
}

/** A kiln with four shelves, the bottom one holding your work. */
export function ShareKiln({ vars }: { vars: CopyVars }) {
  return (
    <figure className="kc-diagram kc-share">
      <div className="kc-share__kiln" aria-hidden>
        {[3, 2, 1, 0].map((n) => (
          <div key={n} className="kc-share__shelf" data-yours={n === 0 ? 'true' : undefined}>
            {n === 0 && diagrams.share.yours}
          </div>
        ))}
      </div>
      <Copy text={diagrams.share.caption} vars={vars} className="kc-share__caption" />
    </figure>
  )
}

/** A kiln master's firing day, as a timeline. */
export function KmDay({ vars }: { vars: CopyVars }) {
  return (
    <figure className="kc-diagram">
      <ol className="kc-timeline">
        {diagrams.kmDay.map((s) => (
          <li key={s.what}>
            <span className="kc-timeline__when">{fill(s.when, vars)}</span>
            <span className="kc-timeline__what">{fill(s.what, vars)}</span>
          </li>
        ))}
      </ol>
    </figure>
  )
}
