import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { ListDebugContainers } from '../../wailsjs/go/main/App'
import { browseScopeApiParams, normalizeBrowseScope } from '../lib/browseScope.js'
import { useVisiblePanelRefresh } from './useVisiblePanelRefresh.js'

const POLL_MS = 30_000
const EMPTY = { items: [], total: 0, podsScanned: 0, allNamespaces: false, accessState: 'unknown', error: '' }

/**
 * Ephemeral (debug) containers on pods the user can list (read-only).
 * Reloads on scope change, every 30 s while the window is visible, and on refresh().
 */
export function useDebugContainers({ cluster, browseScope, enabled = true }) {
  const ctx = cluster?.selectedContext || cluster?.currentContext || ''
  const kubeconfig = cluster?.kubeconfigPath || ''
  const api = useMemo(
    () => browseScopeApiParams(normalizeBrowseScope(browseScope ?? cluster?.browseScope)),
    [browseScope, cluster?.browseScope],
  )
  const scopeKey = `${ctx}|${kubeconfig}|${api.allNamespaces ? '*' : ''}|${api.namespace}|${api.namespaces.join(',')}`

  const [state, setState] = useState(EMPTY)
  const [loading, setLoading] = useState(false)
  const [updatedAt, setUpdatedAt] = useState(0)
  const reqRef = useRef(0)

  const reload = useCallback(async () => {
    if (!enabled || !ctx) return
    const id = ++reqRef.current
    setLoading(true)
    try {
      const result = await ListDebugContainers({
        namespace: api.namespace,
        allNamespaces: api.allNamespaces,
        namespaces: api.namespaces,
        kubeconfig,
        context: ctx,
      })
      if (reqRef.current !== id) return
      setState({ ...EMPTY, ...(result || {}), items: result?.items || [] })
      setUpdatedAt(Date.now())
    } catch (e) {
      if (reqRef.current !== id) return
      setState((prev) => ({ ...prev, accessState: 'error', error: String(e?.message || e) }))
    } finally {
      if (reqRef.current === id) setLoading(false)
    }
    // scopeKey covers api, ctx and kubeconfig.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [enabled, scopeKey])

  useEffect(() => {
    setState(EMPTY)
    setUpdatedAt(0)
    reload()
    return () => { reqRef.current += 1 }
  }, [reload])

  useVisiblePanelRefresh(reload, POLL_MS, enabled && Boolean(ctx))

  return { ...state, loading, updatedAt, refresh: reload }
}
