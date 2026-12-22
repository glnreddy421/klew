import { useEffect, useRef, useState } from 'react'
import { useScopeBrowse } from '../../context/ScopeBrowseContext.jsx'
import {
  isResourceNavFilterActive,
  resetResourceNavFilter,
  setResourceNavFilter,
  setResourceNavGroupHidden,
  useResourceNavFilter,
} from '../../lib/resourceNavFilter.js'
import { ResourceCategoryIcon } from '../ResourceCategoryIcon.jsx'

const OPTIONS = [
  { key: 'hideUnavailable', label: 'Hide kinds not on this cluster', detail: 'Built-in kinds this API server does not serve.' },
  { key: 'hideLegacy', label: 'Hide legacy kinds', detail: 'Older APIs with a newer replacement.' },
  { key: 'hideCustom', label: 'Hide custom resources', detail: 'Kinds added by CRDs.' },
]

function Check({ on }) {
  return <span className="explorer-filter-check" aria-hidden="true">{on ? '✓' : ''}</span>
}

/** Filter menu for the Resources sidebar: which groups and kinds to show (display only). */
export function ResourceNavFilterButton() {
  const filter = useResourceNavFilter()
  const groups = useScopeBrowse()?.nav?.categories || []
  const [open, setOpen] = useState(false)
  const rootRef = useRef(null)
  const active = isResourceNavFilterActive(filter)
  const hidden = new Set(filter.hiddenGroups || [])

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
    <div className="explorer-filter" ref={rootRef}>
      <button
        type="button"
        className={`explorer-filter-btn ${active ? 'is-active' : ''} ${open ? 'is-open' : ''}`}
        onClick={() => setOpen((v) => !v)}
        aria-haspopup="menu"
        aria-expanded={open}
        aria-label={active ? 'Filter resources (on)' : 'Filter resources'}
        title="Filter"
      >
        <svg viewBox="0 0 16 16" width="15" height="15" fill="none" stroke="currentColor" strokeWidth="1.4" aria-hidden="true">
          <path d="M2.5 4.5h11M4.5 8h7M6.5 11.5h3" strokeLinecap="round" />
        </svg>
        {active && <span className="explorer-filter-dot" aria-hidden="true" />}
      </button>
      {open && (
        <div className="explorer-filter-menu" role="menu" aria-label="Filter resources">
          {groups.length > 0 && (
            <>
              <p className="explorer-filter-heading">Groups</p>
              {groups.map((g) => (
                <button
                  key={g.id}
                  type="button"
                  role="menuitemcheckbox"
                  aria-checked={!hidden.has(g.id)}
                  className="explorer-filter-item is-compact"
                  onClick={() => setResourceNavGroupHidden(g.id, !hidden.has(g.id))}
                >
                  <Check on={!hidden.has(g.id)} />
                  <ResourceCategoryIcon categoryId={g.id} size={14} title={g.label} />
                  <span className="explorer-filter-label">{g.label}</span>
                </button>
              ))}
              <div className="explorer-filter-sep" role="separator" />
            </>
          )}
          <p className="explorer-filter-heading">Kinds</p>
          {OPTIONS.map((o) => (
            <button
              key={o.key}
              type="button"
              role="menuitemcheckbox"
              aria-checked={Boolean(filter[o.key])}
              className="explorer-filter-item"
              onClick={() => setResourceNavFilter({ [o.key]: !filter[o.key] })}
            >
              <Check on={Boolean(filter[o.key])} />
              <span className="explorer-filter-text">
                <span className="explorer-filter-label">{o.label}</span>
                <span className="explorer-filter-detail">{o.detail}</span>
              </span>
            </button>
          ))}
          {active && (
            <>
              <div className="explorer-filter-sep" role="separator" />
              <button type="button" role="menuitem" className="explorer-filter-item is-compact" onClick={resetResourceNavFilter}>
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
