/**
 * Desktop preferences — persisted in localStorage and mirrored to IndexedDB
 * (see settingsCache.js). Snapshot refreshes every hour and on cross-window changes.
 * Investigation knobs apply on the next StartInvestigation, or live when a session is running.
 */

import { DEFAULT_WORKSPACE_LAYOUT, normalizeLayoutMode, saveLayoutMode } from './incidentLayout'
import { DEFAULT_UI_FONT, normalizeUiFont } from './fonts'
import { normalizeTopbarScale, TOPBAR_SCALE_DEFAULT } from './topbarScale'
import { normalizeTextScale, TEXT_SCALE_DEFAULT } from './textScale.js'
import {
  normalizeConnectedContexts,
  normalizeContextAliases,
  normalizeContextDetails,
  normalizeContextTags,
  normalizeFavoriteContexts,
  normalizeRecordedContexts,
} from './clusterContexts.js'
import { normalizeContextTabs } from './contextTabs.js'
import { normalizeContextLetters } from './contextHotbar.js'

export const PREFS_STORAGE_KEY = 'klew.desktop.preferences'

/** Bump when defaults change so existing localStorage picks up migrations once. */
export const PREFS_VERSION = 24

/** Investigation window lengths supported by the engine (minutes). */
export const WINDOW_MIN_OPTIONS = [5, 15, 30, 60]

export const SETTINGS_SECTIONS = [
  { id: 'general', label: 'General', hint: 'App defaults & session' },
  { id: 'appearance', label: 'Appearance', hint: 'Theme, fonts & tail' },
  { id: 'investigation', label: 'Investigation', hint: 'Windows & refresh' },
  { id: 'concurrency', label: 'Concurrency', hint: 'Log stream limits' },
  { id: 'kubernetes', label: 'Kubernetes', hint: 'Kubeconfig & metrics' },
  { id: 'extensions', label: 'Extensions', hint: 'Your collectors & rules' },
  { id: 'help', label: 'Help', hint: 'Shortcuts & links' },
]

/** @typedef {ReturnType<typeof defaultPreferences>} Preferences */

export function defaultPreferences() {
  return {
    // General
    followLogsByDefault: true,
    rememberLastQuery: true,

    // Appearance
    uiFont: DEFAULT_UI_FONT,
    topbarScale: TOPBAR_SCALE_DEFAULT,
    // Main panel text size (percent zoom of the workspace).
    textScale: TEXT_SCALE_DEFAULT,

    // Live tail
    streamFontSize: 12,
    streamDense: false,
    streamWrapLines: false,
    workspaceLayout: DEFAULT_WORKSPACE_LAYOUT,

    // Investigation thresholds
    tailLines: 200,
    refreshSec: 10,
    windowMin: 15,
    autoRefresh: true,

    // Idle safety — on by default; stops investigation after no user input.
    idleAutoStop: true,
    idleAutoStopMin: 120,

    // Concurrency / streams
    maxLogRequests: 50,

    // Kubernetes
    kubeconfigPath: '', // empty = cluster default from backend
    useBundledKubectl: true,
    kubectlPath: '', // custom path when bundled is off; empty = system PATH
    matchClusterKubectl: true, // download kubectl when cluster skew exceeds bundled
    useMetricsServer: true,
    checkAdmissionPerimeter: true,
    metricsApiGroup: 'metrics.k8s.io', // informational / future override
    httpProxy: '',
    httpsProxy: '',
    noProxy: '',
    autoMonitorCluster: true,
    defaultContext: '', // launch default: skip Home and open this context
    favoriteContexts: [], // starred contexts — quick access; many allowed
    // Contexts Klew records events for (background + active). Independent of stars.
    recordedContexts: [],
    // Contexts the user turned recording off for (opening them does not re-enable).
    recordingOptOutContexts: [],
    contextTags: {}, // { [contextName]: string[] } — user labels on Home
    // Short display names for long kube context ids ({ [realName]: alias }).
    contextAliases: {},
    // Letters the user chose for contexts in the left strip.
    contextLetters: {},
    // Learned per-context cluster facts for Home tiles (version, cluster label).
    contextDetails: {},

    // In-app terminal
    terminalShell: '', // empty/system = follow $SHELL
    terminalShellPrompted: false,

    // Update prompt — latest version the user dismissed ("Not now").
    dismissedUpdateVersion: '',

    // What's new — the release whose welcome strip was dismissed.
    welcomeSeenVersion: '',
    // Home contexts: 'tiles' (start page) or 'list' (table).
    homeLayout: 'tiles',
    // Contexts opened, in order (they keep recording events).
    contextTabs: [],
    // Context names, most recently used first (orders the switcher's recent chips).
    recentContexts: [],
    // Contexts that have connected successfully at least once (sticky Connected).
    connectedContexts: [],

    prefsVersion: PREFS_VERSION,
  }
}

function migratePreferences(parsed) {
  const src = parsed && typeof parsed === 'object' ? parsed : {}
  const version = Number(src.prefsVersion) || 1
  if (version >= PREFS_VERSION) {
    return src
  }
  const next = { ...src, prefsVersion: PREFS_VERSION }
  // v2: idle auto-stop on by default (was off for early builds).
  if (version < 2) {
    next.idleAutoStop = true
    if (next.idleAutoStopMin == null) {
      next.idleAutoStopMin = 120
    }
  }
  // v3: workspace layout preference (migrate legacy layout localStorage key).
  if (version < 3) {
    try {
      const legacy = localStorage.getItem('klew.incident.layoutMode')
      next.workspaceLayout = normalizeLayoutMode(legacy || DEFAULT_WORKSPACE_LAYOUT)
      saveLayoutMode(next.workspaceLayout)
    } catch {
      next.workspaceLayout = DEFAULT_WORKSPACE_LAYOUT
    }
  }
  // v4: in-app terminal shell preference.
  if (version < 4) {
    next.terminalShell = ''
    next.terminalShellPrompted = false
  }
  // v5: terminal appearance preset (removed — the terminal follows the app theme).
  // v6: bundled kubectl default.
  if (version < 6) {
    next.useBundledKubectl = true
    next.kubectlPath = ''
  }
  // v7: conditional per-cluster kubectl download.
  if (version < 7) {
    next.matchClusterKubectl = true
  }
  // v8: single-namespace investigations only (removed all-namespaces pref).
  // v9: UI font preset (sans + mono pair).
  if (version < 9) {
    next.uiFont = DEFAULT_UI_FONT
  }
  // v10: top bar zoom / scale.
  if (version < 10) {
    next.topbarScale = TOPBAR_SCALE_DEFAULT
  }
  // v11: optional HTTP(S) proxy for Kubernetes API traffic.
  if (version < 11) {
    next.httpProxy = ''
    next.httpsProxy = ''
    next.noProxy = ''
  }
  // v12: automatic cluster reconnect / background polling.
  if (version < 12) {
    next.autoMonitorCluster = true
  }
  // v13: optional default kube context on launch.
  if (version < 13) {
    next.defaultContext = ''
  }
  // v14: favorite contexts (star); default-on-launch stays separate.
  if (version < 14) {
    next.favoriteContexts = normalizeFavoriteContexts(next.favoriteContexts)
    const d = String(next.defaultContext || '').trim()
    if (d && !next.favoriteContexts.includes(d)) {
      next.favoriteContexts = [d, ...next.favoriteContexts]
    }
  }
  // v15: admission webhook perimeter check during investigation (on by default).
  if (version < 15) {
    next.checkAdmissionPerimeter = true
  }
  // v16: Inter replaces Jakarta as the default UI font; an explicit pick is kept.
  if (version < 16 && (!next.uiFont || next.uiFont === 'jakarta')) {
    next.uiFont = DEFAULT_UI_FONT
  }
  // v17: remember which update version the user dismissed.
  if (version < 17) {
    next.dismissedUpdateVersion = String(next.dismissedUpdateVersion || '')
  }
  // v18: user tags on kube contexts (Home).
  if (version < 18) {
    next.contextTags = normalizeContextTags(next.contextTags)
  }
  // v19: the what's-new strip starts unseen.
  if (version < 19) {
    next.welcomeSeenVersion = String(next.welcomeSeenVersion || '')
  }
  // v20: per-context event recording list (was coupled to Home favorites).
  if (version < 20) {
    const existing = normalizeRecordedContexts(next.recordedContexts)
    next.recordedContexts = existing.length
      ? existing
      : normalizeRecordedContexts(next.favoriteContexts)
    next.recordingOptOutContexts = normalizeRecordedContexts(next.recordingOptOutContexts)
  }
  // v21: sticky Connected per context (independent of which tab is active).
  if (version < 21) {
    next.connectedContexts = normalizeConnectedContexts(next.connectedContexts)
  }
  // v22: persist learned cluster details for clean Home tiles.
  if (version < 22) {
    next.contextDetails = normalizeContextDetails(next.contextDetails)
  }
  // v23: optional display aliases for long context names.
  if (version < 23) {
    next.contextAliases = normalizeContextAliases(next.contextAliases)
  }
  // v24: main panel text size, default 100%.
  if (version < 24) {
    next.textScale = TEXT_SCALE_DEFAULT
  }
  return next
}

export function loadPreferences() {
  const defaults = defaultPreferences()
  try {
    const raw = localStorage.getItem(PREFS_STORAGE_KEY)
    if (!raw) return defaults
    const before = JSON.parse(raw)
    const migrated = migratePreferences(before)
    const normalized = normalizePreferences({ ...defaults, ...migrated })
    if ((Number(before.prefsVersion) || 1) < PREFS_VERSION) {
      savePreferences(normalized)
    }
    return normalized
  } catch {
    return defaults
  }
}

export function savePreferences(prefs) {
  const next = normalizePreferences(prefs)
  try {
    localStorage.setItem(PREFS_STORAGE_KEY, JSON.stringify(next))
    saveLayoutMode(next.workspaceLayout)
  } catch {
    /* ignore quota */
  }
  import('./settingsCache.js').then((m) => m.queueSettingsCacheSync()).catch(() => {})
  return next
}

export function normalizePreferences(p) {
  const d = defaultPreferences()
  const src = p && typeof p === 'object' ? p : {}
  return {
    followLogsByDefault: bool(src.followLogsByDefault, d.followLogsByDefault),
    rememberLastQuery: bool(src.rememberLastQuery, d.rememberLastQuery),

    uiFont: normalizeUiFont(src.uiFont ?? d.uiFont),
    topbarScale: normalizeTopbarScale(src.topbarScale ?? d.topbarScale),
    textScale: normalizeTextScale(src.textScale ?? d.textScale),

    streamFontSize: clampInt(src.streamFontSize, 10, 18, d.streamFontSize),
    streamDense: bool(src.streamDense, d.streamDense),
    streamWrapLines: bool(src.streamWrapLines, d.streamWrapLines),
    workspaceLayout: normalizeLayoutMode(src.workspaceLayout || d.workspaceLayout),

    tailLines: clampInt(src.tailLines, 0, 5000, d.tailLines),
    refreshSec: clampInt(src.refreshSec, 2, 300, d.refreshSec),
    windowMin: clampInt(src.windowMin, 1, 15, d.windowMin),
    autoRefresh: bool(src.autoRefresh, d.autoRefresh),

    idleAutoStop: bool(src.idleAutoStop, d.idleAutoStop),
    idleAutoStopMin: clampInt(src.idleAutoStopMin, 30, 480, d.idleAutoStopMin),

    maxLogRequests: clampInt(src.maxLogRequests, 1, 200, d.maxLogRequests),

    kubeconfigPath: String(src.kubeconfigPath ?? d.kubeconfigPath ?? '').trim(),
    useBundledKubectl: bool(src.useBundledKubectl, d.useBundledKubectl),
    kubectlPath: String(src.kubectlPath ?? d.kubectlPath ?? '').trim(),
    matchClusterKubectl: bool(src.matchClusterKubectl, d.matchClusterKubectl),
    useMetricsServer: bool(src.useMetricsServer, d.useMetricsServer),
    checkAdmissionPerimeter: bool(src.checkAdmissionPerimeter, d.checkAdmissionPerimeter),
    metricsApiGroup: String(src.metricsApiGroup || d.metricsApiGroup).trim() || d.metricsApiGroup,
    httpProxy: String(src.httpProxy ?? d.httpProxy ?? '').trim(),
    httpsProxy: String(src.httpsProxy ?? d.httpsProxy ?? '').trim(),
    noProxy: String(src.noProxy ?? d.noProxy ?? '').trim(),
    autoMonitorCluster: bool(src.autoMonitorCluster, d.autoMonitorCluster),
    defaultContext: String(src.defaultContext ?? d.defaultContext ?? '').trim(),
    favoriteContexts: normalizeFavoriteContexts(src.favoriteContexts ?? d.favoriteContexts),
    recordedContexts: normalizeRecordedContexts(src.recordedContexts ?? d.recordedContexts),
    recordingOptOutContexts: normalizeRecordedContexts(
      src.recordingOptOutContexts ?? d.recordingOptOutContexts,
    ),
    contextTags: normalizeContextTags(src.contextTags ?? d.contextTags),
    contextAliases: normalizeContextAliases(src.contextAliases ?? d.contextAliases),
    contextLetters: normalizeContextLetters(src.contextLetters ?? d.contextLetters),
    contextDetails: normalizeContextDetails(src.contextDetails ?? d.contextDetails),

    terminalShell: String(src.terminalShell ?? d.terminalShell ?? '').trim(),
    terminalShellPrompted: bool(src.terminalShellPrompted, d.terminalShellPrompted),

    dismissedUpdateVersion: String(src.dismissedUpdateVersion ?? d.dismissedUpdateVersion ?? '').trim(),
    welcomeSeenVersion: String(src.welcomeSeenVersion ?? d.welcomeSeenVersion ?? '').trim(),
    homeLayout: src.homeLayout === 'list' ? 'list' : 'tiles',
    contextTabs: normalizeContextTabs(src.contextTabs ?? d.contextTabs),
    recentContexts: normalizeContextTabs(src.recentContexts ?? d.recentContexts),
    connectedContexts: normalizeConnectedContexts(src.connectedContexts ?? d.connectedContexts),

    prefsVersion: clampInt(src.prefsVersion, 1, PREFS_VERSION, d.prefsVersion),
  }
}

/** Options passed to StartInvestigation from preferences. */
export function startOptionsFromPreferences(prefs, base = {}) {
  const p = normalizePreferences(prefs)
  return {
    query: base.query || '',
    namespace: base.namespace || '',
    context: base.context || '',
    kubeconfig: p.kubeconfigPath || base.kubeconfig || '',
    tail: p.tailLines,
    refreshSec: p.refreshSec,
    windowSec: p.windowMin * 60,
    autoRefresh: p.autoRefresh,
    useMetricsServer: p.useMetricsServer,
    checkAdmissionPerimeter: p.checkAdmissionPerimeter,
  }
}

function bool(v, fallback) {
  return typeof v === 'boolean' ? v : fallback
}

function clampInt(v, min, max, fallback) {
  const n = Number(v)
  if (!Number.isFinite(n)) return fallback
  return Math.min(max, Math.max(min, Math.round(n)))
}
