/**
 * Text size for the main panel (Watch, tables, overview, inspector), as a
 * percent. Applied as one CSS zoom on the workspace so every hard-coded size
 * in it scales together.
 */
export const TEXT_SCALE_DEFAULT = 100
export const TEXT_SCALE_MIN = 90
export const TEXT_SCALE_MAX = 160
export const TEXT_SCALE_STEP = 5

export function normalizeTextScale(value) {
  const n = Number(value)
  if (!Number.isFinite(n)) return TEXT_SCALE_DEFAULT
  const stepped = Math.round(n / TEXT_SCALE_STEP) * TEXT_SCALE_STEP
  return Math.min(TEXT_SCALE_MAX, Math.max(TEXT_SCALE_MIN, stepped))
}

export function bumpTextScale(current, delta) {
  return normalizeTextScale(normalizeTextScale(current) + delta)
}

/** Sets the workspace zoom; returns the percent applied. */
export function applyTextScale(percent) {
  const p = normalizeTextScale(percent)
  if (typeof document !== 'undefined') {
    document.documentElement.style.setProperty('--workspace-zoom', String(p / 100))
    document.documentElement.dataset.textScale = String(p)
  }
  return p
}

/**
 * ⌘= / ⌘+ larger, ⌘- smaller, ⌘0 default. Returns the new percent, or null
 * when the key is not a text size shortcut.
 */
export function textScaleForKey(e, current) {
  if (!(e.metaKey || e.ctrlKey) || e.altKey) return null
  if (e.key === '=' || e.key === '+') return bumpTextScale(current, TEXT_SCALE_STEP)
  if (e.key === '-' || e.key === '_') return bumpTextScale(current, -TEXT_SCALE_STEP)
  if (e.key === '0' && !e.shiftKey) return TEXT_SCALE_DEFAULT
  return null
}

/** Zoom factor now applied to the panes (1 = 100%). Pane sizes are in zoomed px. */
export function currentTextZoom() {
  if (typeof document === 'undefined') return 1
  const p = Number(document.documentElement.dataset.textScale)
  return Number.isFinite(p) && p > 0 ? p / 100 : 1
}
