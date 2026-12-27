import { describe, expect, it } from 'vitest'
import {
  applyPinnedOrder,
  contextInitials,
  contextStatusTone,
  hotbarLetters,
  moveContext,
  normalizeContextLetters,
  setContextLetters,
} from './contextHotbar.js'

describe('contextInitials', () => {
  it('uses the first and last words', () => {
    expect(contextInitials('docker-desktop')).toBe('DD')
    expect(contextInitials('kind-klew-a')).toBe('KA')
    expect(contextInitials('staging')).toBe('ST')
    expect(contextInitials('')).toBe('?')
  })

  it('skips the account and region in EKS and GKE names', () => {
    expect(contextInitials('arn:aws:eks:us-east-1:123456789012:cluster/prod-eu')).toBe('PE')
    expect(contextInitials('gke_my-project_us-east1_payments')).toBe('PA')
  })

  it('stays at two letters when upper case adds one', () => {
    expect(contextInitials('ßa')).toBe('SS')
    expect(contextInitials('ß-a')).toBe('SS')
  })
})

describe('hotbarLetters', () => {
  it('gives icons different letters, whatever their order', () => {
    const a = hotbarLetters(['prod-eu', 'prod-east', 'prod-emea'])
    expect(new Set(Object.values(a)).size).toBe(3)
    expect(hotbarLetters(['prod-emea', 'prod-eu', 'prod-east'])).toEqual(a)
  })

  it('uses display names, and chosen letters first', () => {
    const out = hotbarLetters(['a', 'dev-db'], { aliases: { a: 'Data Billing' }, custom: { 'dev-db': 'db' } })
    expect(out['dev-db']).toBe('DB')
    expect(out.a).not.toBe('DB')
    expect(out.a[0]).toBe('D')
  })

  it('keeps alternate letters different and at most two', () => {
    const letters = Object.values(hotbarLetters(['ßa', 'ßb', 'ß-c']))
    expect(new Set(letters).size).toBe(3)
    for (const l of letters) expect(l).toHaveLength(2)
  })
})

describe('context letters', () => {
  it('keeps at most two characters and drops blanks', () => {
    expect(normalizeContextLetters({ a: ' p r o d ', b: '  ', c: 7 })).toEqual({ a: 'PR', c: '7' })
    expect(normalizeContextLetters(null)).toEqual({})
    const once = normalizeContextLetters({ a: 'ßa' })
    expect(once).toEqual({ a: 'SS' })
    expect(normalizeContextLetters(once)).toEqual(once)
  })

  it('clears back to automatic', () => {
    expect(setContextLetters({ a: 'XY' }, 'a', '')).toEqual({})
    expect(setContextLetters({}, 'a', 'xy')).toEqual({ a: 'XY' })
  })
})

describe('moveContext', () => {
  it('moves down and up', () => {
    expect(moveContext(['a', 'b', 'c'], 'a', 'c')).toEqual(['b', 'c', 'a'])
    expect(moveContext(['a', 'b', 'c'], 'c', 'a')).toEqual(['c', 'a', 'b'])
  })

  it('leaves the order alone for unknown names', () => {
    expect(moveContext(['a', 'b'], 'x', 'a')).toEqual(['a', 'b'])
  })
})

describe('applyPinnedOrder', () => {
  it('reorders known pins and keeps missing ones in place', () => {
    expect(applyPinnedOrder(['a', 'gone', 'b', 'c'], ['c', 'a', 'b'])).toEqual(['c', 'gone', 'a', 'b'])
    expect(applyPinnedOrder(['a'], ['a', 'new'])).toEqual(['a'])
  })
})

describe('contextStatusTone', () => {
  it('follows the connection', () => {
    expect(contextStatusTone({ connection: { phase: 'connected' } })).toBe('ok')
    expect(contextStatusTone({ connection: { phase: 'connected' }, syncError: 'x' })).toBe('crit')
    expect(contextStatusTone({ connection: { phase: 'retrying' } })).toBe('warn')
    expect(contextStatusTone({ connection: { phase: 'disconnected' } })).toBe('crit')
    expect(contextStatusTone({ connection: { phase: 'connected' }, monitoringPaused: true })).toBe('muted')
  })
})
