/** Helpers for the left strip of pinned contexts: icon letters, order and status. */

import { displayContextName, normalizeFavoriteContexts } from './clusterContexts.js'

export const MAX_CONTEXT_LETTERS = 2

const chars = (s) => Array.from(String(s || '').normalize('NFC'))
const upper = (s) => s.toLocaleUpperCase()
/** Upper case first, then the limit: one letter can become two (ß → SS). */
const iconLetters = (s) => chars(upper(s)).slice(0, MAX_CONTEXT_LETTERS).join('')

/** Words of a context's name, without the account and region that cloud CLIs put first. */
function nameWords(label) {
  let s = String(label || '').trim()
  if (/^arn:/i.test(s)) s = s.split('/').pop()
  else if (/^gke_/i.test(s)) s = s.split('_').pop()
  return s.split(/[^\p{L}\p{N}]+/u).filter(Boolean)
}

/** Two letters for a name: first letters of its first and last words (kind-klew-a → KA). */
export function contextInitials(label) {
  const words = nameWords(label)
  if (!words.length) return '?'
  if (words.length === 1) return iconLetters(words[0])
  return iconLetters(chars(words[0])[0] + chars(words.at(-1))[0])
}

/** Clean one icon's letters: no spaces, at most two, upper case. */
export function normalizeLetters(raw) {
  return iconLetters(String(raw || '').replace(/\s+/g, ''))
}

/** { [context]: letters } — letters the user chose for a context's icon. */
export function normalizeContextLetters(map) {
  if (!map || typeof map !== 'object' || Array.isArray(map)) return {}
  const out = {}
  for (const [rawName, raw] of Object.entries(map)) {
    const name = String(rawName || '').trim()
    const letters = normalizeLetters(raw)
    if (name && letters) out[name] = letters
  }
  return out
}

/** Set a context's letters; empty letters go back to the automatic ones. */
export function setContextLetters(map, name, raw) {
  const next = normalizeContextLetters(map)
  const letters = normalizeLetters(raw)
  if (!letters) delete next[name]
  else next[name] = letters
  return next
}

/**
 * Letters for every icon. Chosen letters win; automatic ones avoid repeating
 * another icon's. Worked out in name order, so moving an icon never changes them.
 */
export function hotbarLetters(names, { aliases = {}, custom = {} } = {}) {
  const chosen = normalizeContextLetters(custom)
  const out = {}
  const taken = new Set()
  for (const name of names) {
    if (!chosen[name]) continue
    out[name] = chosen[name]
    taken.add(chosen[name])
  }
  for (const name of [...names].sort()) {
    if (out[name]) continue
    const label = displayContextName(aliases, name, { truncate: false })
    const first = contextInitials(label)
    let letters = first
    if (taken.has(letters)) {
      const words = nameWords(label)
      const lead = chars(upper(words[0] || '?'))[0]
      const rest = [...chars(words.at(-1)), ...chars(words.join('')).slice(1), ...'23456789']
      letters = rest.map((ch) => iconLetters(lead + ch)).find((l) => !taken.has(l)) || first
    }
    out[name] = letters
    taken.add(letters)
  }
  return out
}

/** Move `name` to where `target` is in the pinned order. */
export function moveContext(favorites, name, target) {
  const list = normalizeFavoriteContexts(favorites)
  const from = list.indexOf(name)
  const to = list.indexOf(target)
  if (from < 0 || to < 0 || from === to) return list
  list.splice(from, 1)
  list.splice(to, 0, name)
  return list
}

/** Put the pinned contexts in `order`, leaving pins that are not in kubeconfig where they are. */
export function applyPinnedOrder(favorites, order) {
  const list = normalizeFavoriteContexts(favorites)
  const queue = normalizeFavoriteContexts(order).filter((n) => list.includes(n))
  const moving = new Set(queue)
  return list.map((n) => (moving.has(n) ? queue.shift() : n))
}

/** Status dot tone for the current context. */
export function contextStatusTone({ connection, monitoringPaused = false, reconnectBusy = false, syncError = '' } = {}) {
  if (monitoringPaused) return 'muted'
  const phase = connection?.phase
  const failed = Boolean(String(syncError || '').trim())
  if (phase === 'connected' && !failed) return 'ok'
  if (phase === 'connecting' || phase === 'retrying' || reconnectBusy) return 'warn'
  return phase === 'disconnected' || failed ? 'crit' : 'muted'
}
