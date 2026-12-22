import { useEffect, useState } from 'react'
import { SidebarIcon } from './shell/SidebarIcon.jsx'
import { TerminalGlyph } from './DockLauncher'
import { WindowIsMaximised, WindowToggleMaximise, Environment } from '../../wailsjs/runtime/runtime'
import { ContextPopover } from './shell/ClusterNamespacePopover.jsx'
import { PinnedContextBar } from './shell/PinnedContextBar.jsx'
import { QuickContextSwitcher } from './shell/QuickContextSwitcher.jsx'
import { EventRecordingDot } from './shell/EventRecordingDot.jsx'
import { HoverTip } from './HoverTip.jsx'
import { TimeWindowPopover } from './shell/TimeWindowPopover.jsx'

/**
 * The current-context pill and its picker list. Lives at the top of the sidebar
 * when the sidebar is open, else in the top bar.
 */
export function ContextPicker({
  cluster,
  starting = false,
  running = false,
  connecting = false,
  connectingTarget = null,
  favoriteContexts = [],
  recentContexts = [],
  pickerSignal = 0,
  className = '',
  ...rest
}) {
  const activeContext = connecting && connectingTarget?.kind === 'context' && connectingTarget.name
    ? connectingTarget.name
    : (cluster?.selectedContext || cluster?.currentContext || '')
  return (
    <div className={['context-picker', className].filter(Boolean).join(' ')}>
      <ContextPopover
        {...rest}
        cluster={cluster}
        disabled={starting}
        contextLocked={running || starting}
        favoriteContexts={favoriteContexts}
        recentContexts={recentContexts.filter((n) => n !== activeContext)}
        openSignal={pickerSignal}
      />
    </div>
  )
}

export function TopBar({
  cluster,
  syncing,
  onSync,
  onContextChange,
  contextTabs = [],
  /** Context names, most recently used first. */
  recentContexts = [],
  contextTags = {},
  /** The context picker sits at the top of the sidebar instead of here. */
  contextInSidebar = false,
  /** Bumped to open the context picker (⌘P); owned by the shell. */
  pickerSignal = 0,
  onOpenPicker,
  onSelectContextTab,
  onCloseContextTab,
  /** Context tabs are for working in a cluster — hide on Home (Contexts). */
  showContextTabs = true,
  running,
  starting = false,
  onNewWindow,
  onOpenSettings,
  onToggleSidebar,
  sidebarOpen = false,
  onNavBack,
  onNavForward,
  onNavHome,
  canNavBack = false,
  canNavForward = false,
  prefs,
  onPrefsChange,
  live,
  connection = null,
  onReconnect,
  onDisconnect,
  reconnectBusy = false,
  monitoringPaused = false,
  defaultContext = '',
  favoriteContexts = [],
  contextAliases = {},
  onSetDefaultContext,
  onToggleFavoriteContext,
  onRenameContext,
  connecting = false,
  connectingTarget = null,
  panelOpen = false,
  panelRunning = false,
  onTogglePanel,
}) {
  const [windowMaximized, setWindowMaximized] = useState(false)
  const [isMac, setIsMac] = useState(false)
  const [switcherOpen, setSwitcherOpen] = useState(false)
  const contextLocked = running || starting
  // The clicked context counts as current at once, while the cluster connects.
  const activeContext = connecting && connectingTarget?.kind === 'context' && connectingTarget.name
    ? connectingTarget.name
    : (cluster?.selectedContext || cluster?.currentContext || '')
  const contextNames = new Set((cluster?.contexts || []).map((c) => c?.name))
  const pinned = favoriteContexts.filter((n) => contextNames.has(n))

  // ⌘P opens the quick switcher; ⌘1–⌘9 jump to pinned contexts in pin order.
  useEffect(() => {
    if (!showContextTabs) return undefined
    function onKey(e) {
      if (!(e.metaKey || e.ctrlKey) || e.altKey || e.shiftKey) return
      if (e.key.toLowerCase() === 'p') {
        e.preventDefault()
        setSwitcherOpen(true)
        return
      }
      if (/^[1-9]$/.test(e.key)) {
        const name = pinned[Number(e.key) - 1]
        if (!name || contextLocked || name === activeContext) return
        e.preventDefault()
        onSelectContextTab?.(name)
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [showContextTabs, pinned, activeContext, contextLocked, onSelectContextTab, onOpenPicker])

  useEffect(() => {
    WindowIsMaximised().then(setWindowMaximized).catch(() => {})
    Environment().then((env) => setIsMac(env.platform === 'darwin')).catch(() => {})
  }, [])

  async function onToggleWindowMaximize() {
    WindowToggleMaximise()
    try {
      setWindowMaximized(await WindowIsMaximised())
    } catch {
      setWindowMaximized((v) => !v)
    }
  }

  return (
    <header className="topbar topbar-compact">
      <div className="topbar-scaled">
      <div className="topbar-left">
        <div className="topbar-nav-history" role="navigation" aria-label="History">
          <HoverTip label={sidebarOpen ? 'Hide sidebar' : 'Show sidebar'} detail="The Resources explorer on the left.">
            <button
              type="button"
              className="topbar-nav-btn topbar-sidebar-btn"
              onClick={() => onToggleSidebar?.()}
              disabled={!onToggleSidebar}
              aria-pressed={Boolean(onToggleSidebar && sidebarOpen)}
              aria-label={sidebarOpen ? 'Hide sidebar' : 'Show sidebar'}
            >
              <SidebarIcon />
            </button>
          </HoverTip>
          <HoverTip label="Back" detail="Previous page in this window.">
            <button
              type="button"
              className="topbar-nav-btn"
              onClick={() => onNavBack?.()}
              disabled={!canNavBack}
              aria-label="Back"
            >
              <ChevronLeftIcon />
            </button>
          </HoverTip>
          <HoverTip label="Forward" detail="Next page in this window.">
            <button
              type="button"
              className="topbar-nav-btn"
              onClick={() => onNavForward?.()}
              disabled={!canNavForward}
              aria-label="Forward"
            >
              <ChevronRightIcon />
            </button>
          </HoverTip>
          <HoverTip label="Contexts" detail="Pick a cluster. Hide context tabs and return to the start page.">
            <button
              type="button"
              className="topbar-nav-btn"
              onClick={() => onNavHome?.()}
              aria-label="Contexts"
            >
              <HomeIcon />
            </button>
          </HoverTip>
        </div>
        {showContextTabs && (
          <div className="topbar-scope">
            {!contextInSidebar && (
              <ContextPicker
                cluster={cluster}
                starting={starting}
                running={running}
                connecting={connecting}
                connectingTarget={connectingTarget}
                onContextChange={onContextChange}
                connection={connection}
                onReconnect={onReconnect}
                onDisconnect={onDisconnect}
                reconnectBusy={reconnectBusy}
                monitoringPaused={monitoringPaused}
                defaultContext={defaultContext}
                favoriteContexts={favoriteContexts}
                contextAliases={contextAliases}
                contextTags={contextTags}
                recentContexts={recentContexts}
                onSetDefaultContext={onSetDefaultContext}
                onToggleFavoriteContext={onToggleFavoriteContext}
                onRenameContext={onRenameContext}
                pickerSignal={pickerSignal}
              />
            )}
            <PinnedContextBar
              pinned={pinned}
              active={activeContext}
              locked={contextLocked}
              contextAliases={contextAliases}
              contextTags={contextTags}
              onSelect={onSelectContextTab}
              onUnpin={onToggleFavoriteContext}
              onPin={onToggleFavoriteContext}
              recentContexts={recentContexts}
              onOpenSwitcher={() => setSwitcherOpen(true)}
            />
            <QuickContextSwitcher
              open={switcherOpen}
              onClose={() => setSwitcherOpen(false)}
              contexts={cluster?.contexts || []}
              favorites={pinned}
              recent={recentContexts}
              contextTags={contextTags}
              contextAliases={contextAliases}
              active={activeContext}
              locked={contextLocked}
              onSelect={onSelectContextTab}
            />
            <EventRecordingDot contextName={cluster?.selectedContext || cluster?.currentContext || ''} />
          </div>
        )}
      </div>

      </div>

      <div className="topbar-right">
        {running && (
          <TimeWindowPopover
            live={live}
            windowMin={prefs?.windowMin || 15}
            autoRefresh={prefs?.autoRefresh}
            running={running}
            onWindowChange={(m) => onPrefsChange?.({ windowMin: m })}
            onAutoRefreshChange={(v) => onPrefsChange?.({ autoRefresh: v })}
          />
        )}
        <button
          type="button"
          className="topbar-icon-btn"
          onClick={() => onNewWindow?.()}
          title="New window (⌘N)"
          aria-label="New window"
        >
          <NewWindowIcon />
        </button>
        <button
          type="button"
          className="topbar-icon-btn"
          onClick={onSync}
          disabled={syncing || starting}
          title={running ? 'Refresh investigation snapshot' : 'Sync kubeconfig'}
          aria-label={running ? 'Refresh investigation snapshot' : 'Sync kubeconfig'}
        >
          <SyncIcon spinning={syncing} />
        </button>
        {onTogglePanel && (
          <button
            type="button"
            className={`topbar-icon-btn topbar-panel-toggle ${panelOpen ? 'is-active' : ''}`}
            onClick={() => onTogglePanel()}
            aria-pressed={panelOpen}
            title={panelOpen ? 'Hide terminal (⌘`)' : panelRunning ? 'Show terminal — sessions running (⌘`)' : 'Terminal (⌘`)'}
            aria-label={panelOpen ? 'Hide terminal' : 'Show terminal'}
          >
            <TerminalGlyph size={15} />
            {panelRunning && !panelOpen && <span className="topbar-panel-dot" aria-hidden="true" />}
          </button>
        )}
        <button
          type="button"
          className="topbar-icon-btn"
          onClick={() => onOpenSettings?.()}
          title="Settings"
          aria-label="Settings"
        >
          <SettingsIcon />
        </button>
        {!isMac && (
          <button
            type="button"
            className="topbar-icon-btn"
            onClick={onToggleWindowMaximize}
            title={windowMaximized ? 'Restore' : 'Maximize'}
            aria-label={windowMaximized ? 'Restore window' : 'Maximize window'}
          >
            {windowMaximized ? <WindowIconRestore /> : <WindowIconMaximize />}
          </button>
        )}
      </div>
    </header>
  )
}

function SyncIcon({ spinning }) {
  return (
    <svg className={`sync-icon ${spinning ? 'spin' : ''}`} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75">
      <path d="M21 12a9 9 0 11-2.64-6.36" strokeLinecap="round" />
      <path d="M21 3v6h-6" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  )
}

function SettingsIcon() {
  return (
    <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" strokeWidth="1.75" aria-hidden="true">
      <path d="M12 15a3 3 0 100-6 3 3 0 000 6z" strokeLinecap="round" strokeLinejoin="round" />
      <path d="M19.4 15a1.65 1.65 0 00.33 1.82l.06.06a2 2 0 010 2.83 2 2 0 01-2.83 0l-.06-.06a1.65 1.65 0 00-1.82-.33 1.65 1.65 0 00-1 1.51V21a2 2 0 01-4 0v-.09A1.65 1.65 0 009 19.4a1.65 1.65 0 00-1.82.33l-.06.06a2 2 0 01-2.83 0 2 2 0 010-2.83l.06-.06A1.65 1.65 0 004.68 15a1.65 1.65 0 00-1.51-1H3a2 2 0 010-4h.09A1.65 1.65 0 004.6 9a1.65 1.65 0 00-.33-1.82l-.06-.06a2 2 0 012.83-2.83l.06.06A1.65 1.65 0 009 4.68a1.65 1.65 0 001-1.51V3a2 2 0 014 0v.09a1.65 1.65 0 001 1.51 1.65 1.65 0 001.82-.33l.06-.06a2 2 0 012.83 2.83l-.06.06A1.65 1.65 0 0019.4 9a1.65 1.65 0 001.51 1H21a2 2 0 010 4h-.09a1.65 1.65 0 00-1.51 1z" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  )
}

function WindowIconMaximize() {
  return (
    <svg viewBox="0 0 16 16" width="14" height="14" fill="none" stroke="currentColor" strokeWidth="1.5" aria-hidden="true">
      <rect x="2.5" y="2.5" width="11" height="11" rx="1.5" />
    </svg>
  )
}

function WindowIconRestore() {
  return (
    <svg viewBox="0 0 16 16" width="14" height="14" fill="none" stroke="currentColor" strokeWidth="1.5" aria-hidden="true">
      <rect x="5" y="2" width="8.5" height="8.5" rx="1" />
      <path d="M2.5 5.5v8H10.5" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  )
}

function ChevronLeftIcon() {
  return (
    <svg viewBox="0 0 16 16" width="14" height="14" fill="none" stroke="currentColor" strokeWidth="1.75" aria-hidden="true">
      <path d="M10 3L5 8l5 5" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  )
}

function ChevronRightIcon() {
  return (
    <svg viewBox="0 0 16 16" width="14" height="14" fill="none" stroke="currentColor" strokeWidth="1.75" aria-hidden="true">
      <path d="M6 3l5 5-5 5" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  )
}

function HomeIcon() {
  return (
    <svg viewBox="0 0 16 16" width="14" height="14" fill="none" stroke="currentColor" strokeWidth="1.75" aria-hidden="true">
      <path d="M2.5 6.5L8 2l5.5 4.5V13a1 1 0 01-1 1H3.5a1 1 0 01-1-1V6.5z" strokeLinecap="round" strokeLinejoin="round" />
      <path d="M6.5 14V9h3v5" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  )
}

function NewWindowIcon() {
  return (
    <svg viewBox="0 0 16 16" width="15" height="15" fill="none" stroke="currentColor" strokeWidth="1.6" aria-hidden="true">
      <path d="M8 3v10M3 8h10" strokeLinecap="round" />
    </svg>
  )
}

