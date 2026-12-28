import { describe, expect, it } from 'vitest'
import {
  allBrowseScope,
  browseDraftToScope,
  browseScopeIncludes,
  browseScopeToDraft,
  browseScopesEqual,
  multiBrowseScope,
  singleBrowseScope,
} from './browseScope.js'

describe('browse scope draft (namespace picker)', () => {
  it('apply multi-select without flipping to all', () => {
    const draft = { mode: 'multi', selected: new Set(['a', 'b', 'c']) }
    const scope = browseDraftToScope(draft)
    expect(scope.mode).toBe('multi')
    expect(scope.namespaces).toEqual(['a', 'b', 'c'])
  })

  it('explicit all mode only via draft.mode', () => {
    const draft = browseScopeToDraft(multiBrowseScope(['a', 'b']), ['a', 'b', 'c'])
    expect(draft.mode).toBe('multi')
    const allDraft = { mode: 'all', selected: new Set(['a', 'b', 'c']) }
    expect(browseDraftToScope(allDraft).mode).toBe('all')
  })

  it('scopes stay equal across representation', () => {
    expect(browseScopesEqual(
      singleBrowseScope('prod'),
      singleBrowseScope('prod'),
    )).toBe(true)
    expect(browseScopesEqual(
      multiBrowseScope(['a', 'b']),
      multiBrowseScope(['b', 'a']),
    )).toBe(true)
  })
})

describe('browseScopeIncludes', () => {
  it('knows which namespaces a scope lists', () => {
    expect(browseScopeIncludes(allBrowseScope(), 'shop')).toBe(true)
    expect(browseScopeIncludes(multiBrowseScope(['shop', 'pay']), 'pay')).toBe(true)
    expect(browseScopeIncludes(singleBrowseScope('shop'), 'pay')).toBe(false)
  })
})
