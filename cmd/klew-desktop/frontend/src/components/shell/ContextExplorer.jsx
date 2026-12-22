import { useMemo } from 'react'
import {
  ResourcesExplorer,
  ResourcesCollapsedExplorer,
  FailuresExplorer,
  PatternsExplorer,
  EvidenceExplorer,
  GraphExplorer,
  OverviewExplorer,
} from './explorers/ExplorerPanels.jsx'
import { SURFACE_META } from '../../lib/constants.js'
import { ResourceNavFilterButton } from './ResourceNavFilterButton.jsx'

const EXPLORER_TITLES = {
  incident: 'Investigation',
  resources: 'Resources',
  patterns: 'Patterns',
  failures: 'Failures',
  evidence: 'Evidence',
  graph: 'Graph',
}

export function ContextExplorer({
  /** Current-context picker shown above the explorer header (sidebar open). */
  contextPicker = null,
  tab,
  collapsed,
  view,
  cluster,
  activeQuery,
  timeWindowLabel,
  live,
  prefs,
  onPrefsChange,
  explorerFilters,
  onExplorerFiltersChange,
  graphRelations,
  onGraphRelationsChange,
  inspectRow,
  width,
  investigationActive = false,
}) {
  const title = EXPLORER_TITLES[tab] || SURFACE_META[tab]?.title || 'Explorer'
  const focusLabel = inspectRow ? `${inspectRow.kind}/${inspectRow.name}` : activeQuery

  const content = useMemo(() => {
    switch (tab) {
      case 'resources':
        return <ResourcesExplorer />
      case 'failures':
        return (
          <FailuresExplorer
            view={view}
            filter={explorerFilters.failures}
            investigationActive={investigationActive}
            onFilterChange={(f) => onExplorerFiltersChange?.({ failures: { ...explorerFilters.failures, ...f } })}
          />
        )
      case 'patterns':
        return (
          <PatternsExplorer
            view={view}
            filter={explorerFilters.patterns}
            investigationActive={investigationActive}
            onFilterChange={(f) => onExplorerFiltersChange?.({ patterns: { ...explorerFilters.patterns, ...f } })}
          />
        )
      case 'evidence':
        return (
          <EvidenceExplorer
            view={view}
            filter={explorerFilters.evidence}
            investigationActive={investigationActive}
            onFilterChange={(f) => onExplorerFiltersChange?.({ evidence: { ...explorerFilters.evidence, ...f } })}
          />
        )
      case 'graph':
        return (
          <GraphExplorer
            focusLabel={focusLabel}
            relations={graphRelations}
            onRelationsChange={onGraphRelationsChange}
          />
        )
      case 'incident':
        return (
          <OverviewExplorer
            timeWindowLabel={timeWindowLabel}
            live={live}
            activeQuery={activeQuery}
            investigationActive={investigationActive}
          />
        )
      default:
        return null
    }
  }, [
    tab, view, explorerFilters, onExplorerFiltersChange, prefs, onPrefsChange,
    graphRelations, onGraphRelationsChange, focusLabel, timeWindowLabel, live, activeQuery, investigationActive,
  ])

  if (tab === 'settings' || tab === 'home') return null

  if (collapsed) {
    // The top bar's sidebar button opens it again.
    return tab === 'resources' ? <ResourcesCollapsedExplorer /> : null
  }

  return (
    <aside
      className="context-explorer"
      style={{ width: `${width}px`, minWidth: `${width}px` }}
      aria-label={`${title} explorer`}
    >
      {contextPicker}
      <header className="explorer-header">
        <h2 className="explorer-header-title">{title}</h2>
        {tab === 'resources' && <ResourceNavFilterButton />}
      </header>
      <div className="explorer-scroll">
        {content}
      </div>
    </aside>
  )
}
