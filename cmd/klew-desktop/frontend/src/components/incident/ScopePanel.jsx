import { useMemo, useEffect, useState } from 'react'
import { buildCatalogScopeTree, catalogTreeSignature, isAccessDenied } from '../../lib/resourceCatalog.js'
import {
  entitySearchPlaceholder,
  isCategoryDebug,
  isVirtualKind,
  visibleCategories,
} from '../../lib/resourceNavigation.js'
import { WorkloadOverviewPanel } from '../workloads/WorkloadOverviewPanel.jsx'
import { DebugContainersPanel } from '../debug/DebugContainersPanel.jsx'
import { useResourceNavigation } from '../../hooks/useResourceNavigation.js'
import { useCatalogEntities } from '../../hooks/useCatalogEntities.js'
import { clusterScopeKey, useLazyResourceCounts } from '../../hooks/useLazyResourceCounts.js'
import { useScopeBrowse } from '../../context/ScopeBrowseContext.jsx'
import { InlineLoading } from '../LoadingSpinner.jsx'
import { useShellInspector } from '../../context/ShellInspectorContext.jsx'
import { HeaderSlot, useHeaderSlotRef } from '../../context/HeaderSlotContext.jsx'
import { DataAgeLabel } from '../DataAgeLabel.jsx'
import { RefreshButton } from '../RefreshButton.jsx'
import { ResourceNav } from './ResourceNav.jsx'
import { EntityList } from './EntityList.jsx'
import { EntityTable } from './EntityTable.jsx'
import { NamespacePopover } from '../shell/ClusterNamespacePopover.jsx'
import { allBrowseScope, isResourcesBrowseAll, RESOURCES_BROWSE_LENS } from '../../lib/browseScope.js'
import { canLoadCatalogEntities, resolveDisplayEntities } from '../../lib/catalogDisplay.js'

/**
 * Scope UX — resource kinds + entity collection.
 * When navInExplorer is true, ResourceNav lives in the contextual explorer.
 */
export function ScopePanel({
  rows = [],
  view,
  catalog,
  cluster,
  clusterStatus = null,
  catalogLoading = false,
  catalogEnriching = false,
  catalogError = '',
  inspectKey,
  onInspect,
  onKindChange,
  entityView = 'list',
  tableDensity = 'standard',
  showEmptyToggle = true,
  navInExplorer = false,
  browseScope,
  onBrowseScopeChange,
  browseScopeLocked = false,
  savedBrowseScopeLabel = '',
  investigationNs = '',
  browseLens = RESOURCES_BROWSE_LENS.MATCHES,
  onBrowseLensChange,
  showBrowseLens = false,
  onReconnect,
  onDisconnect,
  onOpenProxySettings,
  reconnectBusy = false,
  clusterMonitoringEnabled = true,
}) {
  const shellInspector = useShellInspector()
  const browseCtx = useScopeBrowse()
  const pods = view?.state?.snapshot?.pods || []

  const internal = useScopePanelState({
    view,
    catalog,
    cluster,
    rows,
    enabled: !browseCtx && clusterMonitoringEnabled,
    browseLens,
    clusterMonitoringEnabled,
  })

  const nav = browseCtx?.nav || internal.nav
  const displayEntities = browseCtx?.displayEntities ?? internal.displayEntities
  const effectiveKindGroup = browseCtx?.effectiveKindGroup ?? internal.effectiveKindGroup
  const lazy = browseCtx?.lazy ?? internal.lazy
  const canLazyLoad = browseCtx?.canLazyLoad ?? internal.canLazyLoad
  const tree = browseCtx?.tree ?? internal.tree

  const filteredEntities = useMemo(() => {
    const q = String(nav.entitySearchQuery || '').trim().toLowerCase()
    if (!q) return displayEntities
    return displayEntities.filter((row) => {
      const haystack = `${row.name || ''} ${row.key || ''} ${row.namespace || row.ref?.namespace || ''}`.toLowerCase()
      return haystack.includes(q)
    })
  }, [displayEntities, nav.entitySearchQuery])

  const entityChangeSig = useMemo(
    () => `${nav.selectedResourceId || nav.selectedKind || ''}|${displayEntities.map((e) => e.key).join(',')}`,
    [nav.selectedResourceId, nav.selectedKind, displayEntities],
  )

  useEffect(() => {
    if (!onKindChange) return
    onKindChange({
      groupId: nav.selectedGroupId,
      kind: nav.selectedKind,
      resourceId: nav.selectedResourceId,
      entities: displayEntities,
    })
  }, [nav.selectedGroupId, nav.selectedKind, nav.selectedResourceId, entityChangeSig, onKindChange])

  // Overview and Debug containers are pages, not kinds: no entity list or search.
  const isOverview = isVirtualKind(nav.selectedKind)
  const isDebug = isCategoryDebug(nav.selectedKind)
  // Debug containers is a page, but lists rows like a kind: it gets the title,
  // search and tools slots too. Its search is its own, not the kind lists'.
  const showListToolbar = !isOverview || isDebug
  const [debugQuery, setDebugQuery] = useState('')
  const workloadKindGroups = useMemo(
    () => tree?.categories?.find((c) => c.id === 'workloads')?.kinds || [],
    [tree],
  )
  const podKindGroup = workloadKindGroups.find((k) => k.kind === 'Pod') || null
  const searchPlaceholder = entitySearchPlaceholder(nav.selectedKind, effectiveKindGroup?.label)
  const catalogPending = catalogLoading || catalogEnriching
  const entitiesLoading = lazy.loading && canLazyLoad && displayEntities.length === 0
  // First API discovery has no catalog yet, so canLazyLoad is false — it must
  // still show the loading state rather than an empty list.
  const discoveringCatalog = catalogLoading && !catalog
  const resourceCenterLoading = !isOverview && clusterMonitoringEnabled && (
    entitiesLoading || discoveringCatalog
  )
  const entityFetchProps = {
    catalogPending,
    loadingHint: discoveringCatalog
      ? 'Discovering cluster APIs — large clusters can take a minute on first load.'
      : undefined,
    refreshing: lazy.refreshing,
    onRetry: () => lazy.refresh?.(),
    onReconnect,
    onOpenProxySettings,
    reconnectBusy,
  }

  const entityTitleSlot = useHeaderSlotRef('entity-title')
  const entityToolsSlot = useHeaderSlotRef('entity-tools')

  return (
    <div className="scope-panel scope-panel-browse">
      {/* Shares the Watch / Investigate bar's row when that bar is shown. */}
      <HeaderSlot name="tools">
      <div className="scope-toolbar">
        <div className="scope-toolbar-controls">
          {showListToolbar && <div className="scope-toolbar-slot" ref={entityTitleSlot} />}
          {showListToolbar && (
          <input
            type="search"
            className="scope-toolbar-search"
            value={isDebug ? debugQuery : nav.entitySearchQuery}
            onChange={(e) => (isDebug ? setDebugQuery(e.target.value) : nav.setEntitySearchQuery(e.target.value))}
            placeholder={isDebug ? 'Search debug containers…' : searchPlaceholder}
            aria-label={isDebug ? 'Search debug containers' : 'Filter entities'}
          />
          )}
          <div className="scope-toolbar-scope">
            <NamespacePopover
              cluster={cluster}
              scope={browseScope ?? allBrowseScope()}
              onScopeChange={onBrowseScopeChange}
              disabled={!onBrowseScopeChange}
              locked={browseScopeLocked}
              lockedNamespace={investigationNs}
              savedScopeLabel={savedBrowseScopeLabel}
              compact
              variant="browse"
            />
          </div>
          {isDebug && <div className="scope-toolbar-slot" ref={entityToolsSlot} />}
        </div>
        <div className="scope-toolbar-meta">
          {!clusterMonitoringEnabled && (
            <span className="scope-toolbar-hint scope-toolbar-warn">Monitoring paused</span>
          )}
          {catalogLoading && !catalog && clusterMonitoringEnabled && !isOverview && !resourceCenterLoading && (
            <InlineLoading message="Loading catalog…" className="scope-toolbar-hint" />
          )}
          {(catalogEnriching || (catalogLoading && catalog)) && (
            <InlineLoading message="Updating counts…" className="scope-toolbar-hint" />
          )}
          {catalogError && !catalogLoading && (
            <span className="scope-toolbar-hint scope-toolbar-warn" title={catalogError}>
              Limited discovery
            </span>
          )}
          {shellInspector?.toggleInspector && (
            <button
              type="button"
              className={`scope-toolbar-btn scope-inspector-toggle ${shellInspector.inspectorCollapsed ? '' : 'is-active'}`}
              onClick={() => {
                if (shellInspector.inspectorCollapsed) {
                  shellInspector.openInspectorExpanded?.()
                } else {
                  shellInspector.collapseInspector?.()
                }
              }}
              data-inspector-keep
              aria-pressed={!shellInspector.inspectorCollapsed}
              title={shellInspector.inspectorCollapsed
                ? 'Open inspector'
                : 'Close inspector'}
            >
              Inspector
            </button>
          )}
          {!isOverview && canLazyLoad && (
            <RefreshButton
              onClick={() => lazy.refresh?.()}
              spinning={lazy.refreshing}
              disabled={lazy.loading && !displayEntities.length}
              title="Refresh list"
              className="icon-refresh-btn scope-toolbar-refresh-btn"
            />
          )}
          {!isOverview && canLazyLoad && lazy?.updatedAt > 0 && (
            <DataAgeLabel
              updatedAt={lazy.updatedAt}
              live={lazy.live}
              className="scope-toolbar-hint"
            />
          )}
          {showBrowseLens && (
            <div className="scope-lens-toggle" role="group" aria-label="Resource lens">
              <button
                type="button"
                className={`scope-lens-btn ${browseLens === RESOURCES_BROWSE_LENS.MATCHES ? 'is-active' : ''}`}
                onClick={() => onBrowseLensChange?.(RESOURCES_BROWSE_LENS.MATCHES)}
                aria-pressed={browseLens === RESOURCES_BROWSE_LENS.MATCHES}
              >
                Matches
              </button>
              <button
                type="button"
                className={`scope-lens-btn ${browseLens === RESOURCES_BROWSE_LENS.ALL ? 'is-active' : ''}`}
                onClick={() => onBrowseLensChange?.(RESOURCES_BROWSE_LENS.ALL)}
                aria-pressed={browseLens === RESOURCES_BROWSE_LENS.ALL}
              >
                All resources
              </button>
            </div>
          )}
          {showEmptyToggle && (
            <button
              type="button"
              className={`scope-toolbar-btn ${nav.showEmptyKinds ? 'is-active' : ''}`}
              onClick={nav.toggleShowEmpty}
              aria-pressed={nav.showEmptyKinds}
            >
              Empty
            </button>
          )}
        </div>
      </div>
      </HeaderSlot>

      <div className={`scope-browse-split ${entityView === 'table' ? 'scope-browse-table' : 'scope-browse-list'} ${navInExplorer ? 'scope-browse-no-nav' : ''}`}>
        <>
        {!navInExplorer && (
          <ResourceNav
            categories={nav.categories}
            expandedGroups={nav.expandedGroups}
            selectedGroupId={nav.selectedGroupId}
            selectedKind={nav.selectedKind}
            selectedResourceId={nav.selectedResourceId}
            onToggleGroup={nav.toggleGroup}
            onSelectKind={nav.selectKind}
            onSelectOverview={nav.selectOverview}
            countsLoading={catalogEnriching}
          />
        )}
        {isDebug ? (
          <DebugContainersPanel
            cluster={cluster}
            browseScope={browseScope}
            query={debugQuery}
            onInspect={onInspect}
            onBrowsePods={podKindGroup ? () => nav.selectKind('workloads', podKindGroup.kind, podKindGroup.resourceId) : undefined}
          />
        ) : isOverview ? (
          <WorkloadOverviewPanel
            cluster={cluster}
            browseScope={browseScope}
            kindGroups={workloadKindGroups}
            clusterStatus={clusterStatus}
            clusterMonitoringEnabled={clusterMonitoringEnabled}
            onSelectKind={(card) => nav.selectKind(card.groupId, card.kind, card.resourceId)}
            onInspect={onInspect}
          />
        ) : entityView === 'table' ? (
          <EntityTable
            kind={nav.selectedKind}
            kindGroup={effectiveKindGroup}
            categoryId={nav.selectedGroupId}
            entities={displayEntities}
            filteredEntities={filteredEntities}
            entitiesLoading={entitiesLoading}
            resourceCenterLoading={resourceCenterLoading}
            {...entityFetchProps}
            pods={pods}
            browseScope={browseScope}
            onBrowseScopeChange={onBrowseScopeChange}
            hasSearchQuery={nav.entitySearchQuery.trim()}
            inspectKey={inspectKey}
            onSelect={onInspect}
          />
        ) : (
          <EntityList
            kind={nav.selectedKind}
            kindGroup={effectiveKindGroup}
            entities={displayEntities}
            filteredEntities={filteredEntities}
            entitiesLoading={entitiesLoading}
            resourceCenterLoading={resourceCenterLoading}
            {...entityFetchProps}
            hasSearchQuery={nav.entitySearchQuery.trim()}
            inspectKey={inspectKey}
            onSelect={onInspect}
          />
        )}
        </>
      </div>
    </div>
  )
}

function useScopePanelState({
  view,
  catalog,
  cluster,
  rows,
  enabled,
  browseLens = RESOURCES_BROWSE_LENS.MATCHES,
  clusterMonitoringEnabled = true,
}) {
  const pods = view?.state?.snapshot?.pods || []
  const catalogAll = isResourcesBrowseAll(browseLens)
  const treeRows = useMemo(
    () => (catalogAll ? [] : rows),
    [catalogAll, rows],
  )

  const rowSig = useMemo(
    () => treeRows.map((r) => `${r.key}:${r.status}:${r.ready}:${r.total}:${r.restarts}`).join('|'),
    [treeRows],
  )
  const podSig = useMemo(
    () => pods.map((p) => `${p.name}:${p.ready ? 1 : 0}:${p.restartCount || 0}`).join('|'),
    [pods],
  )
  const catalogSig = useMemo(() => catalogTreeSignature(catalog), [catalog])

  const baseTree = useMemo(
    () => buildCatalogScopeTree(catalog, treeRows, pods),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [rowSig, podSig, catalogSig],
  )

  const navBase = useResourceNavigation(baseTree, { enabled })

  const isOverviewSelected = isVirtualKind(navBase.selectedKind)
  const investigationEntities = navBase.entities
  const kindGroup = navBase.selectedKindGroup
  const canLazyLoad = !isOverviewSelected && canLoadCatalogEntities(kindGroup)

  const lazy = useCatalogEntities({
    cluster,
    kindGroup,
    browseScope: cluster?.browseScope,
    enabled: enabled && canLazyLoad && clusterMonitoringEnabled,
  })
  const tree = useLazyResourceCounts(baseTree, {
    clusterKey: clusterScopeKey(cluster),
    kindGroup,
    lazy,
  })

  const nav = useMemo(() => ({
    ...navBase,
    categories: visibleCategories(tree, navBase.showEmptyKinds),
  }), [navBase, tree])

  const displayEntities = resolveDisplayEntities({
    catalogAll,
    investigationEntities,
    lazyEntities: lazy.entities,
  })

  const effectiveKindGroup = useMemo(() => {
    if (!kindGroup) return null
    if (isAccessDenied(kindGroup)) {
      return kindGroup
    }
    if (lazy.accessState === 'forbidden') {
      return { ...kindGroup, accessState: 'forbidden', countState: { state: 'forbidden' } }
    }
    if (lazy.accessState === 'unavailable') {
      return { ...kindGroup, accessState: 'unavailable', countState: { state: 'unavailable' } }
    }
    if (!catalogAll && investigationEntities.length > 0) {
      return {
        ...kindGroup,
        accessState: 'allowed',
        countState: { state: 'loaded', value: investigationEntities.length },
      }
    }
    if (lazy.accessState === 'allowed') {
      return {
        ...kindGroup,
        accessState: 'allowed',
        countState: { state: 'loaded', value: lazy.entities.length },
      }
    }
    return kindGroup
  }, [kindGroup, lazy.accessState, lazy.entities.length, investigationEntities.length, catalogAll])

  return { tree, nav, displayEntities, effectiveKindGroup, lazy, canLazyLoad }
}
