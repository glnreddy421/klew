/**
 * Chrome-style context tabs: the contexts the user has open, in tab order.
 * One context is connected at a time; the list only remembers which are open.
 */

export const MAX_CONTEXT_TABS = 20

export function normalizeContextTabs(list) {
  if (!Array.isArray(list)) return []
  const out = []
  for (const v of list) {
    const name = String(v || '').trim()
    if (name && !out.includes(name)) out.push(name)
  }
  return out.slice(0, MAX_CONTEXT_TABS)
}

/** Add name at the end; when full, drop the oldest tab that is not `keep`. */
export function addContextTab(tabs, name, { keep = '' } = {}) {
  const list = normalizeContextTabs(tabs)
  const n = String(name || '').trim()
  if (!n || list.includes(n)) return list
  const next = [...list, n]
  while (next.length > MAX_CONTEXT_TABS) {
    const drop = next.findIndex((t) => t !== keep && t !== n)
    next.splice(drop < 0 ? 0 : drop, 1)
  }
  return next
}

/**
 * Close name. `next` is the tab to switch to when the closed one was active:
 * the right-hand neighbour, else the left, else '' (no tabs left).
 */
export function closeContextTab(tabs, name, active = '') {
  const list = normalizeContextTabs(tabs)
  const i = list.indexOf(name)
  if (i < 0) return { tabs: list, next: '' }
  const remaining = list.filter((t) => t !== name)
  if (name !== active) return { tabs: remaining, next: '' }
  const next = list[i + 1] || list[i - 1] || ''
  return { tabs: remaining, next }
}

/** Drop tabs for contexts that are no longer in kubeconfig. */
export function pruneContextTabs(tabs, contextNames) {
  const known = new Set(contextNames || [])
  if (!known.size) return normalizeContextTabs(tabs)
  return normalizeContextTabs(tabs).filter((t) => known.has(t))
}

/** Most-recently-used order: `name` moves to the front (kept to MAX_CONTEXT_TABS). */
export function touchRecentContext(recent, name) {
  const n = String(name || '').trim()
  const list = normalizeContextTabs(recent).filter((t) => t !== n)
  return n ? [n, ...list].slice(0, MAX_CONTEXT_TABS) : list
}

const ENV_TONES = [
  ['prod', /^(prod|prd|production|live)$/i],
  ['stage', /^(stage|staging|stg|qa|uat|preprod|pre-prod|test)$/i],
  ['dev', /^(dev|development|local|sandbox|kind|minikube|lab)$/i],
]

/** The environment tag to show for a context (prod first), or null. */
export function contextEnvTag(tags) {
  const list = Array.isArray(tags) ? tags : []
  for (const [tone, re] of ENV_TONES) {
    const tag = list.find((t) => re.test(String(t).trim()))
    if (tag) return { tag: String(tag).trim(), tone }
  }
  return null
}

const ENV_ORDER = { prod: 0, stage: 1, dev: 2 }

/**
 * Sections for the context switcher list: Pinned, Recent, then every other
 * context (prod, stage, dev, untagged; by name within each). Each context
 * appears once. Empty sections are left out.
 */
export function groupContextsForSwitcher(contexts, { favorites = [], recent = [], tags = {} } = {}) {
  const list = Array.isArray(contexts) ? contexts.filter((c) => c?.name) : []
  const byName = new Map(list.map((c) => [c.name, c]))
  const used = new Set()
  const take = (names) => names
    .filter((n) => byName.has(n) && !used.has(n))
    .map((n) => {
      used.add(n)
      return byName.get(n)
    })
  const fav = take(normalizeContextTabs(favorites))
  const rec = take(normalizeContextTabs(recent))
  const rest = list
    .filter((c) => !used.has(c.name))
    .map((c) => ({ c, env: contextEnvTag(tags?.[c.name]) }))
    .sort((a, b) => {
      const ea = a.env ? ENV_ORDER[a.env.tone] : 3
      const eb = b.env ? ENV_ORDER[b.env.tone] : 3
      return ea - eb || a.c.name.localeCompare(b.c.name)
    })
    .map((x) => x.c)
  return [
    { id: 'favorites', title: 'Pinned', items: fav },
    { id: 'recent', title: 'Recent', items: rec },
    { id: 'all', title: fav.length || rec.length ? 'All contexts' : '', items: rest },
  ].filter((s) => s.items.length)
}

/** Tabs in the top bar: pinned contexts in pin order, plus the current one if it is not pinned. */
export function contextTabsFor(pinned = [], active = '') {
  const tabs = normalizeContextTabs(pinned)
  return active && !tabs.includes(active) ? [...tabs, active] : tabs
}

/**
 * Where to go when the tab for `closing` is closed while it is current: the
 * tab that slides into its place (else the one before), like a browser; with
 * no other tab, the most recent other context; '' when there is nowhere to go.
 */
export function contextAfterClose(tabs = [], closing = '', recent = []) {
  const i = tabs.indexOf(closing)
  const others = tabs.filter((n) => n !== closing)
  if (i >= 0 && others.length) return others[Math.min(i, others.length - 1)]
  return normalizeContextTabs(recent).find((n) => n !== closing) || ''
}

/**
 * How well `query` matches a context, by its name or display name: 3 prefix,
 * 2 substring, 1 letters in order (kka → kind-klew-a), 0 no match.
 */
export function contextQueryScore(query, name = '', alias = '') {
  const q = String(query || '').trim().toLowerCase()
  if (!q) return 3
  let best = 0
  for (const raw of [name, alias]) {
    const s = String(raw || '').toLowerCase()
    if (!s) continue
    if (s.startsWith(q)) return 3
    if (s.includes(q)) best = Math.max(best, 2)
    else if (best < 1) {
      let j = 0
      for (const ch of s) if (ch === q[j]) j += 1
      if (j === q.length) best = 1
    }
  }
  return best
}
