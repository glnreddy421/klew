import { describe, expect, it } from 'vitest'
import { appVersionDisplay } from './appVersion.js'

describe('appVersionDisplay', () => {
  it('shows a release build with commit and date', () => {
    expect(appVersionDisplay({ version: '2.2.1', commit: 'abc1234', date: '2026-12-03T10:00:00Z' })).toEqual({
      label: 'v2.2.1',
      title: 'Klew v2.2.1 · commit abc1234 · built 2026-12-03T10:00:00Z',
      dev: false,
    })
  })

  it('marks a local build without commit or date', () => {
    expect(appVersionDisplay({ version: '2.2.1', commit: 'none', date: 'unknown' })).toEqual({
      label: 'v2.2.1',
      title: 'Klew v2.2.1 · local development build',
      dev: true,
    })
  })

  it('accepts a leading v and a commit-only build', () => {
    expect(appVersionDisplay({ version: 'v2.3.0', commit: 'def5678', date: 'unknown' }).label).toBe('v2.3.0')
  })

  it('shows only the release number for a git describe version', () => {
    const shown = appVersionDisplay({ version: '2.2.1-36-g7c40efb', commit: 'none', date: 'unknown' })
    expect(shown.label).toBe('v2.2.1')
    expect(shown.title).toBe('Klew v2.2.1-36-g7c40efb · local development build')
  })

  it('returns null without a version', () => {
    expect(appVersionDisplay(null)).toBeNull()
    expect(appVersionDisplay({ version: '' })).toBeNull()
  })
})
