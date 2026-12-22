import { describe, expect, it } from 'vitest'
import {
  addContextTab,
  closeContextTab,
  MAX_CONTEXT_TABS,
  contextEnvTag,
  groupContextsForSwitcher,
  touchRecentContext,
  normalizeContextTabs,
  pruneContextTabs,
} from './contextTabs.js'

describe('contextTabs', () => {
  it('normalizes: trims, dedupes, drops blanks', () => {
    expect(normalizeContextTabs([' a ', 'b', 'a', '', null])).toEqual(['a', 'b'])
    expect(normalizeContextTabs('nope')).toEqual([])
  })

  it('adds at the end once', () => {
    expect(addContextTab(['a'], 'b')).toEqual(['a', 'b'])
    expect(addContextTab(['a', 'b'], 'a')).toEqual(['a', 'b'])
  })

  it('drops the oldest tab when full, never the kept one', () => {
    const full = Array.from({ length: MAX_CONTEXT_TABS }, (_, i) => `c${i}`)
    const next = addContextTab(full, 'new', { keep: 'c0' })
    expect(next).toHaveLength(MAX_CONTEXT_TABS)
    expect(next).toContain('c0')
    expect(next).not.toContain('c1')
    expect(next.at(-1)).toBe('new')
  })

  it('closing the active tab picks the right neighbour, then the left', () => {
    expect(closeContextTab(['a', 'b', 'c'], 'b', 'b')).toEqual({ tabs: ['a', 'c'], next: 'c' })
    expect(closeContextTab(['a', 'b', 'c'], 'c', 'c')).toEqual({ tabs: ['a', 'b'], next: 'b' })
    expect(closeContextTab(['a'], 'a', 'a')).toEqual({ tabs: [], next: '' })
  })

  it('closing a background tab keeps the active one', () => {
    expect(closeContextTab(['a', 'b'], 'a', 'b')).toEqual({ tabs: ['b'], next: '' })
  })

  it('prunes contexts that left kubeconfig', () => {
    expect(pruneContextTabs(['a', 'gone', 'b'], ['a', 'b'])).toEqual(['a', 'b'])
    expect(pruneContextTabs(['a'], [])).toEqual(['a'])
  })
})

describe('recent contexts', () => {
  it('moves the used context to the front', () => {
    expect(touchRecentContext(['a', 'b', 'c'], 'c')).toEqual(['c', 'a', 'b'])
    expect(touchRecentContext([], 'a')).toEqual(['a'])
    expect(touchRecentContext(['a'], '')).toEqual(['a'])
  })
})

describe('contextEnvTag', () => {
  it('prefers prod over other environment tags', () => {
    expect(contextEnvTag(['dev', 'Prod'])).toEqual({ tag: 'Prod', tone: 'prod' })
  })

  it('maps staging and dev words', () => {
    expect(contextEnvTag(['team-a', 'staging'])).toEqual({ tag: 'staging', tone: 'stage' })
    expect(contextEnvTag(['local'])).toEqual({ tag: 'local', tone: 'dev' })
  })

  it('returns null without an environment tag', () => {
    expect(contextEnvTag(['red', 'team-a'])).toBeNull()
    expect(contextEnvTag(undefined)).toBeNull()
  })
})

describe('groupContextsForSwitcher', () => {
  const ctx = (...names) => names.map((name) => ({ name }))

  it('puts favorites, then recent, then the rest by environment', () => {
    const out = groupContextsForSwitcher(ctx('a', 'b', 'c', 'd', 'e'), {
      favorites: ['c'],
      recent: ['c', 'e'],
      tags: { a: ['dev'], b: ['prod'], d: ['team'] },
    })
    expect(out.map((s) => [s.id, s.items.map((c) => c.name)])).toEqual([
      ['favorites', ['c']],
      ['recent', ['e']],
      ['all', ['b', 'a', 'd']],
    ])
  })

  it('has one untitled section when nothing is starred or recent', () => {
    const out = groupContextsForSwitcher(ctx('b', 'a'))
    expect(out).toEqual([{ id: 'all', title: '', items: [{ name: 'a' }, { name: 'b' }] }])
  })

  it('ignores names that are not contexts', () => {
    const out = groupContextsForSwitcher(ctx('a'), { favorites: ['gone'], recent: ['gone'] })
    expect(out.map((s) => s.id)).toEqual(['all'])
  })
})

describe('context tabs', () => {
  it('adds the current context after the pins when it is not pinned', async () => {
    const { contextTabsFor } = await import('./contextTabs.js')
    expect(contextTabsFor(['a', 'b'], 'c')).toEqual(['a', 'b', 'c'])
    expect(contextTabsFor(['a', 'b'], 'a')).toEqual(['a', 'b'])
    expect(contextTabsFor([], '')).toEqual([])
  })

  it('lands on the neighbouring tab after closing the current one', async () => {
    const { contextAfterClose } = await import('./contextTabs.js')
    expect(contextAfterClose(['a', 'b', 'c'], 'b')).toBe('c')
    expect(contextAfterClose(['a', 'b', 'c'], 'c')).toBe('b')
    expect(contextAfterClose(['a'], 'a', ['a', 'x'])).toBe('x')
    expect(contextAfterClose(['a'], 'a', [])).toBe('')
  })

  it('scores search matches on name or display name', async () => {
    const { contextQueryScore } = await import('./contextTabs.js')
    expect(contextQueryScore('', 'kind-klew-a')).toBe(3)
    expect(contextQueryScore('kind', 'kind-klew-a')).toBe(3)
    expect(contextQueryScore('klew', 'kind-klew-a')).toBe(2)
    expect(contextQueryScore('kka', 'kind-klew-a')).toBe(1)
    expect(contextQueryScore('stag', 'docker-desktop', 'Docker-desktop-staging01')).toBe(2)
    expect(contextQueryScore('zz', 'kind-klew-a')).toBe(0)
  })
})
