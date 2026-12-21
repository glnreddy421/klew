import { useEffect, useMemo, useState } from 'react'
import { createPortal } from 'react-dom'
import { GetDebugAccess } from '../../../wailsjs/go/main/App'
import {
  DEBUG_IMAGES,
  DEFAULT_DEBUG_IMAGE,
  DEFAULT_DEBUG_SHELL,
  buildDebugCommand,
  defaultCopyName,
  defaultTargetContainer,
} from '../../lib/debugCommand.js'
import { kubeconfigForCommandFlag } from '../../lib/kubectlShell.js'

const CUSTOM_IMAGE = '__custom__'

function copyText(text) {
  if (!navigator?.clipboard?.writeText) return Promise.resolve(false)
  return navigator.clipboard.writeText(text).then(() => true).catch(() => false)
}

/** Permission hint from SelfSubjectAccessReviews (they only ask; nothing changes). */
function useDebugAccess(open, namespace, context, kubeconfig) {
  const [access, setAccess] = useState(null)
  useEffect(() => {
    if (!open || !namespace) return undefined
    let live = true
    setAccess(null)
    GetDebugAccess({ namespace, context, kubeconfig })
      .then((res) => { if (live) setAccess(res || null) })
      .catch(() => { if (live) setAccess(null) })
    return () => { live = false }
  }, [open, namespace, context, kubeconfig])
  return access
}

function AccessHint({ access, copy }) {
  if (!access) return null
  const value = copy ? access.copy : access.ephemeral
  const need = copy ? 'create pods' : 'patch pods/ephemeralcontainers'
  if (value === 'allowed') {
    return <p className="debug-access is-allowed">You have permission to {need} in this namespace.</p>
  }
  if (value === 'denied') {
    return (
      <p className="debug-access is-denied" role="status">
        You may not have permission to run this: your identity cannot {need} in this namespace.
      </p>
    )
  }
  return <p className="debug-access is-unknown">Could not check whether you can {need}.</p>
}

/**
 * Builds a kubectl debug command for the user to copy. Klew does not run it.
 */
export function DebugCommandDialog({ open, pod, namespace, containers = [], cluster, onClose }) {
  const context = cluster?.selectedContext || cluster?.currentContext || ''
  const kubeconfig = kubeconfigForCommandFlag(cluster?.kubeconfigPath)
  const names = useMemo(() => containers.map((c) => c.name).filter(Boolean), [containers])

  const [target, setTarget] = useState('')
  const [imageChoice, setImageChoice] = useState(DEFAULT_DEBUG_IMAGE)
  const [customImage, setCustomImage] = useState('')
  const [copy, setCopy] = useState(false)
  const [copyName, setCopyName] = useState('')
  const [shareProcesses, setShareProcesses] = useState(true)
  const [shell, setShell] = useState(DEFAULT_DEBUG_SHELL)
  const [copied, setCopied] = useState(false)

  useEffect(() => {
    if (!open) return
    setTarget(defaultTargetContainer(containers))
    setCopyName(defaultCopyName(pod))
    setCopied(false)
    // Reset per pod; image, shell and options carry over between pods.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, pod, namespace])

  useEffect(() => {
    if (!open) return undefined
    function onKey(e) {
      if (e.key === 'Escape') onClose?.()
    }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  }, [open, onClose])

  const access = useDebugAccess(open, namespace, context, cluster?.kubeconfigPath || '')
  const image = imageChoice === CUSTOM_IMAGE ? customImage : imageChoice
  const result = useMemo(() => buildDebugCommand({
    context, kubeconfig, namespace, pod, image, target, copy, copyName, shareProcesses, shell,
  }), [context, kubeconfig, namespace, pod, image, target, copy, copyName, shareProcesses, shell])

  useEffect(() => { setCopied(false) }, [result.command])

  if (!open) return null

  // Portal to body: the inspector is its own stacking context, so the toolbar
  // would otherwise draw over the dialog.
  return createPortal(
    <div className="modal-overlay" role="dialog" aria-modal="true" aria-labelledby="debug-dialog-title" onMouseDown={(e) => { if (e.target === e.currentTarget) onClose?.() }}>
      <div className="modal debug-dialog">
        <header className="scope-picker-header">
          <h2 id="debug-dialog-title">Debug pod</h2>
          <p className="scope-picker-meta">
            Build a <code>kubectl debug</code> command for <span className="mono">{namespace}/{pod}</span>.
            {' '}Klew does not run it; copy it into your terminal.
          </p>
        </header>

        <div className="scope-picker-body debug-dialog-body">
          <label className="debug-field">
            <span className="debug-field-label">Target container</span>
            {names.length ? (
              <select value={target} onChange={(e) => setTarget(e.target.value)} disabled={copy}>
                {names.map((n) => <option key={n} value={n}>{n}</option>)}
              </select>
            ) : (
              <input type="text" value={target} onChange={(e) => setTarget(e.target.value)} placeholder="container name" disabled={copy} spellCheck={false} />
            )}
            {copy && <span className="debug-field-hint">Not used with a copy: kubectl does not allow --target with --copy-to.</span>}
          </label>

          <fieldset className="debug-field debug-images">
            <legend className="debug-field-label">Image</legend>
            {DEBUG_IMAGES.map((opt) => (
              <label key={opt.image} className={`debug-image-option ${imageChoice === opt.image ? 'is-selected' : ''}`}>
                <input type="radio" name="debug-image" value={opt.image} checked={imageChoice === opt.image} onChange={() => setImageChoice(opt.image)} />
                <span className="mono">{opt.image}</span>
                <span className="muted">{opt.hint}</span>
              </label>
            ))}
            <label className={`debug-image-option ${imageChoice === CUSTOM_IMAGE ? 'is-selected' : ''}`}>
              <input type="radio" name="debug-image" value={CUSTOM_IMAGE} checked={imageChoice === CUSTOM_IMAGE} onChange={() => setImageChoice(CUSTOM_IMAGE)} />
              <span>Bring your own image</span>
              <input
                type="text"
                className="debug-custom-image mono"
                value={customImage}
                placeholder="registry.example.com/tools:1.0"
                spellCheck={false}
                onFocus={() => setImageChoice(CUSTOM_IMAGE)}
                onChange={(e) => setCustomImage(e.target.value)}
              />
            </label>
          </fieldset>

          <div className="debug-field">
            <span className="debug-field-label">Options</span>
            <label className="debug-check">
              <input type="checkbox" checked={copy} onChange={(e) => setCopy(e.target.checked)} />
              <span>Debug a copy of the pod <span className="muted">(--copy-to; the original pod stays untouched)</span></span>
            </label>
            {copy && (
              <>
                <label className="debug-check debug-check-nested">
                  <input type="checkbox" checked={shareProcesses} onChange={(e) => setShareProcesses(e.target.checked)} />
                  <span>Share the process namespace <span className="muted">(--share-processes)</span></span>
                </label>
                <label className="debug-inline-field debug-check-nested">
                  <span className="muted">Copy name</span>
                  <input type="text" className="mono" value={copyName} onChange={(e) => setCopyName(e.target.value)} spellCheck={false} />
                </label>
              </>
            )}
          </div>

          <label className="debug-field">
            <span className="debug-field-label">Shell</span>
            <input type="text" className="mono" value={shell} onChange={(e) => setShell(e.target.value)} placeholder={DEFAULT_DEBUG_SHELL} spellCheck={false} />
          </label>

          <div className="debug-command">
            {result.error ? (
              <p className="debug-command-error" role="alert">{result.error}</p>
            ) : (
              <pre className="debug-command-text mono" aria-label="kubectl debug command">{result.command}</pre>
            )}
            <button
              type="button"
              className="btn btn-primary debug-copy-btn"
              disabled={!result.command}
              onClick={() => copyText(result.command).then(setCopied)}
            >
              {copied ? 'Copied' : 'Copy'}
            </button>
          </div>
          {result.notes.map((n) => <p key={n} className="debug-field-hint">{n}</p>)}

          <div className="debug-note">
            {copy ? (
              <p>
                This creates a new pod named <span className="mono">{copyName || defaultCopyName(pod)}</span> and needs
                permission to create pods. The original pod is not changed. Delete the copy when you are done.
              </p>
            ) : (
              <p>
                Starting a debug container is a write: it needs permission to patch the
                {' '}<span className="mono">pods/ephemeralcontainers</span> subresource. An ephemeral container cannot be
                removed once added; it stays on the pod until the pod is deleted. Use
                {' '}<strong>Debug a copy of the pod</strong> to leave this pod untouched.
              </p>
            )}
            <AccessHint access={access} copy={copy} />
          </div>
        </div>

        <footer className="scope-picker-actions">
          <button type="button" className="btn btn-ghost" onClick={onClose}>Close</button>
        </footer>
      </div>
    </div>,
    document.body,
  )
}
