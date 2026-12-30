/**
 * "Can A reach B?": wording and picker data for the Reach screen. The answer
 * itself comes from the engine (CheckReach); nothing here decides it.
 */

import { fuzzyMatchFields } from './fuzzy.js'

/** Kinds that can open a connection, and kinds that can receive one. */
export const REACH_FROM_KINDS = new Set(['Deployment', 'StatefulSet', 'DaemonSet', 'CronJob', 'Job', 'Pod'])
export const REACH_TO_KINDS = new Set(['Service', ...REACH_FROM_KINDS])

export const canReachFrom = (kind) => REACH_FROM_KINDS.has(kind)
export const canReachTo = (kind) => REACH_TO_KINDS.has(kind)

const POLICY_STEPS = new Set(['Outgoing rules', 'Incoming rules', 'Both rules'])

/** One-line answer, naming the kind of thing that blocks it. */
export function reachHeadline(result) {
  const steps = result?.steps || []
  switch (result?.verdict) {
    case 'allowed':
      return 'Yes, nothing Klew checked blocks it'
    case 'partial':
      return 'Only partly, some of the pods are blocked'
    case 'blocked': {
      const blocked = steps.filter((s) => s.status === 'blocked')
      if (blocked.length > 1) return `No, it is blocked in ${blocked.length} places`
      const step = blocked[0]
      if (POLICY_STEPS.has(step?.name)) return 'No, a NetworkPolicy blocks it'
      if (step?.name === 'DNS') return 'No, a NetworkPolicy blocks DNS'
      if (step?.name === 'Service' || step?.name === 'Service port') return 'No, the Service does not lead there'
      if (step?.name === 'Destination') return 'No, nothing is running there'
      return 'No, it is blocked'
    }
    default:
      return 'Unclear, Klew cannot tell'
  }
}

export function verdictTone(verdict) {
  return { allowed: 'ok', blocked: 'no', partial: 'warn' }[verdict] || 'unknown'
}

export function stepTone(status) {
  return { ok: 'ok', blocked: 'no', partial: 'warn', note: 'note' }[status] || 'unknown'
}

const TONE_RANK = { note: 0, ok: 0, unknown: 1, warn: 2, no: 3 }
const worstTone = (steps) => steps.reduce((worst, s) => {
  const tone = stepTone(s.status)
  return TONE_RANK[tone] > TONE_RANK[worst] ? tone : worst
}, 'ok')

/**
 * The connection as boxes joined by links, each link carrying the worst
 * result of the steps it stands for: leaving the source, then arriving.
 */
export function reachPath(result) {
  if (!result?.from || !result?.to) return { nodes: [], links: [] }
  const steps = result.steps || []
  const arriving = new Set(['Incoming rules', 'Container port', 'Destination', 'Service', 'Service port'])
  const { from, to } = result
  const pods = to.pods?.length || 0
  const podsText = `${pods} ${pods === 1 ? 'pod' : 'pods'}`
  const port = String(result.port || '').split('/')[0]
  const nodes = [{ title: from.name, sub: `${from.kind} · ${from.namespace}` }]
  if (to.kind === 'Service') {
    nodes.push({ title: port ? `${to.name}:${port}` : to.name, sub: `Service · ${to.namespace}` })
    nodes.push({ title: pods ? podsText : 'No pods', sub: pods ? 'behind the Service' : 'nothing answers' })
  } else {
    nodes.push({ title: port ? `${to.name}:${port}` : to.name, sub: `${to.kind} · ${to.namespace}` })
  }
  const leavingTone = worstTone(steps.filter((s) => !arriving.has(s.name)))
  const arrivingTone = worstTone(steps.filter((s) => arriving.has(s.name)))
  const links = nodes.length === 3
    ? [leavingTone, arrivingTone]
    : [TONE_RANK[leavingTone] > TONE_RANK[arrivingTone] ? leavingTone : arrivingTone]
  return { nodes, links }
}

/** "NetworkPolicy/shop/deny" → { kind, namespace, name }; null when malformed. */
export function parseStepObject(text) {
  const [kind, namespace, name, extra] = String(text || '').split('/')
  if (!kind || !namespace || !name || extra !== undefined) return null
  return { kind, namespace, name }
}

/** Splits "Kind/name". */
export function parseChoiceKey(key) {
  const [kind = '', name = ''] = String(key || '').split('/')
  return { kind, name }
}

/** Objects offered for one side ('from' or 'to'), in the engine's order. */
export function choicesFor(side, choices) {
  const allowed = side === 'from' ? REACH_FROM_KINDS : REACH_TO_KINDS
  return (choices?.items || [])
    .filter((c) => allowed.has(c.kind))
    .map((c) => ({ value: `${c.kind}/${c.name}`, label: c.name, note: c.kind }))
}

/** "80/TCP" as "80"; other protocols stay visible. */
export const portLabel = (value) => String(value).replace(/\/TCP$/, '')

/** Ports of the chosen destination. A port used by several containers shows once. */
export function portsFor(key, choices) {
  const { kind, name } = parseChoiceKey(key)
  const found = (choices?.items || []).find((c) => c.kind === kind && c.name === name)
  const seen = new Set()
  const out = []
  for (const p of found?.ports || []) {
    const value = `${p.port}/${p.protocol || 'TCP'}`
    if (seen.has(value)) continue
    seen.add(value)
    out.push({ value, label: portLabel(value), note: p.name || '' })
  }
  return out
}

/** Port typed by hand ("5432", "53/udp") as "5432/TCP"; '' when not a port. */
export function parsePort(text) {
  const m = /^\s*(\d{1,5})\s*(?:\/\s*(tcp|udp|sctp))?\s*$/i.exec(String(text || ''))
  const n = m ? Number(m[1]) : 0
  if (n < 1 || n > 65535) return ''
  return `${n}/${(m[2] || 'tcp').toUpperCase()}`
}

/** A Kubernetes namespace typed by hand; '' when it cannot be one. */
export function parseNamespace(text) {
  const t = String(text || '').trim()
  return /^[a-z0-9]([-a-z0-9]{0,61}[a-z0-9])?$/.test(t) ? t : ''
}

/**
 * Rows of a picker for a typed query, at most max, and how many matched. Text
 * parseCustom accepts is always offered, even when its option is filtered out
 * ("80/TCP" is listed as "80").
 */
export function pickerRows(options, query, { max = 100, parseCustom, format = String } = {}) {
  const matches = filterOptions(options, query)
  const rows = matches.slice(0, max)
  const custom = parseCustom?.(query) || ''
  if (custom && !rows.some((o) => o.value === custom)) {
    rows.push(options.find((o) => o.value === custom) || { value: custom, label: `Use ${format(custom)}`, note: '' })
  }
  return { rows, total: matches.length }
}

/** Options matching a typed query, best first; all of them without a query. */
export function filterOptions(options, query) {
  const q = String(query || '').trim()
  if (!q) return options
  return options
    .map((o) => ({ o, m: fuzzyMatchFields(q, { name: o.label, kind: o.note || '' }) }))
    .filter((x) => x.m)
    .sort((a, b) => b.m.score - a.m.score || a.o.label.length - b.o.label.length)
    .map((x) => x.o)
}
