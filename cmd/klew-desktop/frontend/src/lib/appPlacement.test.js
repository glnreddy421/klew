import { describe, expect, it } from 'vitest'
import { placementCopy } from './appPlacement.js'

describe('placementCopy', () => {
  it('says nothing when Klew is where it belongs', () => {
    expect(placementCopy(null)).toBeNull()
    expect(placementCopy({ misplaced: false })).toBeNull()
  })

  it('offers to move, naming the copy it replaces', () => {
    const copy = placementCopy({ misplaced: true, where: 'Downloads', action: 'move', installedVersion: '2.1.0' })
    expect(copy.title).toBe('Klew is running from Downloads')
    expect(copy.message).toContain('v2.1.0')
    expect(copy.message).toContain('Trash')
    expect(copy.button).toBe('Move to Applications')
  })

  it('opens the copy in Applications when it is as new', () => {
    const copy = placementCopy({ misplaced: true, where: 'Downloads', action: 'open-installed', installedVersion: '2.2.0' })
    expect(copy.title).toContain('v2.2.0')
    expect(copy.button).toBe('Open Klew in Applications')
  })

  it('sends Homebrew installs to Homebrew', () => {
    const copy = placementCopy({ misplaced: true, where: 'Downloads', action: 'brew', installedVersion: '2.0.0' })
    expect(copy.message).toMatch(/Homebrew/)
    expect(copy.button).toBe('Copy brew upgrade')
  })

  it('explains when it cannot move itself', () => {
    const copy = placementCopy({ misplaced: true, where: 'a disk image', action: 'manual', note: 'an older Klew in Applications is open; quit it, then try again' })
    expect(copy.message).toContain('quit it')
    expect(copy.button).toBe('')
  })
})
