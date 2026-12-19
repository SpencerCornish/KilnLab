import { describe, expect, it } from 'vitest'
import { fill, linksIn, parseCopy, placeholders } from './format'

describe('fill', () => {
  it('replaces known placeholders and leaves unknown ones', () => {
    expect(fill('{min_notice_hours}h or {nope}', { min_notice_hours: 48 })).toBe('48h or {nope}')
  })
  it('lists placeholders', () => {
    expect(placeholders('a {x_y} b {z}')).toEqual(['x_y', 'z'])
  })
})

describe('parseCopy', () => {
  it('splits paragraphs and lists', () => {
    const b = parseCopy('One.\nStill one.\n\n- a\n- b\n\nTwo.')
    expect(b.map((x) => x.t)).toEqual(['p', 'ul', 'p'])
    expect(b[1]).toMatchObject({ t: 'ul', items: [[{ t: 'text', text: 'a' }], [{ t: 'text', text: 'b' }]] })
  })
  it('parses bold and in-app links, not external ones', () => {
    const [p] = parseCopy('Go **now** to [help](/help#faq) or [x](https://evil.example)')
    expect(p).toMatchObject({ t: 'p' })
    const kinds = (p as { inline: { t: string }[] }).inline.map((i) => i.t)
    expect(kinds).toEqual(['text', 'bold', 'text', 'link', 'text'])
    expect(linksIn('[a](/help#faq) [b](https://evil.example)')).toEqual(['/help#faq'])
  })
})
