import { useEffect, useMemo, useRef, useState } from 'react'
import { HeaderSlot } from '../../context/HeaderSlotContext.jsx'
import { useDebugContainers } from '../../hooks/useDebugContainers.js'
import {
  DEBUG_STATES,
  DEBUG_STATE_LABELS,
  debugOutcome,
  debugRowKey,
  debugScopeNotes,
  debugStateCounts,
  filterDebugContainers,
} from '../../lib/debugContainers.js'
import { buildInspectKey } from '../../lib/matches.js'
import { RefreshButton } from '../RefreshButton.jsx'
import { DataAgeLabel } from '../DataAgeLabel.jsx'
import { LoadingState } from '../LoadingSpinner.jsx'

function formatTime(iso) {
  if (!iso) return ''
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleString(undefined, { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' })
}

function EmptyState({ onBrowsePods }) {
  return (
    <div className="debug-empty">
      <h3>No debug containers</h3>
      <p>
        No pod in this cluster has an ephemeral (debug) container. Debug containers are added with
        {' '}<code>kubectl debug</code> and stay on the pod until the pod is deleted.
      </p>
      <p>
        To build a debug command, open a pod in the inspector and choose <strong>Debug</strong>.
        Klew writes the command for you to run; it never starts a container itself.
      </p>
      {onBrowsePods && (
        <button type="button" className="btn btn-primary" onClick={onBrowsePods}>Browse pods</button>
      )}
    </div>
  )
}

const TARGET_OPTIONS = [
  { value: '', label: 'Any target' },
  { value: 'with', label: 'Targets a container' },
  { value: 'without', label: 'No target' },
]

function Check({ on }) {
  return <span className="explorer-filter-check" aria-hidden="true">{on ? '✓' : ''}</span>
}

/** Filter menu for the debug list: which states and targets to show. */
function DebugFilterButton({ counts, hiddenStates, onToggleState, target, onTargetChange, onReset }) {
  const [open, setOpen] = useState(false)
  const rootRef = useRef(null)
  const active = hiddenStates.length > 0 || target !== ''

  useEffect(() => {
    if (!open) return undefined
    const onDown = (e) => {
      if (!rootRef.current?.contains(e.target)) setOpen(false)
    }
    const onKey = (e) => {
      if (e.key === 'Escape') setOpen(false)
    }
    document.addEventListener('mousedown', onDown)
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('mousedown', onDown)
      document.removeEventListener('keydown', onKey)
    }
  }, [open])

  return (
    <div className="explorer-filter debug-filter" ref={rootRef}>
      <button
        type="button"
        className={`explorer-filter-btn scope-toolbar-btn ${active ? 'is-active' : ''} ${open ? 'is-open' : ''}`}
        onClick={() => setOpen((v) => !v)}
        aria-haspopup="menu"
        aria-expanded={open}
        aria-label={active ? 'Filter debug containers (on)' : 'Filter debug containers'}
        title="Filter"
      >
        <svg viewBox="0 0 16 16" width="15" height="15" fill="none" stroke="currentColor" strokeWidth="1.4" aria-hidden="true">
          <path d="M2.5 4.5h11M4.5 8h7M6.5 11.5h3" strokeLinecap="round" />
        </svg>
        {active && <span className="explorer-filter-dot" aria-hidden="true" />}
      </button>
      {open && (
        <div className="explorer-filter-menu debug-filter-menu" role="menu" aria-label="Filter debug containers">
          <p className="explorer-filter-heading">State</p>
          {DEBUG_STATES.map((s) => {
            const shown = !hiddenStates.includes(s)
            return (
              <button
                key={s}
                type="button"
                role="menuitemcheckbox"
                aria-checked={shown}
                className="explorer-filter-item is-compact"
                onClick={() => onToggleState(s)}
              >
                <Check on={shown} />
                <span className={`debug-state tone-${s}`}>{DEBUG_STATE_LABELS[s]}</span>
                <span className="debug-filter-count muted">{counts[s] || 0}</span>
              </button>
            )
          })}
          <div className="explorer-filter-sep" role="separator" />
          <p className="explorer-filter-heading">Target</p>
          {TARGET_OPTIONS.map((o) => (
            <button
              key={o.value || 'any'}
              type="button"
              role="menuitemradio"
              aria-checked={target === o.value}
              className="explorer-filter-item is-compact"
              onClick={() => onTargetChange(o.value)}
            >
              <Check on={target === o.value} />
              <span className="explorer-filter-label">{o.label}</span>
            </button>
          ))}
          {active && (
            <>
              <div className="explorer-filter-sep" role="separator" />
              <button type="button" role="menuitem" className="explorer-filter-item is-compact" onClick={onReset}>
                <Check on={false} />
                <span className="explorer-filter-label">Show everything</span>
              </button>
            </>
          )}
        </div>
      )}
    </div>
  )
}

/**
 * Read-only list of every ephemeral (debug) container on pods you can list.
 * Like the kind lists, its title, search, namespace and filter sit in the
 * toolbar row; the namespace comes from the shared browse scope.
 */
export function DebugContainersPanel({ cluster, browseScope, query = '', onInspect, onBrowsePods }) {
  const data = useDebugContainers({ cluster, browseScope })
  const [hiddenStates, setHiddenStates] = useState([])
  const [target, setTarget] = useState('')

  const counts = useMemo(() => debugStateCounts(data.items), [data.items])
  const rows = useMemo(
    () => filterDebugContainers(data.items, { hiddenStates, target, query }),
    [data.items, hiddenStates, target, query],
  )
  const notes = debugScopeNotes(data)
  const firstLoad = data.loading && data.updatedAt === 0
  const filtered = rows.length !== data.items.length

  return (
    <section className="debug-panel" aria-label="Debug containers">
      <HeaderSlot name="entity-title">
        <h4
          className="entity-kind-badge"
          title={filtered ? `${rows.length} shown of ${data.items.length}` : 'Ephemeral (debug) containers in scope'}
        >
          <span className="entity-kind-badge-label">Debug containers</span>
          <span className="entity-kind-badge-count">
            {firstLoad ? '…' : filtered ? `${rows.length}/${data.items.length}` : data.items.length}
          </span>
        </h4>
      </HeaderSlot>
      <HeaderSlot name="entity-tools">
        <DebugFilterButton
          counts={counts}
          hiddenStates={hiddenStates}
          onToggleState={(s) => setHiddenStates((prev) => (
            prev.includes(s) ? prev.filter((x) => x !== s) : [...prev, s]
          ))}
          target={target}
          onTargetChange={setTarget}
          onReset={() => {
            setHiddenStates([])
            setTarget('')
          }}
        />
        <RefreshButton
          onClick={data.refresh}
          spinning={data.loading}
          title="Refresh debug containers"
          className="icon-refresh-btn scope-toolbar-refresh-btn"
        />
        {data.updatedAt > 0 && <DataAgeLabel updatedAt={data.updatedAt} className="scope-toolbar-hint" />}
      </HeaderSlot>

      {notes.map((n) => <p key={n} className="debug-panel-note">{n}</p>)}

      {firstLoad ? (
        <LoadingState message="Looking for debug containers…" compact />
      ) : data.accessState === 'forbidden' ? (
        <div className="debug-empty">
          <h3>Access denied</h3>
          <p>Your identity cannot list pods in any namespace in scope, so Klew cannot look for debug containers.</p>
        </div>
      ) : data.accessState === 'error' ? (
        <div className="debug-empty">
          <h3>Could not list pods</h3>
          <p className="mono">{data.error}</p>
        </div>
      ) : data.items.length === 0 ? (
        <EmptyState onBrowsePods={onBrowsePods} />
      ) : rows.length === 0 ? (
        <p className="debug-panel-note">No debug containers match the search or filters.</p>
      ) : (
        <div className="debug-table-wrap">
          <table className="debug-table">
            <thead>
              <tr>
                <th scope="col">Namespace</th>
                <th scope="col">Pod</th>
                <th scope="col">Container</th>
                <th scope="col">Image</th>
                <th scope="col">Target</th>
                <th scope="col">State</th>
                <th scope="col">Started</th>
                <th scope="col">Exit / reason</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((r) => (
                <tr
                  key={debugRowKey(r)}
                  tabIndex={0}
                  className="debug-row"
                  title={`Open Pod/${r.pod} in the inspector`}
                  onClick={() => onInspect?.(buildInspectKey('Pod', r.pod, r.namespace))}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter' || e.key === ' ') {
                      e.preventDefault()
                      onInspect?.(buildInspectKey('Pod', r.pod, r.namespace))
                    }
                  }}
                >
                  <td className="mono">{r.namespace}</td>
                  <td className="mono">{r.pod}</td>
                  <td className="mono">{r.name}</td>
                  <td className="mono debug-cell-image" title={r.image}>{r.image}</td>
                  <td className="mono">{r.target || <span className="muted">none</span>}</td>
                  <td><span className={`debug-state tone-${r.state}`}>{DEBUG_STATE_LABELS[r.state] || r.state}</span></td>
                  <td title={r.startedAt}>{formatTime(r.startedAt)}</td>
                  <td title={r.message || undefined}>{debugOutcome(r)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}
