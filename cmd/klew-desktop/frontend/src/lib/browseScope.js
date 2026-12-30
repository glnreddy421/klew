/** Cluster scope — Resources browse and Investigate use separate pickers in the UI. */

export const BROWSE_ALL_NAMESPACES = '*'

export function singleBrowseScope(namespace) {
  const ns = String(namespace || '').trim()
  return ns ? { mode: 'single', namespace: ns, namespaces: [] } : { mode: 'single', namespace: '', namespaces: [] }
}

export function allBrowseScope() {
  return { mode: 'all', namespace: BROWSE_ALL_NAMESPACES, namespaces: [] }
}

export function multiBrowseScope(namespaces) {
  const list = [...new Set((namespaces || []).map((n) => String(n).trim()).filter(Boolean))]
  return { mode: 'multi', namespace: '', namespaces: list }
}

export function normalizeBrowseScope(raw) {
  if (!raw) return singleBrowseScope('')
  if (raw === BROWSE_ALL_NAMESPACES) return allBrowseScope()
  if (typeof raw === 'string') return singleBrowseScope(raw)
  if (raw.mode === 'all') return allBrowseScope()
  if (raw.mode === 'multi') return multiBrowseScope(raw.namespaces)
  return singleBrowseScope(raw.namespace)
}

/** Whether browsing scope lists objects of namespace. */
export function browseScopeIncludes(scope, namespace) {
  const s = normalizeBrowseScope(scope)
  if (s.mode === 'all') return true
  if (s.mode === 'multi') return s.namespaces.includes(namespace)
  return s.namespace === namespace
}

export function browseScopeLabel(scope, { namespaces = [] } = {}) {
  const nsList = Array.isArray(namespaces) ? namespaces : []
  const s = normalizeBrowseScope(scope)
  if (s.mode === 'all') return 'All namespaces'
  if (s.mode === 'multi') {
    const n = s.namespaces.length
    if (n === 0) return 'Select namespaces'
    if (n === 1) return s.namespaces[0]
    return `${n} namespaces`
  }
  return s.namespace || (nsList[0] || 'Namespace')
}

export function browseScopeApiParams(scope) {
  const s = normalizeBrowseScope(scope)
  if (s.mode === 'all') {
    return { namespace: '', allNamespaces: true, namespaces: [] }
  }
  if (s.mode === 'multi') {
    return { namespace: '', allNamespaces: false, namespaces: s.namespaces }
  }
  return { namespace: s.namespace, allNamespaces: false, namespaces: [] }
}

export function scopeSupportsInvestigate(scope) {
  const s = normalizeInvestigationScope(scope)
  return Boolean(s.namespace)
}

/** Investigation is strictly single-namespace. Coerces all/multi to one namespace. */
export function normalizeInvestigationScope(raw, { fallbackNamespace = '' } = {}) {
  const s = normalizeBrowseScope(raw)
  if (s.mode === 'single' && s.namespace) return s
  if (s.mode === 'multi') {
    const ns = s.namespaces.find(Boolean) || ''
    if (ns) return singleBrowseScope(ns)
  }
  const fb = String(fallbackNamespace || '').trim()
  return singleBrowseScope(fb)
}

/** Namespace scope locked on Resources for the duration of an investigation session. */
export function investigationLockScope(investigationScope, sessionNs = '') {
  const s = normalizeInvestigationScope(investigationScope, { fallbackNamespace: sessionNs })
  return singleBrowseScope(sessionNs || s.namespace)
}

/** Namespace for a live investigation session derived from scope and optional matches. */
export function investigationNamespace(scope, matches = []) {
  const s = normalizeInvestigationScope(scope)
  if (s.namespace) return s.namespace
  const fromMatches = [...new Set((matches || []).map((m) => m.ref?.namespace).filter(Boolean))]
  if (fromMatches.length === 1) return fromMatches[0]
  if (fromMatches.length > 0) return fromMatches[0]
  return ''
}

export function discoverOptionsFromScope(scope, base = {}) {
  const api = browseScopeApiParams(normalizeBrowseScope(scope))
  return {
    ...base,
    namespace: api.namespace,
    allNamespaces: api.allNamespaces,
    namespaces: api.namespaces,
  }
}

/** Resources catalog lens while an investigation is active. */
export const RESOURCES_BROWSE_LENS = {
  MATCHES: 'matches',
  ALL: 'all',
}

export function isResourcesBrowseAll(lens) {
  return lens === RESOURCES_BROWSE_LENS.ALL
}

export function browseScopesEqual(a, b) {
  const left = normalizeBrowseScope(a)
  const right = normalizeBrowseScope(b)
  if (left.mode !== right.mode) return false
  if (left.mode === 'all') return true
  if (left.mode === 'multi') {
    if (right.mode !== 'multi' || left.namespaces.length !== right.namespaces.length) {
      return false
    }
    const rightSet = new Set(right.namespaces)
    return left.namespaces.every((n) => rightSet.has(n))
  }
  return left.namespace === right.namespace
}

/** Draft browse picker → committed scope. Explicit `all` only via mode, not by checkbox count. */
export function browseDraftToScope(draft) {
  if (!draft || draft.mode === 'all') return allBrowseScope()
  const list = [...(draft.selected || [])].map((n) => String(n).trim()).filter(Boolean)
  if (list.length === 0) return null
  if (list.length === 1) return singleBrowseScope(list[0])
  return multiBrowseScope(list)
}

export function browseScopeToDraft(scope, allNamespaces = []) {
  const normalized = normalizeBrowseScope(scope)
  const list = Array.isArray(allNamespaces) ? allNamespaces : []
  if (normalized.mode === 'all') {
    return { mode: 'all', selected: new Set(list) }
  }
  if (normalized.mode === 'multi') {
    return { mode: 'multi', selected: new Set(normalized.namespaces) }
  }
  return {
    mode: normalized.namespace ? 'single' : 'multi',
    selected: normalized.namespace ? new Set([normalized.namespace]) : new Set(),
  }
}
