import { useMemo } from 'react'
import { addDays, format } from 'date-fns'
import { STATUS_LABELS, firingTitle } from './firing'
import { parseDay, shiftDay, todayIn } from '../lib/time'
import type { PublicBlackout, PublicFiring } from '../lib/types'

const WEEKDAYS = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat']
const MAX_MARKS = 4

const cap = (s: string) => s.charAt(0).toUpperCase() + s.slice(1)
const publicStatus = (f: PublicFiring) =>
  f.full ? 'Full' : f.status === 'on_hold' ? 'Waiting for more work' : STATUS_LABELS[f.status]

interface UpcomingCalendarProps {
  timezone: string
  daysAhead: number
  firings: PublicFiring[]
  blackouts: PublicBlackout[]
}

/**
 * Read-only month grid for the public page: firings are dots on their booked
 * day, the day after each firing is shaded as its cooling / unload day (D64),
 * and blackout days are hatched. Nothing in the grid is a link; the firing
 * cards below carry the actions.
 */
export function UpcomingCalendar({ timezone, daysAhead, firings, blackouts }: UpcomingCalendarProps) {
  const today = todayIn(timezone)
  const firstDay = parseDay(today)
  const lastDay = addDays(firstDay, daysAhead)

  const months: Date[] = []
  for (let m = new Date(firstDay.getFullYear(), firstDay.getMonth(), 1); m <= lastDay; m = new Date(m.getFullYear(), m.getMonth() + 1, 1)) {
    months.push(m)
  }

  const firingsByDay = useMemo(() => {
    const byDay = new Map<string, PublicFiring[]>()
    for (const f of firings) {
      const list = byDay.get(f.scheduled_date)
      if (list) list.push(f)
      else byDay.set(f.scheduled_date, [f])
    }
    return byDay
  }, [firings])

  // A firing books its day and the next to cool and unload (D64).
  const coolingByDay = useMemo(() => {
    const byDay = new Map<string, PublicFiring[]>()
    for (const f of firings) {
      const key = shiftDay(f.scheduled_date, 1)
      const list = byDay.get(key)
      if (list) list.push(f)
      else byDay.set(key, [f])
    }
    return byDay
  }, [firings])

  const blackoutsByDay = useMemo(() => {
    const byDay = new Map<string, PublicBlackout[]>()
    for (const b of blackouts) {
      if (b.end_date < b.start_date) continue
      for (let d = parseDay(b.start_date); format(d, 'yyyy-MM-dd') <= b.end_date; d = addDays(d, 1)) {
        const key = format(d, 'yyyy-MM-dd')
        const list = byDay.get(key)
        if (list) list.push(b)
        else byDay.set(key, [b])
      }
    }
    return byDay
  }, [blackouts])

  return (
    <details className="kc-plate kc-plate--pad">
      <summary className="kc-title kc-title--sm cursor-pointer">
        Firing calendar <span className="kc-caption kc-caption--body">next {daysAhead} days</span>
      </summary>
      <div className="mt-4 space-y-4">
        <div className="space-y-6">
          {months.map((month) => (
            <MonthGrid
              key={format(month, 'yyyy-MM')}
              month={month}
              today={today}
              firingsByDay={firingsByDay}
              coolingByDay={coolingByDay}
              blackoutsByDay={blackoutsByDay}
            />
          ))}
        </div>

        <div className="kc-calendar__legend">
          <span>
            <span className="kc-calendar__legend-swatch kc-calendar__legend-swatch--firing" aria-hidden /> Firing · cone
          </span>
          <span>
            <span className="kc-calendar__legend-swatch kc-calendar__legend-swatch--cooling" aria-hidden /> Cooling / unload day
          </span>
          <span>
            <span className="kc-calendar__legend-swatch kc-calendar__legend-swatch--blackout" aria-hidden /> Blackout
          </span>
        </div>
      </div>
    </details>
  )
}

function MonthGrid({
  month,
  today,
  firingsByDay,
  coolingByDay,
  blackoutsByDay,
}: {
  month: Date
  today: string
  firingsByDay: Map<string, PublicFiring[]>
  coolingByDay: Map<string, PublicFiring[]>
  blackoutsByDay: Map<string, PublicBlackout[]>
}) {
  const year = month.getFullYear()
  const monthIndex = month.getMonth()
  const offset = new Date(year, monthIndex, 1).getDay()
  const daysInMonth = new Date(year, monthIndex + 1, 0).getDate()

  const weeks: Date[][] = []
  for (let start = 1 - offset; start <= daysInMonth; start += 7) {
    const week: Date[] = []
    for (let i = 0; i < 7; i++) week.push(new Date(year, monthIndex, start + i))
    weeks.push(week)
  }

  return (
    <table className="kc-calendar">
      <caption>{format(month, 'MMMM yyyy')}</caption>
      <thead>
        <tr>
          {WEEKDAYS.map((day) => (
            <th key={day} scope="col">
              {day}
            </th>
          ))}
        </tr>
      </thead>
      <tbody>
        {weeks.map((week) => (
          <tr key={week[0]?.toISOString()}>
            {week.map((day) => {
              const ymd = format(day, 'yyyy-MM-dd')
              const inMonth = day.getMonth() === monthIndex
              // Adjacent-month days are only context; their own month grid has
              // the markers, so a firing never shows twice.
              const dayFirings = inMonth ? (firingsByDay.get(ymd) ?? []) : []
              const dayBlackouts = inMonth ? (blackoutsByDay.get(ymd) ?? []) : []
              const dayCooling = inMonth ? (coolingByDay.get(ymd) ?? []) : []
              const hasTip = dayBlackouts.length > 0 || dayCooling.length > 0
              const dow = day.getDay()
              // Anchor each tooltip inward on the weekend columns so it stays on screen.
              const tooltipAlign = dow <= 1 ? 'start' : dow >= 5 ? 'end' : 'middle'
              const parts = [format(day, 'EEEE, MMMM d')]
              if (dayFirings.length > 0) parts.push(`${dayFirings.length} ${dayFirings.length === 1 ? 'firing' : 'firings'}`)
              const blackoutNote = dayBlackouts
                .map((b) => [b.kiln_name, b.reason].filter(Boolean).join(' · '))
                .filter(Boolean)
                .join('; ')
              if (dayBlackouts.length > 0) parts.push(blackoutNote ? `kiln blackout: ${blackoutNote}` : 'kiln blackout')
              if (dayCooling.length > 0) parts.push(`cooling / unload day for ${dayCooling.map(firingTitle).join(', ')}`)
              return (
                <td
                  key={ymd}
                  className={`${inMonth ? '' : 'is-outside'}${ymd === today ? ' is-today' : ''}`.trim() || undefined}
                  data-blackout={dayBlackouts.length > 0 ? 'true' : undefined}
                  data-cooling={dayCooling.length > 0 ? 'true' : undefined}
                  data-align={hasTip ? tooltipAlign : undefined}
                  tabIndex={hasTip ? 0 : undefined}
                >
                  <div className="kc-calendar__day">
                    <span className="kc-calendar__num" aria-hidden>
                      {day.getDate()}
                    </span>
                    <span className="sr-only">{parts.join(', ')}</span>
                    {dayFirings.length > 0 && (
                      <span className="kc-calendar__marks">
                        {dayFirings.slice(0, MAX_MARKS).map((f) => {
                          const inKiln = f.status === 'firing' || f.status === 'cooling'
                          const detail = inKiln
                            ? 'In the kiln now'
                            : `${f.participant_count} ${f.participant_count === 1 ? 'participant' : 'participants'} · ${f.room_left_pct}% room left`
                          return (
                            <span
                              key={f.id}
                              className="kc-calendar__firing"
                              data-status={f.status}
                              data-align={tooltipAlign}
                              role="img"
                              tabIndex={0}
                              aria-label={`${firingTitle(f)}, cone ${f.cone}, ${publicStatus(f)}, ${detail}`}
                            >
                              {f.cone}
                              <span className="kc-calendar__tip" aria-hidden>
                                <span className="kc-calendar__tip-title">{firingTitle(f)}</span>
                                <span className="kc-calendar__tip-line">
                                  Cone {f.cone} · {cap(f.firing_type)}
                                </span>
                                <span className="kc-calendar__tip-line">{publicStatus(f)}</span>
                                <span className="kc-calendar__tip-line">{detail}</span>
                              </span>
                            </span>
                          )
                        })}
                        {dayFirings.length > MAX_MARKS && (
                          <span className="kc-calendar__more">+{dayFirings.length - MAX_MARKS}</span>
                        )}
                      </span>
                    )}
                  </div>
                  {hasTip && (
                    <span className="kc-calendar__tip" aria-hidden>
                      {dayBlackouts.length > 0 && (
                        <>
                          <span className="kc-calendar__tip-title">Kiln blackout</span>
                          {dayBlackouts.map((b) => {
                            const what = [b.kiln_name, b.reason].filter(Boolean).join(' · ')
                            return (
                              <span key={b.id} className="kc-calendar__tip-line">
                                {what || 'No reason given'}
                              </span>
                            )
                          })}
                          <span className="kc-calendar__tip-line kc-calendar__tip-sub">No new firings can be booked</span>
                        </>
                      )}
                      {dayCooling.length > 0 && (
                        <>
                          <span className="kc-calendar__tip-title">Cooling / unload day</span>
                          {dayCooling.map((f) => (
                            <span key={f.id} className="kc-calendar__tip-line">
                              {[firingTitle(f), f.kiln_name].filter(Boolean).join(' · ')}
                            </span>
                          ))}
                          <span className="kc-calendar__tip-line kc-calendar__tip-sub">
                            The kiln cools the day after a firing, so it can't start another
                          </span>
                        </>
                      )}
                    </span>
                  )}
                </td>
              )
            })}
          </tr>
        ))}
      </tbody>
    </table>
  )
}
