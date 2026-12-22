import { beforeEach, describe, expect, it } from 'vitest'
import {
  clearUsageHistory,
  getUsageHistory,
  recordUsageSample,
  usageChartMax,
  usageHistoryKey,
} from './usageHistory.js'

describe('usage history', () => {
  beforeEach(() => clearUsageHistory())

  it('keys by context and scope', () => {
    expect(usageHistoryKey('a', 'all')).toBe('a|all')
  })

  it('appends readings spaced by the minimum gap', () => {
    recordUsageSample('k', { cpu: 1 }, 0)
    recordUsageSample('k', { cpu: 2 }, 15_000)
    expect(getUsageHistory('k').map((s) => s.cpu)).toEqual([1, 2])
  })

  it('replaces the last reading when they come too fast', () => {
    recordUsageSample('k', { cpu: 1 }, 0)
    recordUsageSample('k', { cpu: 5 }, 2_000)
    expect(getUsageHistory('k')).toEqual([{ t: 0, cpu: 5 }])
  })

  it('drops readings older than the window', () => {
    recordUsageSample('k', { cpu: 1 }, 0)
    recordUsageSample('k', { cpu: 2 }, 31 * 60 * 1000)
    expect(getUsageHistory('k').map((s) => s.cpu)).toEqual([2])
  })

  it('sizes the axis from usage, request and limit', () => {
    const samples = [{ cpu: 100, cpuRequest: 400 }, { cpu: 200, cpuLimit: 300 }]
    expect(usageChartMax(samples, 'cpu', { requestField: 'cpuRequest', limitField: 'cpuLimit' })).toBeCloseTo(440)
    expect(usageChartMax([], 'cpu')).toBe(1)
  })
})
