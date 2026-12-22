import { describe, expect, it } from 'vitest'
import {
  debugCountLabel,
  debugNamespaces,
  debugOutcome,
  debugScopeNotes,
  debugStateCounts,
  filterDebugContainers,
} from './debugContainers.js'

const items = [
  { namespace: 'shop', pod: 'orders-1', name: 'debugger-a', image: 'busybox', target: 'app', state: 'running' },
  { namespace: 'shop', pod: 'cart-2', name: 'debugger-b', image: 'nicolaka/netshoot', state: 'terminated', exitCode: 0, reason: 'Completed' },
  { namespace: 'auth', pod: 'login-3', name: 'debugger-c', image: 'alpine', state: 'waiting', reason: 'ImagePullBackOff' },
]

describe('debug container helpers', () => {
  it('lists namespaces and counts states', () => {
    expect(debugNamespaces(items)).toEqual(['auth', 'shop'])
    expect(debugStateCounts(items)).toEqual({ running: 1, waiting: 1, terminated: 1 })
  })

  it('filters by namespace, state and query', () => {
    expect(filterDebugContainers(items, { namespace: 'shop' })).toHaveLength(2)
    expect(filterDebugContainers(items, { state: 'terminated' }).map((i) => i.pod)).toEqual(['cart-2'])
    expect(filterDebugContainers(items, { namespace: 'shop', state: 'waiting' })).toHaveLength(0)
    expect(filterDebugContainers(items, { query: 'NETSHOOT' }).map((i) => i.pod)).toEqual(['cart-2'])
    expect(filterDebugContainers(items, {})).toHaveLength(3)
  })

  it('hides states and filters by target from the filter menu', () => {
    expect(filterDebugContainers(items, { hiddenStates: ['terminated', 'waiting'] }).map((i) => i.pod)).toEqual(['orders-1'])
    expect(filterDebugContainers(items, { target: 'with' }).map((i) => i.pod)).toEqual(['orders-1'])
    expect(filterDebugContainers(items, { target: 'without' })).toHaveLength(2)
  })

  it('describes outcomes', () => {
    expect(debugOutcome(items[0])).toBe('')
    expect(debugOutcome(items[1])).toBe('exit 0 · Completed')
    expect(debugOutcome(items[2])).toBe('ImagePullBackOff')
    expect(debugOutcome({ state: 'waiting', reason: 'NoStatus' })).toBe('No status yet')
    expect(debugOutcome({ state: 'terminated', exitCode: 137 })).toBe('exit 137')
  })

  it('labels counts', () => {
    expect(debugCountLabel(3, 3)).toBe('3')
    expect(debugCountLabel(1, 3)).toBe('1 of 3')
  })

  it('explains partial results', () => {
    expect(debugScopeNotes({ allNamespaces: true, accessState: 'allowed', items, total: 3 })).toEqual([])
    const notes = debugScopeNotes({
      allNamespaces: false, accessState: 'allowed', deniedNamespaces: ['prod'], truncated: true, podsScanned: 20000, items, total: 9,
    })
    expect(notes).toHaveLength(4)
    expect(notes[1]).toMatch(/prod/)
    expect(notes[3]).toMatch(/first 3 of 9/)
  })
})
