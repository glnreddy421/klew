/** Pure helpers for the Debug containers panel (read-only list). */

export const DEBUG_STATES = ['running', 'waiting', 'terminated']

export const DEBUG_STATE_LABELS = {
  running: 'Running',
  waiting: 'Waiting',
  terminated: 'Terminated',
}

/** Namespaces present in the list, sorted. */
export function debugNamespaces(items = []) {
  return [...new Set((items || []).map((i) => i.namespace).filter(Boolean))].sort()
}

/** Count of rows per state. */
export function debugStateCounts(items = []) {
  const counts = { running: 0, waiting: 0, terminated: 0 }
  for (const i of items || []) {
    if (counts[i.state] != null) counts[i.state] += 1
  }
  return counts
}

/**
 * Filters rows by namespace ('' = all), state ('' = all) and a free-text query
 * over pod, container, image and target names.
 */
export function filterDebugContainers(items = [], {
  namespace = '',
  state = '',
  /** States to hide (filter menu); empty shows all. */
  hiddenStates = [],
  /** 'with' | 'without' a target container; '' for either. */
  target = '',
  query = '',
} = {}) {
  const q = String(query || '').trim().toLowerCase()
  const hidden = new Set(hiddenStates || [])
  return (items || []).filter((i) => {
    if (namespace && i.namespace !== namespace) return false
    if (state && i.state !== state) return false
    if (hidden.has(i.state)) return false
    if (target === 'with' && !i.target) return false
    if (target === 'without' && i.target) return false
    if (!q) return true
    return [i.pod, i.name, i.image, i.target, i.namespace]
      .some((v) => String(v || '').toLowerCase().includes(q))
  })
}

/** "exit 137 · OOMKilled", "ImagePullBackOff" or "" for the outcome column. */
export function debugOutcome(item) {
  if (!item) return ''
  if (item.state === 'terminated') {
    const parts = []
    if (item.exitCode != null) parts.push(`exit ${item.exitCode}`)
    if (item.reason) parts.push(item.reason)
    return parts.join(' · ')
  }
  if (item.state === 'waiting') {
    return item.reason === 'NoStatus' ? 'No status yet' : (item.reason || '')
  }
  return ''
}

/** Stable row key. */
export function debugRowKey(item) {
  return `${item?.namespace}/${item?.pod}/${item?.name}`
}

/** Header count: "3" or "3 of 12" when filtered. */
export function debugCountLabel(shown, total) {
  if (shown === total) return String(total)
  return `${shown} of ${total}`
}

/** Explains a partial result: truncation, row cap, namespaces not listed. */
export function debugScopeNotes(list) {
  if (!list) return []
  const notes = []
  if (!list.allNamespaces && list.accessState === 'allowed') {
    notes.push('You cannot list pods in every namespace, so only the namespaces in your browse scope were checked.')
  }
  if (list.deniedNamespaces?.length) {
    notes.push(`No permission to list pods in ${list.deniedNamespaces.join(', ')}.`)
  }
  if (list.truncated) {
    notes.push(`Stopped after ${list.podsScanned} pods; some debug containers may be missing.`)
  }
  if (list.total > (list.items?.length || 0)) {
    notes.push(`Showing the first ${list.items.length} of ${list.total} debug containers.`)
  }
  return notes
}
