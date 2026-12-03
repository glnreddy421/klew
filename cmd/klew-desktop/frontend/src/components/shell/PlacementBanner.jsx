import { useState } from 'react'
import { ClipboardSetText } from '../../../wailsjs/runtime/runtime'
import { MoveToApplications, OpenInstalledCopy } from '../../../wailsjs/go/main/App'
import { placementCopy } from '../../lib/appPlacement.js'

/**
 * Shown when Klew runs from Downloads, a disk image or a temporary location:
 * offers to move it to Applications (or open the copy already there), so
 * manual downloads stop piling up as "Klew 2.app".
 */
export function PlacementBanner({ placement, onDismiss }) {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [copied, setCopied] = useState(false)
  const copy = placementCopy(placement)
  if (!copy) return null

  async function act() {
    setError('')
    if (placement.action === 'brew') {
      try {
        await ClipboardSetText(placement.brewCommand)
        setCopied(true)
        setTimeout(() => setCopied(false), 1400)
      } catch {
        /* ignore */
      }
      return
    }
    setBusy(true)
    try {
      const run = placement.action === 'move' ? MoveToApplications : OpenInstalledCopy
      const msg = await run()
      // On success Klew quits; a message means it stayed.
      if (msg) {
        setError(msg)
        setBusy(false)
      }
    } catch (err) {
      setError(err?.message || String(err))
      setBusy(false)
    }
  }

  return (
    <div className="cluster-connection-banner update-available-banner tone-info" role="status" aria-live="polite">
      <div className="cluster-connection-banner-main">
        <div className="cluster-connection-banner-copy">
          <strong className="cluster-connection-banner-title">{copy.title}</strong>
          <span className="cluster-connection-banner-message">{error || copy.message}</span>
        </div>
      </div>
      <div className="cluster-connection-banner-actions">
        {copy.button && (
          <button
            type="button"
            className={`btn ${placement.action === 'brew' ? 'btn-outline' : 'btn-primary'} cluster-connection-retry-btn`}
            disabled={busy}
            onClick={act}
          >
            {busy ? (placement.action === 'move' ? 'Moving…' : 'Opening…') : copied ? 'Copied' : copy.button}
          </button>
        )}
        {onDismiss && !busy && (
          <button type="button" className="text-link-btn cluster-connection-dismiss-btn" onClick={onDismiss}>
            Not now
          </button>
        )}
      </div>
    </div>
  )
}
