/**
 * Sidebar filter for the Resources explorer. Uses only what discovery already
 * knows about each kind (no extra cluster calls). Display choice, kept in
 * localStorage.
 */
import { useSyncExternalStore } from 'react'
import { isUnavailable } from './resourceCatalog.js'
import { categorySupportsOverview } from './resourceNavigation.js'

const KEY = 'klew.resourceNavFilter'
export const RESOURCE_NAV_FILTER_KEYS = ['hideLegacy', 'hideUnavailable', 'hideCustom']
const DEFAULT = Object.freeze({ hideLegacy: false, hideUnavailable: false, hideCustom: false, hiddenGroups: [] })

function read() {
  try {
    const v = JSON.parse(globalThis.localStorage?.getItem(KEY) || 'null')
    const flags = Object.fromEntries(RESOURCE_NAV_FILTER_KEYS.map((k) => [k, Boolean(v?.[k])]))
    const hiddenGroups = Array.isArray(v?.hiddenGroups)
      ? v.hiddenGroups.filter((id) => typeof id === 'string')
      : []
    return { ...flags, hiddenGroups }
  } catch {
    return { ...DEFAULT }
  }
}

let current = read()
const listeners = new Set()

export function getResourceNavFilter() {
  return current
}

export function setResourceNavFilter(patch) {
  current = { ...current, ...patch }
  try {
    globalThis.localStorage?.setItem(KEY, JSON.stringify(current))
  } catch {
    // storage unavailable: keep the choice for this session only
  }
  listeners.forEach((fn) => fn())
}

function subscribe(fn) {
  listeners.add(fn)
  return () => listeners.delete(fn)
}

export function useResourceNavFilter() {
  return useSyncExternalStore(subscribe, getResourceNavFilter, getResourceNavFilter)
}

export function isResourceNavFilterActive(filter) {
  return RESOURCE_NAV_FILTER_KEYS.some((k) => Boolean(filter?.[k])) || (filter?.hiddenGroups?.length ?? 0) > 0
}

/** Shows or hides one sidebar group (Workloads, Network, …). */
export function setResourceNavGroupHidden(groupId, hidden) {
  const set = new Set(current.hiddenGroups || [])
  if (hidden) set.add(groupId)
  else set.delete(groupId)
  setResourceNavFilter({ hiddenGroups: [...set] })
}

export function resetResourceNavFilter() {
  setResourceNavFilter({ ...DEFAULT, hiddenGroups: [] })
}

/** Groups the user chose to hide; the group holding the current selection stays. */
export function filterHiddenGroups(categories, filter, keepGroupId = null) {
  const hidden = new Set(filter?.hiddenGroups || [])
  if (!hidden.size) return categories || []
  return (categories || []).filter((c) => c.id === keepGroupId || !hidden.has(c.id))
}

/**
 * Drops hidden groups and the kinds the filter hides. The selected kind and its
 * group always stay, and so does a category with an Overview page; other
 * categories left empty are dropped.
 */
export function filterCategoriesForNav(categories, filter, keepKey = null, keepGroupId = null) {
  if (!isResourceNavFilterActive(filter)) return categories || []
  const out = []
  for (const cat of filterHiddenGroups(categories, filter, keepGroupId)) {
    const kinds = (cat.kinds || []).filter((k) => {
      if (keepKey && (k.resourceId || k.kind) === keepKey) return true
      if (filter.hideLegacy && k.legacy) return false
      if (filter.hideUnavailable && isUnavailable(k)) return false
      if (filter.hideCustom && k.builtin === false) return false
      return true
    })
    if (kinds.length || categorySupportsOverview(cat.id)) out.push({ ...cat, kinds })
  }
  return out
}
