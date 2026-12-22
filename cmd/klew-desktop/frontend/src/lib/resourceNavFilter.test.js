import { describe, expect, it } from 'vitest'
import { filterCategoriesForNav, filterHiddenGroups, isResourceNavFilterActive } from './resourceNavFilter.js'

const kind = (kind, extra = {}) => ({ kind, resourceId: kind.toLowerCase(), discovered: true, builtin: true, ...extra })

const cats = [
  { id: 'workloads', kinds: [kind('Pods'), kind('ReplicationControllers', { legacy: true })] },
  { id: 'network', kinds: [kind('Endpoints', { legacy: true })] },
  { id: 'storage', kinds: [kind('VolumeAttributesClasses', { discovered: false })] },
  { id: 'custom', kinds: [kind('Widgets', { builtin: false }), kind('Gadgets', { builtin: false })] },
]

const ids = (out) => out.map((c) => c.id)
const kinds = (out, id) => out.find((c) => c.id === id)?.kinds.map((k) => k.kind)

describe('filterCategoriesForNav', () => {
  it('returns everything when no filter is on', () => {
    expect(filterCategoriesForNav(cats, {})).toBe(cats)
    expect(isResourceNavFilterActive({ hiddenGroups: [] })).toBe(false)
  })

  it('hides legacy kinds and drops categories left empty', () => {
    const out = filterCategoriesForNav(cats, { hideLegacy: true })
    expect(kinds(out, 'workloads')).toEqual(['Pods'])
    expect(ids(out)).not.toContain('network')
  })

  it('hides built-in kinds the cluster does not serve', () => {
    expect(ids(filterCategoriesForNav(cats, { hideUnavailable: true }))).not.toContain('storage')
  })

  it('hides custom resources', () => {
    expect(ids(filterCategoriesForNav(cats, { hideCustom: true }))).not.toContain('custom')
  })

  it('keeps the selected kind and categories with an overview page', () => {
    const out = filterCategoriesForNav(cats, { hideCustom: true }, 'widgets')
    expect(kinds(out, 'custom')).toEqual(['Widgets'])
    const only = filterCategoriesForNav([{ id: 'workloads', kinds: [kind('RC', { legacy: true })] }], { hideLegacy: true })
    expect(only).toEqual([{ id: 'workloads', kinds: [] }])
  })

  it('hides the groups the user turned off', () => {
    const filter = { hiddenGroups: ['network', 'storage'] }
    expect(isResourceNavFilterActive(filter)).toBe(true)
    expect(ids(filterCategoriesForNav(cats, filter))).toEqual(['workloads', 'custom'])
  })

  it('keeps a hidden group while something in it is selected', () => {
    expect(ids(filterHiddenGroups(cats, { hiddenGroups: ['network'] }, 'network'))).toContain('network')
    expect(ids(filterCategoriesForNav(cats, { hiddenGroups: ['network'] }, null, 'network'))).toContain('network')
  })
})
