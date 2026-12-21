import { useMemo, useState } from 'react'
import { useDebugContainers } from '../../hooks/useDebugContainers.js'
import {
  DEBUG_STATES,
  DEBUG_STATE_LABELS,
  debugCountLabel,
  debugNamespaces,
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

/** Read-only list of every ephemeral (debug) container on pods you can list. */
export function DebugContainersPanel({ cluster, browseScope, onInspect, onBrowsePods }) {
  const data = useDebugContainers({ cluster, browseScope })
  const [namespace, setNamespace] = useState('')
  const [state, setState] = useState('')
  const [query, setQuery] = useState('')

  const namespaces = useMemo(() => debugNamespaces(data.items), [data.items])
  const counts = useMemo(() => debugStateCounts(data.items), [data.items])
  const rows = useMemo(
    () => filterDebugContainers(data.items, { namespace, state, query }),
    [data.items, namespace, state, query],
  )
  const notes = debugScopeNotes(data)
  const firstLoad = data.loading && data.updatedAt === 0

  return (
    <section className="debug-panel" aria-labelledby="debug-panel-title">
      <header className="debug-panel-header">
        <h2 id="debug-panel-title">
          Debug containers
          <span className="debug-panel-count" aria-label={`${rows.length} shown of ${data.items.length}`}>
            {debugCountLabel(rows.length, data.items.length)}
          </span>
        </h2>
        <div className="debug-panel-tools">
          {data.updatedAt > 0 && <DataAgeLabel updatedAt={data.updatedAt} className="scope-toolbar-hint" />}
          <RefreshButton onClick={data.refresh} spinning={data.loading} title="Refresh debug containers" />
        </div>
      </header>

      {data.items.length > 0 && (
        <div className="debug-panel-filters">
          <label>
            <span className="muted">Namespace</span>
            <select value={namespace} onChange={(e) => setNamespace(e.target.value)}>
              <option value="">All ({namespaces.length})</option>
              {namespaces.map((ns) => <option key={ns} value={ns}>{ns}</option>)}
            </select>
          </label>
          <div className="scope-lens-toggle" role="group" aria-label="State">
            <button type="button" className={`scope-lens-btn ${state === '' ? 'is-active' : ''}`} aria-pressed={state === ''} onClick={() => setState('')}>
              All
            </button>
            {DEBUG_STATES.map((s) => (
              <button key={s} type="button" className={`scope-lens-btn ${state === s ? 'is-active' : ''}`} aria-pressed={state === s} onClick={() => setState(s)}>
                {DEBUG_STATE_LABELS[s]} {counts[s]}
              </button>
            ))}
          </div>
          <input
            type="search"
            className="debug-panel-search"
            placeholder="Filter by pod, container or image"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            aria-label="Filter debug containers"
          />
        </div>
      )}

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
        <p className="debug-panel-note">No debug containers match these filters.</p>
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
