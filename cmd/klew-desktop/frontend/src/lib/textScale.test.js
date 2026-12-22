import { describe, expect, it } from 'vitest'
import {
  TEXT_SCALE_DEFAULT,
  bumpTextScale,
  normalizeTextScale,
  textScaleForKey,
} from './textScale.js'

describe('text scale', () => {
  it('normalizes to steps within range', () => {
    expect(normalizeTextScale(undefined)).toBe(TEXT_SCALE_DEFAULT)
    expect(normalizeTextScale(112)).toBe(110)
    expect(normalizeTextScale(10)).toBe(90)
    expect(normalizeTextScale(999)).toBe(160)
  })

  it('bumps by a step and stops at the ends', () => {
    expect(bumpTextScale(100, 5)).toBe(105)
    expect(bumpTextScale(160, 5)).toBe(160)
    expect(bumpTextScale(90, -5)).toBe(90)
  })

  it('maps command shortcuts', () => {
    expect(textScaleForKey({ metaKey: true, key: '=' }, 100)).toBe(105)
    expect(textScaleForKey({ metaKey: true, key: '-' }, 100)).toBe(95)
    expect(textScaleForKey({ metaKey: true, key: '0' }, 140)).toBe(TEXT_SCALE_DEFAULT)
    expect(textScaleForKey({ metaKey: false, key: '=' }, 115)).toBeNull()
    expect(textScaleForKey({ metaKey: true, key: 'p' }, 115)).toBeNull()
  })
})
