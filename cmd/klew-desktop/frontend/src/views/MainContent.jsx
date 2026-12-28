import { useEffect, useMemo, useState } from 'react'
import { OverviewView } from './OverviewView'
import {
  ResourcesWorkbenchRoot,
  ResourcesWorkbenchView,
  ResourcesWorkbenchInspector,
} from './ResourcesWorkbenchView'
import { PatternsView } from './PatternsView'
import { GraphView } from './GraphView'
import { NodesView } from './NodesView'
import { FailuresView } from './FailuresView'
import { EvidenceView } from './EvidenceView'
import { ReachView } from './ReachView.jsx'
import { WorkspaceChrome } from '../components/WorkspaceChrome'
import { CollectingMatchesSplash } from '../components/incident/CollectingMatchesSplash'
import { HomeView } from './HomeView.jsx'
import { deriveMatchRows, getMatchedObjects } from '../lib/matches'
import { inspectRowFromKey } from '../lib/investigationContext'
import { loadLayoutMode } from '../lib/incidentLayout'
import { normalizeBrowseScope } from '../lib/browseScope.js'
import { hasClusterContexts } from '../lib/clusterIdentity.js'
import { defaultRelations } from '../components/shell/explorers/ExplorerPanels.jsx'
import { REACH_TAB, RESOURCES_SURFACE_TABS } from '../lib/constants'

export function MainContent({
  tab,
  view,
  running,
  starting = false,
  activeQuery = '',
  cluster,
  clusterStatus,
  resourceCatalog,
  browseScope,
  onBrowseScopeChange,
  browseScopeLocked = false,
  savedBrowseScopeLabel = '',
  investigationNs = '',
  investigationSession = null,
  resourcesBrowseLens = 'matches',
  onResourcesBrowseLensChange,
  syncing = false,
  themeId,
  onThemeChange,
  onOpenSettings,
  onNavigate,
  nodesFocus = 'cluster',
  onOpenEvidence,
  prefs,
  onPrefsChange,
  onClusterRefresh,
  statusLoading = false,
  onReconnect,
  onDisconnect,
  reconnectBusy = false,
  monitoringPaused = false,
  connection = null,
  connecting = false,
  onContextChange,
  onSetDefaultContext,
  onToggleFavoriteContext,
  onAddContextTag,
  onRemoveContextTag,
  onRenameContext,
  onClearDefaultContext,
  onOpenProxySettings,
  onOpenMcpSetup,
  onTerminalShellChange,
  onOpenTerminalShellPicker,
  terminalShellRestartToken = 0,
  settingsSection = 'general',
  onSettingsSectionChange,
  onFilterLogsFromPatterns,
  inspectKey,
  onInspectKeyChange,
  explorerFilters,
  onExplorerFiltersChange,
  graphRelations,
  onGraphRelationsChange,
  investigateChrome = null,
  reach = null,
  onOpenObject,
  openRequest = null,
  onOpenRequestDone,
  renderShell,
}) {
  const matchCount = getMatchedObjects(view).length
  const allRows = useMemo(() => deriveMatchRows(view, getMatchedObjects(view)), [view])
  const inspectRow = useMemo(
    () => inspectRowFromKey(inspectKey, view, allRows),
    [inspectKey, view, allRows],
  )

  const resourcesCatalog = useMemo(() => {
    const allMatches = getMatchedObjects(view)
    const allRows = deriveMatchRows(view, allMatches)
    return {
      allMatches,
      allRows,
      catalog: resourceCatalog?.catalog ?? null,
      loading: resourceCatalog?.loading ?? false,
      enriching: resourceCatalog?.enriching ?? false,
      error: resourceCatalog?.error ?? '',
    }
  }, [view, resourceCatalog])

  const [layoutMode, setLayoutMode] = useState(() => loadLayoutMode(prefs))

  useEffect(() => {
    if (prefs?.workspaceLayout) {
      setLayoutMode(loadLayoutMode(prefs))
    }
  }, [prefs?.workspaceLayout])

  const overviewCollecting = starting || (running && matchCount === 0)
  // Resources catalog is independent — only show correlation banner after discovery finishes.
  const resourcesCorrelating = running && matchCount === 0

  const timeWindowLabel = prefs?.windowMin ? `Last ${prefs.windowMin}m` : 'Last 15m'
  const live = running && prefs?.autoRefresh !== false
  const investigationActive = running || starting

  const handleNavigate = (target) => {
    onNavigate?.(target)
  }

  // Resources is the default surface — browse without investigating.
  const normalizedBrowseScope = normalizeBrowseScope(browseScope)
  const hasBrowseScope = Boolean(
    (cluster?.selectedContext || cluster?.currentContext)
    && (
      normalizedBrowseScope.mode === 'all'
      || (normalizedBrowseScope.mode === 'multi' && normalizedBrowseScope.namespaces.length > 0)
      || normalizedBrowseScope.namespace
      || cluster?.selectedNamespace
    ),
  )
  const showWelcome = !running && !starting && tab !== 'settings' && tab !== 'home'
    && !hasBrowseScope
    && !hasClusterContexts(cluster)

  const resourcesWrap = tab === 'resources' ? {
    view,
    cluster,
    clusterStatus,
    catalog: resourcesCatalog.catalog,
    rows: resourcesCatalog.allRows,
    catalogLoading: resourcesCatalog.loading,
    catalogEnriching: resourcesCatalog.enriching,
    catalogError: resourcesCatalog.error,
    investigationLoading: resourcesCorrelating,
    onNavigate: handleNavigate,
    layoutMode,
    inspectKey,
    onInspectKeyChange,
    shellMode: true,
    browseScope,
    onBrowseScopeChange,
    browseScopeLocked,
    savedBrowseScopeLabel,
    investigationNs,
    investigationSession,
    resourcesBrowseLens,
    onResourcesBrowseLensChange,
    onReconnect,
    onDisconnect,
    onOpenProxySettings,
    reconnectBusy,
    monitoringPaused,
    clusterMonitoringEnabled: !monitoringPaused,
    openRequest,
    onOpenRequestDone,
  } : null

  if (showWelcome) {
    const welcome = <WelcomePanel onOpenSettings={onOpenSettings} />
    return renderShell?.({ workspace: welcome, showInspector: false, resourcesWrap }) ?? welcome
  }

  if (tab === 'home') {
    const home = (
      <div className="main-content main-content-home">
        <HomeView
          cluster={cluster}
          clusterStatus={clusterStatus}
          connection={connection}
          syncing={syncing}
          connecting={connecting}
          statusLoading={statusLoading}
          reconnectBusy={reconnectBusy}
          monitoringPaused={monitoringPaused}
          defaultContext={prefs?.defaultContext || ''}
          favoriteContexts={prefs?.favoriteContexts || []}
          connectedContexts={prefs?.connectedContexts || []}
          contextTags={prefs?.contextTags || {}}
          contextAliases={prefs?.contextAliases || {}}
          contextDetails={prefs?.contextDetails || {}}
          onSelectCluster={onContextChange}
          onSetDefaultContext={onSetDefaultContext}
          onToggleFavoriteContext={onToggleFavoriteContext}
          onAddContextTag={onAddContextTag}
          onRemoveContextTag={onRemoveContextTag}
          onRenameContext={onRenameContext}
          onReconnect={onReconnect}
          onDisconnect={onDisconnect}
          onOpenProxySettings={onOpenProxySettings}
          onOpenMcpSetup={onOpenMcpSetup}
          welcomeSeenVersion={prefs?.welcomeSeenVersion || ''}
          homeLayout={prefs?.homeLayout || 'tiles'}
          onPrefsChange={onPrefsChange}
        />
      </div>
    )
    return renderShell?.({ workspace: home, showInspector: false }) ?? home
  }

  const workspaceInner = (
    <>
      {(RESOURCES_SURFACE_TABS.has(tab) || tab === REACH_TAB) && investigateChrome}
      <WorkspaceChrome
        tab={tab}
        cluster={cluster}
        running={running}
        view={view}
        inspectKey={inspectKey}
        inspectRow={inspectRow}
        timeWindowLabel={timeWindowLabel}
        live={live}
        compact
      />
      <div className="content-body content-body-workbench">
        {tab === 'resources' && (
          <ResourcesWorkbenchView shellMode />
        )}
        {tab === REACH_TAB && reach && (
          <ReachView reach={reach} namespaces={cluster?.namespaces || []} onOpenObject={onOpenObject} />
        )}
        {tab === 'incident' && (
          <OverviewView
            view={view}
            cluster={cluster}
            clusterStatus={clusterStatus}
            running={running}
            investigationActive={investigationActive}
            syncing={syncing}
            collecting={overviewCollecting}
            inspectRow={inspectRow}
            onNavigate={handleNavigate}
            onOpenEvidence={onOpenEvidence}
            onOpenSettings={onOpenSettings}
            onInspectKeyChange={onInspectKeyChange}
            timeWindowLabel={timeWindowLabel}
            live={live}
            snapshotRefreshSec={prefs?.refreshSec ?? 10}
          />
        )}
        {tab === 'patterns' && (
          <PatternsView
            view={view}
            running={running}
            investigationActive={investigationActive}
            onNavigate={handleNavigate}
            onFilterLogs={onFilterLogsFromPatterns}
            onOpenEvidence={onOpenEvidence}
            explorerFilter={explorerFilters?.patterns}
            onExplorerFilterChange={(f) => onExplorerFiltersChange?.({
              patterns: { ...explorerFilters?.patterns, ...f },
            })}
          />
        )}
        {tab === 'graph' && (
          <GraphView
            view={view}
            graphRelations={graphRelations || defaultRelations()}
          />
        )}
        {tab === 'nodes' && (
          <NodesView
            view={view}
            clusterStatus={clusterStatus}
            focus={nodesFocus}
            statusLoading={statusLoading}
            onReconnect={onReconnect}
            onOpenProxySettings={onOpenProxySettings}
            reconnectBusy={reconnectBusy}
          />
        )}
        {tab === 'failures' && (
          <FailuresView
            view={view}
            investigationActive={investigationActive}
            onNavigate={handleNavigate}
            onOpenEvidence={onOpenEvidence}
            explorerFilter={explorerFilters?.failures}
            focusKey={inspectKey}
          />
        )}
        {tab === 'evidence' && (
          <EvidenceView
            view={view}
            investigationActive={investigationActive}
            onNavigate={handleNavigate}
            onFilterLogs={onFilterLogsFromPatterns}
            explorerFilter={explorerFilters?.evidence}
          />
        )}
      </div>
    </>
  )

  const workspace = (
    <div className="main-content">
      {workspaceInner}
    </div>
  )

  const shellPayload = {
    workspace,
    showInspector: tab === 'resources',
    inspector: tab === 'resources' ? <ResourcesWorkbenchInspector /> : null,
    resourcesWrap,
  }

  if (renderShell) {
    return renderShell(shellPayload)
  }

  return workspace
}

function WelcomePanel({ onOpenSettings }) {
  return (
    <div className="welcome welcome-orbit">
      <CollectingMatchesSplash variant="idle" />
      <div className="welcome-actions">
        <p className="welcome-sub">
          Klew is a Kubernetes investigation engine — connect a cluster and start investigating.
        </p>
        <button type="button" className="btn btn-outline" onClick={onOpenSettings}>
          Open Settings
        </button>
      </div>
    </div>
  )
}
