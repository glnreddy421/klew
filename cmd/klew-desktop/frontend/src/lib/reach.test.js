import { describe, expect, it } from 'vitest'
import {
  choicesFor, filterOptions, parseNamespace, parsePort, parseStepObject, pickerRows, portLabel, portsFor, reachHeadline, reachPath,
} from './reach.js'

const choices = {
  items: [
    { kind: 'Service', name: 'payments', ports: [{ port: 80, name: 'http', protocol: 'TCP' }, { port: 53, protocol: 'UDP' }] },
    { kind: 'Deployment', name: 'checkout', ports: [{ port: 8080, protocol: 'TCP' }, { port: 8080, protocol: 'TCP' }] },
  ],
}
const result = (verdict, ...steps) => ({
  verdict,
  port: '80/TCP',
  from: { kind: 'Deployment', name: 'checkout', namespace: 'shop' },
  to: { kind: 'Service', name: 'payments', namespace: 'billing', pods: ['a', 'b'] },
  steps: steps.map(([name, status]) => ({ name, status, detail: '' })),
})

describe('reach', () => {
  it('names what blocks the connection', () => {
    expect(reachHeadline(result('blocked', ['Service', 'ok'], ['Incoming rules', 'blocked']))).toMatch(/NetworkPolicy blocks it/)
    expect(reachHeadline(result('blocked', ['DNS', 'blocked']))).toMatch(/blocks DNS/)
    expect(reachHeadline(result('blocked', ['Service port', 'blocked']))).toMatch(/Service/)
    expect(reachHeadline(result('blocked', ['DNS', 'blocked'], ['Incoming rules', 'blocked']))).toMatch(/2 places/)
    expect(reachHeadline(result('blocked', ['Outgoing rules', 'partial'], ['Incoming rules', 'partial'], ['Both rules', 'blocked']))).toMatch(/NetworkPolicy blocks it/)
    expect(reachHeadline(result('allowed'))).toMatch(/^Yes/)
    expect(reachHeadline(result('unclear'))).toMatch(/^Unclear/)
  })

  it('marks the link where the connection stops', () => {
    expect(reachPath(result('blocked', ['Service', 'ok'], ['Incoming rules', 'blocked'])).links).toEqual(['ok', 'no'])
    expect(reachPath(result('blocked', ['Outgoing rules', 'blocked'], ['Incoming rules', 'ok'])).links).toEqual(['no', 'ok'])
    const direct = result('unclear', ['Outgoing rules', 'ok'], ['Incoming rules', 'unknown'])
    direct.to = { kind: 'Pod', name: 'db-0', namespace: 'shop', pods: ['db-0'] }
    expect(reachPath(direct).links).toEqual(['unknown'])
    expect(reachPath(null).nodes).toEqual([])
  })

  it('offers Services only as a destination', () => {
    expect(choicesFor('from', choices).map((c) => c.value)).toEqual(['Deployment/checkout'])
    expect(choicesFor('to', choices)).toHaveLength(2)
  })

  it('lists each port once', () => {
    expect(portsFor('Service/payments', choices).map((p) => p.label)).toEqual(['80', '53/UDP'])
    expect(portsFor('Deployment/checkout', choices)).toHaveLength(1)
    expect(portsFor('Pod/none', choices)).toEqual([])
  })

  it('reads ports, namespaces and objects', () => {
    expect(parsePort('5432')).toBe('5432/TCP')
    expect(parsePort('53/udp')).toBe('53/UDP')
    expect(parsePort('70000')).toBe('')
    expect(parsePort('http')).toBe('')
    expect(parseNamespace('team-a')).toBe('team-a')
    expect(parseNamespace('Team A')).toBe('')
    expect(parseStepObject('NetworkPolicy/shop/deny')).toEqual({ kind: 'NetworkPolicy', namespace: 'shop', name: 'deny' })
    expect(parseStepObject('nope')).toBeNull()
  })

  it('keeps typed text selectable', () => {
    const opts = portsFor('Service/payments', choices)
    const rows = (q) => pickerRows(opts, q, { parseCustom: parsePort, format: portLabel }).rows
    expect(rows('80/TCP').map((r) => r.value)).toEqual(['80/TCP'])
    expect(rows('80').filter((r) => r.value === '80/TCP')).toHaveLength(1)
    expect(rows('81')).toEqual([{ value: '81/TCP', label: 'Use 81', note: '' }])
    expect(pickerRows(opts, '', { max: 1 })).toMatchObject({ rows: [{ value: '80/TCP' }], total: 2 })
  })

  it('searches names and kinds', () => {
    const opts = choicesFor('to', choices)
    expect(filterOptions(opts, 'pay')[0].label).toBe('payments')
    expect(filterOptions(opts, 'zzz')).toEqual([])
    expect(filterOptions(opts, '')).toBe(opts)
  })
})
