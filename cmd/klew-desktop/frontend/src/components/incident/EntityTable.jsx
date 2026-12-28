import { useCallback, useEffect, useId, useMemo, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import { HeaderSlot } from '../../context/HeaderSlotContext.jsx'
import { isAccessDenied, isAccessError, isUnavailable, kindDisplayLabel, resourceMetadataTitle } from '../../lib/resourceCatalog.js'
import { singleBrowseScope, normalizeBrowseScope } from '../../lib/browseScope.js'
import {
  enrichEntitiesForTable,
  formatConfigMapData,
  sortEntitiesForTable,
  tableCellValue,
  truncateSelector,
} from '../../lib/entityTable.js'
import { useEntityTableColumns } from '../../hooks/useEntityTableColumns.js'
import { useEntityTableColumnWidths } from '../../hooks/useEntityTableColumnWidths.js'
import {
  COLUMN_KEYBOARD_STEP,
  COLUMN_MAX_WIDTH,
  COLUMN_MIN_WIDTH,
  clampColumnWidth,
  completeColumnWidths,
  hasColumnWidths,
  measureHeaderWidths,
  measureNaturalColumnWidths,
  totalColumnWidth,
} from '../../lib/entityTableColumnWidths.js'
import { runPointerColResize } from '../../lib/paneDragResize.js'
import { EntityTableColumnPicker } from './EntityTableColumnPicker.jsx'
import { NodeConditionsCell, NodeNameCell, NodeResourceCell } from './NodeTableCells.jsx'
import { PodMetricCell } from '../metrics/ResourceMetricDisplay.jsx'
import { useLogStreamActions } from '../../context/LogStreamContext.jsx'
import { canStreamKind } from '../../lib/logStream.js'
import { animateIn } from '../../lib/motion.js'
import { buildPodCpuMetric, buildPodMemMetric } from '../../lib/metricDisplay.js'
import { SchedulingTableCell } from './SchedulingTableCells.jsx'
import { ContainerStatusIndicators } from './ContainerStatusIndicators.jsx'
import { DeploymentConditionIndicators } from './DeploymentConditionIndicators.jsx'
import { StreamLogsGlyph } from '../DockLauncher.jsx'
import { LoadingBar, ResourcePaneLoading } from '../LoadingSpinner.jsx'
import { ClusterFetchActions } from '../ClusterFetchPanel.jsx'
import { ResourceAccessPanel } from './ResourceAccessPanel.jsx'
import { rowKeysMatch } from '../../lib/matches.js'
import { canReachFrom, canReachTo } from '../../lib/reach.js'
import { rowInvestigateState } from '../../lib/investigable.js'
import { useInvestigable } from '../../context/InvestigableContext.jsx'
import { useOpenReach } from '../../context/ReachContext.jsx'

/** Fixed width for the log-stream checkbox column (not in column picker / persisted widths). */
const STREAM_PICK_COLUMN_PX = 40
/** Trailing header cell that holds the column picker. */
const TOOLS_COLUMN_PX = 36

function StatusCell({ row }) {
  const tone = row.status || 'unknown'
  const label = row.table?.statusLabel || '—'
  return (
    <span className={`entity-table-status status-${tone === 'degraded' ? 'warning' : tone}`}>
      <span className="entity-table-status-led" aria-hidden="true" />
      {label}
    </span>
  )
}

function NamespaceCell({ row, browseScope, onBrowseScopeChange }) {
  const ns = tableCellValue(row, 'namespace')
  if (!ns || ns === '—') {
    return <span className="entity-table-ns-empty">—</span>
  }

  const current = normalizeBrowseScope(browseScope)
  const isCurrent = current.mode === 'single' && current.namespace === ns

  return (
    <button
      type="button"
      className={['entity-table-ns-link', isCurrent ? 'is-current' : ''].filter(Boolean).join(' ')}
      title={isCurrent ? ns : `Switch scope to ${ns}`}
      onClick={(e) => {
        e.stopPropagation()
        if (!isCurrent) onBrowseScopeChange?.(singleBrowseScope(ns))
      }}
    >
      {ns}
    </button>
  )
}

/** Right-edge grip: drag to resize, double-click (or Enter) to fit content, arrows to nudge. */
function ColumnResizeHandle({ col, width, onResizeStart, onFit, onNudge }) {
  return (
    <span
      className="entity-table-col-resize"
      role="separator"
      aria-orientation="vertical"
      aria-label={`Resize ${col.label} column`}
      aria-valuenow={width}
      aria-valuemin={COLUMN_MIN_WIDTH}
      aria-valuemax={COLUMN_MAX_WIDTH}
      tabIndex={0}
      title="Drag to resize · double-click to fit content"
      onPointerDown={(e) => {
        if (e.button !== 0) return
        e.stopPropagation()
        onResizeStart(col.id, e)
      }}
      onClick={(e) => e.stopPropagation()}
      onDoubleClick={(e) => {
        e.stopPropagation()
        onFit(col.id)
      }}
      onKeyDown={(e) => {
        if (e.key === 'ArrowLeft' || e.key === 'ArrowRight') {
          e.preventDefault()
          onNudge(col.id, e.key === 'ArrowRight' ? COLUMN_KEYBOARD_STEP : -COLUMN_KEYBOARD_STEP)
        } else if (e.key === 'Enter') {
          e.preventDefault()
          onFit(col.id)
        }
      }}
    />
  )
}

/** Header checkbox for the pick column: all, none, or some (indeterminate). */
function SelectAllCheckbox({ total, picked, onChange }) {
  const ref = useRef(null)
  const all = total > 0 && picked === total
  const some = picked > 0 && !all
  useEffect(() => {
    if (ref.current) ref.current.indeterminate = some
  }, [some])
  return (
    <label className="entity-table-stream-pick" title={all ? 'Clear selection' : 'Select all rows'}>
      <input
        ref={ref}
        type="checkbox"
        checked={all}
        disabled={total === 0}
        onChange={onChange}
        aria-label={all ? 'Clear selection' : `Select all ${total} rows`}
      />
    </label>
  )
}

/** Right-click menu on a column header: hide it or fit its width. */
/** Menu at the pointer; closes on Escape, a click elsewhere, scroll or resize. */
function PointerMenu({ at, label, items, onClose }) {
  const ref = useRef(null)
  useEffect(() => {
    if (!at) return undefined
    ref.current?.querySelector('button:not(:disabled)')?.focus()
    function onDoc(e) {
      if (!ref.current?.contains(e.target)) onClose()
    }
    function onKey(e) {
      if (e.key === 'Escape') onClose()
    }
    document.addEventListener('mousedown', onDoc)
    document.addEventListener('keydown', onKey)
    window.addEventListener('blur', onClose)
    window.addEventListener('resize', onClose)
    document.addEventListener('scroll', onClose, true)
    return () => {
      document.removeEventListener('mousedown', onDoc)
      document.removeEventListener('keydown', onKey)
      window.removeEventListener('blur', onClose)
      window.removeEventListener('resize', onClose)
      document.removeEventListener('scroll', onClose, true)
    }
  }, [at, onClose])

  if (!at) return null
  const left = Math.max(8, Math.min(at.x, window.innerWidth - 220))
  const top = Math.max(8, Math.min(at.y, window.innerHeight - 30 - 32 * items.length))
  return createPortal(
    <div ref={ref} className="entity-table-header-menu" role="menu" aria-label={label} style={{ left, top }}>
      {items.map((item) => (
        <button
          key={item.label}
          type="button"
          role="menuitem"
          className="entity-table-header-menu-item"
          disabled={item.disabled}
          title={item.title}
          onClick={() => { onClose(); item.onSelect() }}
        >
          {item.label}
        </button>
      ))}
    </div>,
    document.body,
  )
}

function ColumnHeaderMenu({ menu, onHide, onFit, onClose }) {
  const items = []
  if (menu) {
    const { col, canHide } = menu
    items.push({
      label: `Hide “${col.label}”`,
      disabled: !canHide,
      title: canHide ? undefined : (col.required ? 'This column is always shown' : 'At least one column stays visible'),
      onSelect: () => onHide(col.id),
    })
    if (onFit) items.push({ label: 'Fit width to content', onSelect: () => onFit(col.id) })
  }
  return <PointerMenu at={menu} label={`${menu?.col.label} column`} items={items} onClose={onClose} />
}

/** What a table row offers on right-click. */
function rowMenuItems(row, { openReach, investigable, kindGroup }) {
  const items = []
  if (!row?.namespace) return items
  if (investigable?.investigate && rowInvestigateState(investigable.index, row, kindGroup, { loaded: investigable.loaded }).ok) {
    items.push({ label: 'Investigate', onSelect: () => investigable.investigate(row) })
  }
  if (openReach && canReachFrom(row.kind)) items.push({ label: 'Can this reach…', onSelect: () => openReach({ from: row }) })
  if (openReach && canReachTo(row.kind)) items.push({ label: 'Can something reach this…', onSelect: () => openReach({ to: row }) })
  return items
}

function SortableColumnHeader({ col, sort, onSort, width, resize, onContextMenu }) {
  const active = sort.columnId === col.id
  const ascending = active && sort.direction === 'asc'
  const descending = active && sort.direction === 'desc'

  return (
    <th
      key={col.id}
      data-col-id={col.id}
      className={[col.className, 'entity-table-sortable', active ? 'is-sorted' : ''].filter(Boolean).join(' ')}
      aria-sort={active ? (ascending ? 'ascending' : 'descending') : 'none'}
      onContextMenu={onContextMenu ? (e) => {
        e.preventDefault()
        onContextMenu(col, e.clientX, e.clientY)
      } : undefined}
    >
      <button
        type="button"
        className="entity-table-sort-btn"
        onClick={() => onSort(col.id)}
        title={`Sort by ${col.label}`}
      >
        <span className="entity-table-sort-label">{col.label}</span>
        <span className="entity-table-sort-icons" aria-hidden="true">
          <span className={['entity-table-sort-arrow', 'up', ascending ? 'active' : ''].filter(Boolean).join(' ')}>▲</span>
          <span className={['entity-table-sort-arrow', 'down', descending ? 'active' : ''].filter(Boolean).join(' ')}>▼</span>
        </span>
      </button>
      {resize && <ColumnResizeHandle col={col} width={width} {...resize} />}
    </th>
  )
}


function TableCellClip({ value, className = '', mono = false }) {
  const text = value ?? '—'
  return (
    <span className={['entity-table-cell-clip', mono ? 'mono' : ''].filter(Boolean).join(' ')}>
      {text}
    </span>
  )
}

function SelectorTooltip({ value, tipId, coords }) {
  return createPortal(
    <div
      className="entity-table-selector-tooltip entity-table-selector-tooltip-fixed"
      role="tooltip"
      id={tipId}
      style={{ left: coords.x, top: coords.y }}
    >
      <div className="entity-table-selector-tooltip-k">Selector</div>
      <div className="entity-table-selector-tooltip-v mono">{value}</div>
    </div>,
    document.body,
  )
}

function SelectorCell({ row }) {
  const full = tableCellValue(row, 'selector')
  const [open, setOpen] = useState(false)
  const [coords, setCoords] = useState({ x: 0, y: 0 })
  const triggerRef = useRef(null)
  const tipId = useId()

  if (!full || full === '—') {
    return <span className="entity-table-selector-empty">—</span>
  }

  const short = truncateSelector(full, 18)
  const truncated = short !== full

  function showTooltip() {
    const rect = triggerRef.current?.getBoundingClientRect()
    if (rect) {
      setCoords({
        x: rect.left,
        y: rect.top - 8,
      })
    }
    setOpen(true)
  }

  return (
    <span
      ref={triggerRef}
      className="entity-table-selector"
      onMouseEnter={truncated ? showTooltip : undefined}
      onMouseLeave={() => setOpen(false)}
      onFocus={truncated ? showTooltip : undefined}
      onBlur={() => setOpen(false)}
      onClick={(e) => e.stopPropagation()}
      tabIndex={truncated ? 0 : -1}
      aria-label={truncated ? `Selector: ${full}` : undefined}
      aria-describedby={open ? tipId : undefined}
    >
      <svg
        className="entity-table-selector-icon"
        viewBox="0 0 16 16"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.5"
        aria-hidden="true"
      >
        <path d="M3.5 4.5h9M3.5 8h6M3.5 11.5h8" strokeLinecap="round" />
      </svg>
      <span className="entity-table-selector-text">{short}</span>
      {open && truncated && <SelectorTooltip value={full} tipId={tipId} coords={coords} />}
    </span>
  )
}

function ConfigMapDataKeysPopover({ entries, tipId, coords, above }) {
  return createPortal(
    <div
      className={[
        'entity-table-configmap-popover',
        above ? 'is-above' : '',
      ].filter(Boolean).join(' ')}
      role="tooltip"
      id={tipId}
      style={{ left: coords.x, top: coords.y }}
    >
      <div className="entity-table-configmap-popover-title">Data Keys</div>
      <div className="entity-table-configmap-popover-scroll">
        <table className="entity-table-configmap-tooltip-table">
          <thead>
            <tr>
              <th>Key</th>
              <th>Value</th>
              <th>Size</th>
            </tr>
          </thead>
          <tbody>
            {entries.map((entry) => (
              <tr key={entry.key}>
                <td className="mono entity-table-configmap-key">{entry.key}</td>
                <td className="mono entity-table-configmap-value" title={entry.value || ''}>
                  {entry.value || '—'}
                </td>
                <td className="mono entity-table-configmap-size">{entry.sizeBytes} bytes</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>,
    document.body,
  )
}

function ConfigMapDataKeysCell({ row }) {
  const entries = row.table?.dataKeysDetail || row.configMapData || []
  const summary = formatConfigMapData(entries)
  const [open, setOpen] = useState(false)
  const [coords, setCoords] = useState({ x: 0, y: 0, above: false })
  const triggerRef = useRef(null)
  const tipId = useId()

  if (!entries.length) {
    return <span className="entity-table-cell-clip">—</span>
  }

  function showPopover() {
    const rect = triggerRef.current?.getBoundingClientRect()
    if (!rect) return
    const popoverWidth = Math.min(560, window.innerWidth - 24)
    const spaceBelow = window.innerHeight - rect.bottom
    const above = spaceBelow < 220 && rect.top > spaceBelow
    const x = Math.max(12, Math.min(rect.left, window.innerWidth - popoverWidth - 12))
    setCoords({
      x,
      y: above ? rect.top - 8 : rect.bottom + 8,
      above,
    })
    setOpen(true)
  }

  return (
    <span
      ref={triggerRef}
      className="entity-table-configmap-data"
      onMouseEnter={showPopover}
      onMouseLeave={() => setOpen(false)}
      onFocus={showPopover}
      onBlur={() => setOpen(false)}
      onClick={(e) => e.stopPropagation()}
      tabIndex={0}
      aria-describedby={open ? tipId : undefined}
    >
      <button type="button" className="entity-table-configmap-pill" tabIndex={-1}>
        {summary}
      </button>
      {open && (
        <ConfigMapDataKeysPopover
          entries={entries}
          tipId={tipId}
          coords={coords}
          above={coords.above}
        />
      )}
    </span>
  )
}

function ControlledByCell({ row, onInspect }) {
  const label = row.table?.controlledBy || '—'
  const inspectKey = row.table?.controlledByKey
  const title = row.table?.controlledByTitle || label
  if (!inspectKey || label === '—') {
    return <span className="entity-table-owner-empty">—</span>
  }
  return (
    <button
      type="button"
      className="entity-table-owner-link"
      title={title}
      onClick={(e) => {
        e.stopPropagation()
        onInspect?.(inspectKey)
      }}
    >
      {label}
    </button>
  )
}

function TableRow({
  row,
  selected,
  picked = false,
  streamPickEnabled = false,
  onToggleStreamPick,
  columns,
  onSelect,
  onInspect,
  onMenu,
  browseScope,
  onBrowseScopeChange,
}) {
  return (
    <tr
      className={[
        'entity-table-row',
        selected ? 'selected' : '',
        picked ? 'picked' : '',
      ].filter(Boolean).join(' ')}
      onClick={(e) => onSelect?.(row.key, e)}
      onContextMenu={(e) => onMenu?.(row, e)}
      tabIndex={0}
      role="row"
      aria-selected={selected}
      onKeyDown={(e) => {
        if (e.key === 'Enter' || e.key === ' ') {
          e.preventDefault()
          onSelect?.(row.key)
        }
      }}
    >
      {streamPickEnabled && (
        <td
          className="entity-table-col-stream-pick"
          onClick={(e) => e.stopPropagation()}
          onKeyDown={(e) => e.stopPropagation()}
        >
          <label className="entity-table-stream-pick">
            <input
              type="checkbox"
              checked={picked}
              onChange={(e) => {
                e.stopPropagation()
                onToggleStreamPick?.(row.key, e)
              }}
              aria-label={`Include ${row.kind}/${row.name} in live log stream`}
            />
          </label>
        </td>
      )}
      {columns.map((col) => {
        switch (col.id) {
          case 'name':
            return (
              <td key={col.id} className={col.className} title={row.name}>
                {row.kind === 'Node' ? (
                  <NodeNameCell row={row} />
                ) : (
                  <span className="entity-table-name">{row.name}</span>
                )}
              </td>
            )
          case 'status':
            return (
              <td key={col.id} className={col.className}>
                <StatusCell row={row} />
              </td>
            )
          case 'containers':
            return (
              <td key={col.id} className={col.className}>
                <ContainerStatusIndicators containers={row.table?.containers || []} />
              </td>
            )
          case 'cpu':
            if (row.kind === 'Node') {
              return (
                <td key={col.id} className={col.className}>
                  <NodeResourceCell
                    capacity={row.nodeResources?.capacityCpuMilli}
                    allocatable={row.nodeResources?.allocatableCpuMilli}
                  />
                </td>
              )
            }
            if (row.kind === 'Pod') {
              return (
                <td key={col.id} className={col.className}>
                  <PodMetricCell
                    metric={buildPodCpuMetric(row)}
                    fallback={tableCellValue(row, col.id)}
                  />
                </td>
              )
            }
            return (
              <td key={col.id} className={col.className}>
                <TableCellClip mono value={tableCellValue(row, col.id)} />
              </td>
            )
          case 'memory':
            if (row.kind === 'Node') {
              return (
                <td key={col.id} className={col.className}>
                  <NodeResourceCell
                    capacity={row.nodeResources?.capacityMemoryBytes}
                    allocatable={row.nodeResources?.allocatableMemoryBytes}
                  />
                </td>
              )
            }
            if (row.kind === 'Pod') {
              return (
                <td key={col.id} className={col.className}>
                  <PodMetricCell
                    metric={buildPodMemMetric(row)}
                    fallback={tableCellValue(row, col.id)}
                  />
                </td>
              )
            }
            return (
              <td key={col.id} className={col.className}>
                <TableCellClip mono value={tableCellValue(row, col.id)} />
              </td>
            )
          case 'disk':
            return (
              <td key={col.id} className={col.className}>
                {row.kind === 'Node' ? (
                  <NodeResourceCell
                    capacity={row.nodeResources?.capacityDiskBytes}
                    allocatable={row.nodeResources?.allocatableDiskBytes}
                  />
                ) : (
                  <TableCellClip mono value={tableCellValue(row, col.id)} />
                )}
              </td>
            )
          case 'taints':
          case 'nodeSelector':
          case 'tolerations':
          case 'affinity':
            return (
              <td key={col.id} className={col.className}>
                <SchedulingTableCell row={row} columnId={col.id} />
              </td>
            )
          case 'qos':
          case 'age':
          case 'duration':
          case 'lastSchedule':
            return (
              <td key={col.id} className={col.className}>
                <TableCellClip mono value={tableCellValue(row, col.id)} />
              </td>
            )
          case 'controlledBy':
            return (
              <td key={col.id} className={col.className}>
                <ControlledByCell row={row} onInspect={onInspect} />
              </td>
            )
          case 'conditions':
            return (
              <td key={col.id} className={col.className}>
                {row.kind === 'Node' ? (
                  <NodeConditionsCell row={row} />
                ) : (
                  <DeploymentConditionIndicators conditions={row.table?.conditionsDetail || []} />
                )}
              </td>
            )
          case 'version':
          case 'roles':
            return (
              <td key={col.id} className={col.className}>
                <TableCellClip mono value={tableCellValue(row, col.id)} />
              </td>
            )
          case 'namespace':
            return (
              <td key={col.id} className={col.className}>
                <NamespaceCell
                  row={row}
                  browseScope={browseScope}
                  onBrowseScopeChange={onBrowseScopeChange}
                />
              </td>
            )
          case 'selector':
            return (
              <td key={col.id} className={col.className}>
                <SelectorCell row={row} />
              </td>
            )
          case 'dataKeys':
            return (
              <td key={col.id} className={col.className}>
                <ConfigMapDataKeysCell row={row} />
              </td>
            )
          case 'node':
          case 'desired':
          case 'current':
          case 'ready':
          case 'updated':
          case 'available':
          case 'misscheduled':
          case 'completions':
          case 'schedule':
          case 'suspend':
          case 'active':
          case 'restarts':
          case 'pods':
          case 'replicas':
          case 'type':
          case 'clusterIP':
          case 'ports':
          case 'externalIP':
          case 'endpoints':
          case 'service':
          case 'loadBalancers':
          case 'rules':
          case 'controller':
          case 'apiGroup':
          case 'scope':
          case 'parameterKind':
          case 'policyTypes':
          case 'provisioner':
          case 'reclaimPolicy':
          case 'volumeBindingMode':
          case 'defaultClass':
          case 'volume':
          case 'capacity':
          case 'accessModes':
          case 'storageClass':
          case 'claim':
          case 'keys':
          case 'secretType':
          case 'scaleTarget':
          case 'targets':
          case 'minPods':
          case 'maxPods':
          case 'hpaReplicas':
          case 'minAvailable':
          case 'maxUnavailable':
          case 'allowedDisruptions':
          case 'holder':
          case 'reason':
          case 'object':
          case 'message':
          case 'lastSeen':
          case 'secrets':
          case 'role':
          case 'subjects':
          case 'hard':
          case 'limits':
          case 'value':
          case 'globalDefault':
          case 'handler':
          case 'attacher':
          case 'pv':
          case 'attachRequired':
          case 'podInfoOnMount':
          case 'storageCapacity':
          case 'drivers':
          case 'group':
          case 'webhooks':
          case 'failurePolicy':
          case 'matchConstraints':
          case 'policy':
          case 'validationActions':
          case 'addressType':
          case 'chart':
          case 'revision':
          case 'chartVersion':
          case 'appVersion':
          case 'updated':
          case 'releases':
            return (
              <td key={col.id} className={col.className}>
                <TableCellClip mono value={tableCellValue(row, col.id)} />
              </td>
            )
          default: {
            const value = tableCellValue(row, col.id)
            if (value === '—') return <td key={col.id} className={col.className}>—</td>
            return (
              <td key={col.id} className={col.className}>
                <TableCellClip mono value={value} />
              </td>
            )
          }
        }
      })}
      <td className="entity-table-col-tools" aria-hidden="true" />
    </tr>
  )
}

/**
 * Tabular entity collection for table-oriented workspace layouts.
 */
export function EntityTable({
  kind,
  kindGroup,
  entities = [],
  filteredEntities = [],
  entitiesLoading = false,
  resourceCenterLoading = false,
  catalogPending = false,
  loadingHint,
  onRetry,
  onReconnect,
  onOpenProxySettings,
  reconnectBusy = false,
  refreshing = false,
  pods = [],
  inspectKey,
  browseScope,
  onBrowseScopeChange,
  onSelect,
  hasSearchQuery = '',
}) {
  const label = kindGroup?.label || (kind ? kindDisplayLabel(kind) : 'Resources')
  const resolvedKind = kind || kindGroup?.kind || ''
  const { columns, selectable, visibleIds, setVisibleIds } = useEntityTableColumns({
    kind: resolvedKind,
    kindGroup,
    browseScope,
  })
  const [sort, setSort] = useState({ columnId: 'name', direction: 'asc' })
  const tableRef = useRef(null)
  const { widths, previewWidths, commitWidths, setWidths, resetWidths } = useEntityTableColumnWidths(resolvedKind)
  const layoutIds = useMemo(
    () => columns.map((c) => c.id),
    [columns],
  )
  const manualWidths = hasColumnWidths(widths)

  /** Widths for every rendered column: saved, else as currently laid out. */
  const frozenWidths = useCallback(
    () => completeColumnWidths(widths, layoutIds, measureHeaderWidths(tableRef.current)),
    [layoutIds, widths],
  )

  // Widths freeze (switching to fixed layout) on the first real move, so a plain
  // click on the grip changes nothing; they persist once, when the drag ends.
  const startColumnResize = useCallback((colId, e) => {
    const base = frozenWidths()
    let moved = false
    runPointerColResize(e, {
      startX: e.clientX,
      startSize: base[colId],
      min: COLUMN_MIN_WIDTH,
      max: COLUMN_MAX_WIDTH,
      onSize: (w) => {
        moved = true
        previewWidths(() => ({ ...base, [colId]: Math.round(w) }))
      },
      onEnd: () => {
        if (moved) commitWidths()
      },
    })
  }, [commitWidths, frozenWidths, previewWidths])

  const fitColumn = useCallback((colId) => {
    const base = frozenWidths()
    const natural = measureNaturalColumnWidths(tableRef.current)
    if (natural[colId] == null) return
    setWidths(() => ({ ...base, [colId]: clampColumnWidth(natural[colId]) }))
  }, [frozenWidths, setWidths])

  const nudgeColumn = useCallback((colId, delta) => {
    const base = frozenWidths()
    setWidths(() => ({ ...base, [colId]: clampColumnWidth(base[colId] + delta) }))
  }, [frozenWidths, setWidths])

  const columnResize = useMemo(
    () => ({ onResizeStart: startColumnResize, onFit: fitColumn, onNudge: nudgeColumn }),
    [fitColumn, nudgeColumn, startColumnResize],
  )

  // Right-click a header to hide that column. Name (required) and the last
  // visible column cannot be hidden; the ⋮ picker brings columns back.
  const [headerMenu, setHeaderMenu] = useState(null)
  const closeHeaderMenu = useCallback(() => setHeaderMenu(null), [])
  const openHeaderMenu = useCallback((col, x, y) => {
    setHeaderMenu({ col, x, y, canHide: !col.required && visibleIds.length > 1 })
  }, [visibleIds.length])
  const hideColumn = useCallback((colId) => {
    if (visibleIds.length <= 1) return
    setVisibleIds(visibleIds.filter((id) => id !== colId))
  }, [visibleIds, setVisibleIds])

  const openReach = useOpenReach()
  const investigable = useInvestigable()
  const [rowMenu, setRowMenu] = useState(null)
  const closeRowMenu = useCallback(() => setRowMenu(null), [])
  const openRowMenu = useCallback((row, e) => {
    const items = rowMenuItems(row, { openReach, investigable, kindGroup })
    if (!items.length) return
    e.preventDefault()
    setRowMenu({ x: e.clientX, y: e.clientY, label: `${row.kind} ${row.name}`, items })
  }, [openReach, investigable, kindGroup])

  useEffect(() => {
    setSort({ columnId: 'name', direction: 'asc' })
  }, [resolvedKind])

  // Switching resource type fades the table in rather than swapping it.
  const sectionRef = useRef(null)
  const kindShown = useRef(resolvedKind)
  useEffect(() => {
    if (kindShown.current === resolvedKind) return
    kindShown.current = resolvedKind
    animateIn(sectionRef.current?.querySelector('.entity-table-body'), { y: 3 })
  }, [resolvedKind])

  const rows = useMemo(
    () => enrichEntitiesForTable(filteredEntities, pods, resolvedKind),
    [filteredEntities, pods, resolvedKind],
  )
  const sortedRows = useMemo(
    () => sortEntitiesForTable(rows, sort.columnId, sort.direction),
    [rows, sort.columnId, sort.direction],
  )

  // ⌘-click and shift-click pick several pods to stream together.
  const logStreamActions = useLogStreamActions()
  const multiPick = Boolean(logStreamActions) && canStreamKind(resolvedKind)
  const tableWidthPx = useMemo(
    () => (manualWidths
      ? STREAM_PICK_COLUMN_PX * (multiPick ? 1 : 0) + TOOLS_COLUMN_PX + totalColumnWidth(widths, layoutIds)
      : undefined),
    [manualWidths, multiPick, widths, layoutIds],
  )
  const [picked, setPicked] = useState(() => new Set())
  const pickAnchor = useRef('')
  useEffect(() => {
    setPicked(new Set())
    pickAnchor.current = ''
  }, [resolvedKind])
  useEffect(() => {
    setPicked((prev) => {
      if (!prev.size) return prev
      const live = new Set(sortedRows.map((r) => r.key))
      const next = new Set([...prev].filter((k) => live.has(k)))
      return next.size === prev.size ? prev : next
    })
  }, [sortedRows])
  const pickedResources = useMemo(
    () => sortedRows
      .filter((r) => picked.has(r.key))
      .map((r) => ({ kind: r.kind || resolvedKind, name: r.name, namespace: r.namespace === '—' ? '' : r.namespace })),
    [sortedRows, picked, resolvedKind],
  )
  useEffect(() => {
    logStreamActions?.setSelection('table', pickedResources)
  }, [logStreamActions, pickedResources])
  useEffect(() => () => logStreamActions?.setSelection('table', []), [logStreamActions])
  useEffect(() => {
    if (!picked.size) return undefined
    function onKey(e) {
      if (e.key === 'Escape') setPicked(new Set())
    }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  }, [picked.size])

  // Header box: picks every row in view, or clears them when all are picked.
  const pickedVisibleCount = useMemo(
    () => sortedRows.reduce((n, r) => (picked.has(r.key) ? n + 1 : n), 0),
    [sortedRows, picked],
  )
  const toggleAllPicked = useCallback(() => {
    if (!multiPick) return
    pickAnchor.current = ''
    setPicked(pickedVisibleCount === sortedRows.length
      ? new Set()
      : new Set(sortedRows.map((r) => r.key)))
  }, [multiPick, pickedVisibleCount, sortedRows])

  const toggleStreamPick = useCallback((key, e) => {
    if (!multiPick) return
    if (e?.shiftKey && pickAnchor.current) {
      const anchor = pickAnchor.current
      const from = sortedRows.findIndex((r) => r.key === anchor)
      const to = sortedRows.findIndex((r) => r.key === key)
      if (from >= 0 && to >= 0) {
        const [a, b] = from < to ? [from, to] : [to, from]
        setPicked(new Set(sortedRows.slice(a, b + 1).map((r) => r.key)))
      }
      return
    }
    setPicked((prev) => {
      const next = new Set(prev)
      if (next.has(key)) next.delete(key)
      else next.add(key)
      return next
    })
    pickAnchor.current = key
  }, [multiPick, sortedRows])

  function handleRowClick(key, e) {
    if (multiPick && e && (e.metaKey || e.ctrlKey)) {
      e.preventDefault()
      setPicked((prev) => {
        const next = new Set(prev)
        // Starting a pick includes the row already being inspected.
        if (!next.size && inspectKey && !rowKeysMatch(inspectKey, key)) {
          const current = sortedRows.find((r) => rowKeysMatch(inspectKey, r.key))
          if (current) next.add(current.key)
        }
        if (next.has(key)) next.delete(key)
        else next.add(key)
        return next
      })
      pickAnchor.current = key
      return
    }
    if (multiPick && e?.shiftKey) {
      e.preventDefault()
      const anchor = pickAnchor.current || sortedRows.find((r) => rowKeysMatch(inspectKey, r.key))?.key || key
      const from = sortedRows.findIndex((r) => r.key === anchor)
      const to = sortedRows.findIndex((r) => r.key === key)
      if (from >= 0 && to >= 0) {
        const [a, b] = from < to ? [from, to] : [to, from]
        setPicked(new Set(sortedRows.slice(a, b + 1).map((r) => r.key)))
      }
      return
    }
    if (picked.size) setPicked(new Set())
    pickAnchor.current = key
    onSelect?.(key)
  }

  function handleSort(columnId) {
    setSort((prev) => {
      if (prev.columnId === columnId) {
        return { columnId, direction: prev.direction === 'asc' ? 'desc' : 'asc' }
      }
      return { columnId, direction: 'asc' }
    })
  }

  const centerLoading = resourceCenterLoading || (entitiesLoading && sortedRows.length === 0)

  const accessBlocked = entities.length === 0
    && !entitiesLoading
    && !resourceCenterLoading
    && !catalogPending
    && (isAccessDenied(kindGroup) || isUnavailable(kindGroup) || isAccessError(kindGroup))

  const apiPath = kindGroup && (kindGroup.apiVersion || kindGroup.group)
    ? `${kindGroup.group || 'core'}/${kindGroup.resource || kind}`
    : kind
  const badgeTitle = [apiPath, kindGroup ? resourceMetadataTitle(kindGroup) : '']
    .filter(Boolean)
    .join('\n')

  return (
    <section ref={sectionRef} className="entity-table" aria-label={`${label} entities`}>
      {/* Kind, count and column controls live in the toolbar row, not a band of their own. */}
      <HeaderSlot name="entity-title">
        <h4 className="entity-kind-badge" title={badgeTitle}>
          <span className="entity-kind-badge-label">{label}</span>
          {resolvedKind === 'Endpoints' && (
            <span className="entity-table-legacy-tag">legacy</span>
          )}
          {!accessBlocked && (
            <span className="entity-kind-badge-count">
              {entitiesLoading && entities.length === 0 ? '…' : entities.length}
            </span>
          )}
        </h4>
      </HeaderSlot>
      <ColumnHeaderMenu
        menu={headerMenu}
        onHide={hideColumn}
        onFit={columnResize?.onFit}
        onClose={closeHeaderMenu}
      />
      <PointerMenu at={rowMenu} label={rowMenu?.label} items={rowMenu?.items || []} onClose={closeRowMenu} />

      <div className="entity-table-body">
        {accessBlocked ? (
          <ResourceAccessPanel
            kindGroup={kindGroup}
            onRetry={onRetry}
            onReconnect={onReconnect}
            onOpenProxySettings={onOpenProxySettings}
            reconnectBusy={reconnectBusy}
          />
        ) : centerLoading ? (
          <ResourcePaneLoading slowHint={loadingHint}>
            <ClusterFetchActions
              onReconnect={onReconnect}
              onOpenProxySettings={onOpenProxySettings}
              reconnectBusy={reconnectBusy}
            />
          </ResourcePaneLoading>
        ) : (
          <div className="entity-table-scroll">
            {picked.size > 0 && (
              <div className="entity-table-pickbar" role="toolbar" aria-label="Selected resources">
                <span className="entity-table-pickbar-count">
                  {picked.size} selected
                </span>
                <button
                  type="button"
                  className="btn btn-primary btn-sm entity-table-stream-logs-btn"
                  onClick={() => logStreamActions?.streamResources(pickedResources)}
                  title="Stream logs from the selected pods (⌘⇧L)"
                >
                  {resolvedKind === 'Pod' ? (
                    <>
                      <StreamLogsGlyph size={14} />
                      <span>Stream logs</span>
                    </>
                  ) : (
                    'Stream logs'
                  )}
                </button>
                <button type="button" className="btn btn-ghost btn-sm" onClick={() => setPicked(new Set())}>
                  Clear
                </button>
                <span className="entity-table-pickbar-hint muted">
                  Use the checkboxes or ⌘-click to add/remove · Shift-click a checkbox for a range · Esc to clear
                </span>
              </div>
            )}
            {refreshing && sortedRows.length > 0 && (
              <LoadingBar className="resource-pane-refresh-bar" label="Refreshing resources" />
            )}
            <table
              ref={tableRef}
              className={['entity-table-grid', manualWidths ? 'is-sized' : ''].filter(Boolean).join(' ')}
              style={manualWidths && tableWidthPx != null ? { width: `${tableWidthPx}px` } : undefined}
              data-inspector-keep
            >
              {manualWidths && (
                <colgroup>
                  {multiPick && <col className="col-stream-pick" style={{ width: `${STREAM_PICK_COLUMN_PX}px` }} />}
                  {layoutIds.map((id) => (
                    <col key={id} style={{ width: `${completeColumnWidths(widths, [id])[id]}px` }} />
                  ))}
                  <col className="col-tools" style={{ width: `${TOOLS_COLUMN_PX}px` }} />
                </colgroup>
              )}
              <thead>
                <tr>
                  {multiPick && (
                    <th className="entity-table-col-stream-pick" scope="col">
                      <SelectAllCheckbox
                        total={sortedRows.length}
                        picked={pickedVisibleCount}
                        onChange={toggleAllPicked}
                      />
                    </th>
                  )}
                  {columns.map((col) => (
                    <SortableColumnHeader
                      key={col.id}
                      col={col}
                      sort={sort}
                      onSort={handleSort}
                      width={widths[col.id]}
                      resize={columnResize}
                      onContextMenu={openHeaderMenu}
                    />
                  ))}
                  <th className="entity-table-col-tools" scope="col">
                    {selectable.length > 0 && (
                      <EntityTableColumnPicker
                        columns={selectable}
                        visibleIds={visibleIds}
                        onChange={setVisibleIds}
                        onAutoWidths={manualWidths ? resetWidths : undefined}
                      />
                    )}
                  </th>
                </tr>
              </thead>
              <tbody>
                {sortedRows.map((row) => (
                  <TableRow
                    key={row.key}
                    row={row}
                    columns={columns}
                    selected={rowKeysMatch(inspectKey, row.key)}
                    picked={picked.has(row.key)}
                    streamPickEnabled={multiPick}
                    onToggleStreamPick={toggleStreamPick}
                    onSelect={handleRowClick}
                    onInspect={onSelect}
                    onMenu={openRowMenu}
                    browseScope={browseScope}
                    onBrowseScopeChange={onBrowseScopeChange}
                  />
                ))}
              </tbody>
            </table>
            {!entitiesLoading && !sortedRows.length && hasSearchQuery && (
              <div className="entity-table-empty entity-table-empty-filtered">
                <p>No matches for &quot;{hasSearchQuery}&quot;</p>
              </div>
            )}
          </div>
        )}
      </div>
    </section>
  )
}
