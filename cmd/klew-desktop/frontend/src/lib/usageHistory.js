// Usage readings kept in memory while the app runs, so the Overview can draw
// a trend. metrics-server only reports the current value; nothing is stored on
// disk and nothing is asked of the cluster beyond the reads already made.

export const USAGE_HISTORY_WINDOW_MS = 30 * 60 * 1000
export const USAGE_SAMPLE_MIN_GAP_MS = 10 * 1000
const MAX_SAMPLES = 240
const MAX_KEYS = 24

const store = new Map()

/** History key for one context and browse scope. */
export function usageHistoryKey(context, scope) {
  return `${String(context || '')}|${String(scope || '')}`
}

/**
 * Adds a reading `{ cpu, mem, cpuRequest, cpuLimit, memRequest, memLimit }`
 * at `now`. A reading within the minimum gap replaces the last one, so fast
 * refreshes don't crowd the graph. Returns the key's samples.
 */
export function recordUsageSample(key, sample, now = Date.now(), {
  minGapMs = USAGE_SAMPLE_MIN_GAP_MS,
  windowMs = USAGE_HISTORY_WINDOW_MS,
} = {}) {
  if (!key || !sample) return getUsageHistory(key)
  const list = store.get(key) || []
  const point = { t: now, ...sample }
  const last = list[list.length - 1]
  if (last && now - last.t < minGapMs) list[list.length - 1] = { ...point, t: last.t }
  else list.push(point)
  const cutoff = now - windowMs
  while (list.length && (list[0].t < cutoff || list.length > MAX_SAMPLES)) list.shift()
  store.delete(key)
  store.set(key, list)
  while (store.size > MAX_KEYS) store.delete(store.keys().next().value)
  return list.slice()
}

export function getUsageHistory(key) {
  return (store.get(key) || []).slice()
}

export function clearUsageHistory() {
  store.clear()
}

/** Top of the y axis: the largest of usage, request and limit, with headroom. */
export function usageChartMax(samples, field, { requestField, limitField } = {}) {
  let max = 0
  for (const s of samples || []) {
    max = Math.max(max, Number(s?.[field]) || 0)
    if (requestField) max = Math.max(max, Number(s?.[requestField]) || 0)
    if (limitField) max = Math.max(max, Number(s?.[limitField]) || 0)
  }
  return max > 0 ? max * 1.1 : 1
}
