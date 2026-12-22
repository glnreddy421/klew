import { describe, expect, it } from 'vitest'
import { tileColumns, tilePages } from './homeTiles.js'

const ctx = (n) => Array.from({ length: n }, (_, i) => ({ name: `c${i}` }))

describe('home tiles', () => {
  it('uses up to 3 columns, 4 past six contexts', () => {
    expect(tileColumns(2)).toBe(2)
    expect(tileColumns(6)).toBe(3)
    expect(tileColumns(7)).toBe(4)
    expect(tileColumns(40)).toBe(4)
  })

  it('drops columns when the space is narrow', () => {
    expect(tileColumns(40, 1100)).toBe(4)
    expect(tileColumns(40, 900)).toBe(3)
    expect(tileColumns(40, 500)).toBe(1)
  })

  it('keeps up to two rows on one page', () => {
    expect(tilePages(ctx(6))).toHaveLength(1)
    expect(tilePages(ctx(8))).toHaveLength(1)
  })

  it('keeps at least six tiles on a page when columns are few', () => {
    expect(tilePages(ctx(3), 1)).toHaveLength(1)
    expect(tilePages(ctx(7), 1).map((p) => p.length)).toEqual([6, 1])
  })

  it('pages two rows at a time in order', () => {
    const pages = tilePages(ctx(19))
    expect(pages.map((p) => p.length)).toEqual([8, 8, 3])
    expect(pages[1][0].name).toBe('c8')
  })
})
