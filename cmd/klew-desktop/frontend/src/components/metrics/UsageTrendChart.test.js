import { describe, expect, it } from 'vitest'
import { createElement as h } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { UsageTrendChart } from './UsageTrendChart.jsx'

describe('UsageTrendChart', () => {
  it('draws usage, request and limit', () => {
    const samples = Array.from({ length: 6 }, (_, i) => ({ t: i * 45000, cpu: 100 + i * 20, cpuRequest: 400, cpuLimit: 600 }))
    const html = renderToStaticMarkup(h(UsageTrendChart, { samples, field: 'cpu', requestField: 'cpuRequest', limitField: 'cpuLimit', fmt: (v) => `${v}m` }))
    expect(html).toContain('usage-trend-line')
    expect(html).toContain('is-request')
    expect(html).toContain('is-limit')
    expect(html).toContain('200m')
  })
  it('shows a placeholder with one reading', () => {
    const html = renderToStaticMarkup(h(UsageTrendChart, { samples: [{ t: 0, cpu: 1 }], field: 'cpu' }))
    expect(html).toContain('builds up')
  })
})

describe('UsageTrendChart without live usage', () => {
  it('graphs requested totals when usage is missing', () => {
    const samples = [0, 45000, 90000].map((t, i) => ({ t, cpuRequest: 1000 + i * 100, cpuLimit: 3000 }))
    const html = renderToStaticMarkup(h(UsageTrendChart, { samples, field: 'cpuRequest', limitField: 'cpuLimit', fmt: (v) => `${v}m` }))
    expect(html).toContain('usage-trend-line')
    expect(html).toContain('1200m')
    expect(html).toContain('is-limit')
  })
})
