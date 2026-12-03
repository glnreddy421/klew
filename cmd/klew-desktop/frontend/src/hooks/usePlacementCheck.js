import { useEffect, useState } from 'react'
import { CheckPlacement } from '../../wailsjs/go/main/App'

/**
 * Asks once at startup whether Klew runs from Downloads, a disk image or a
 * temporary location. Returns the placement, or null.
 */
export function usePlacementCheck() {
  const [placement, setPlacement] = useState(null)

  useEffect(() => {
    if (!CheckPlacement) return undefined
    let cancelled = false
    CheckPlacement()
      .then((p) => {
        if (!cancelled) setPlacement(p?.misplaced ? p : null)
      })
      .catch(() => {})
    return () => {
      cancelled = true
    }
  }, [])

  return placement
}
