import { Link } from 'react-router'
import { fill, parseCopy, type CopyVars, type Inline } from './format'

function Inlines({ items }: { items: Inline[] }) {
  return items.map((n, i) =>
    n.t === 'bold' ? (
      <strong key={i}>{n.text}</strong>
    ) : n.t === 'link' ? (
      <Link key={i} to={n.href} className="underline">
        {n.text}
      </Link>
    ) : (
      <span key={i}>{n.text}</span>
    ),
  )
}

/** Renders a copy string (paragraphs, lists, bold, in-app links) with {placeholders} filled from vars. */
export function Copy({ text, vars = {}, className }: { text: string; vars?: CopyVars; className?: string }) {
  return (
    <div className={className ?? 'space-y-3'}>
      {parseCopy(fill(text, vars)).map((b, i) =>
        b.t === 'ul' ? (
          <ul key={i} className="list-disc space-y-1 pl-5">
            {b.items.map((it, j) => (
              <li key={j}>
                <Inlines items={it} />
              </li>
            ))}
          </ul>
        ) : (
          <p key={i}>
            <Inlines items={b.inline} />
          </p>
        ),
      )}
    </div>
  )
}

/** One-line copy: placeholders filled, markup left as plain text. */
export function copyLine(text: string, vars: CopyVars = {}): string {
  return fill(text, vars)
}
