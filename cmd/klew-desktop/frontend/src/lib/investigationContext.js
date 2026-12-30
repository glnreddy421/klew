import { inspectRowForKey, parseInspectKey, rowKeysMatch } from './matches'

/** Compact breadcrumb segments for the active investigation context. */
export function investigationBreadcrumb({
  cluster,
  inspectKey,
  inspectRow,
}) {
  const row = inspectRow || (inspectKey ? parseInspectKey(inspectKey) : null)
  // The object's own namespace first: the browse namespace may be another one.
  const namespace = row?.namespace || row?.ref?.namespace || cluster?.selectedNamespace || cluster?.currentContext || ''
  if (!row?.kind) return null

  const segments = [row.kind]
  if (row.name) segments.push(row.name)

  if (!segments.length) return null

  return {
    namespace: namespace || '—',
    segments,
    full: [namespace, ...segments].filter(Boolean).join(' / '),
  }
}

export function inspectRowFromKey(key, view, rows = []) {
  if (!key) return null
  const fromRows = rows.find((r) => r.key === key)
  if (fromRows) return withInspectNamespace(fromRows, view)
  const parsed = parseInspectKey(key)
  if (!parsed) return null
  return withInspectNamespace({
    key,
    kind: parsed.kind,
    name: parsed.name,
    namespace: parsed.namespace,
    ref: parsed,
  }, view)
}

/** Built-in kinds that always live in a namespace. CRDs are left to discovery. */
export const NAMESPACED_BUILTIN_KINDS = new Set([
  'Pod', 'Deployment', 'ReplicaSet', 'StatefulSet', 'DaemonSet', 'Job', 'CronJob',
  'ReplicationController', 'Service', 'Endpoints', 'EndpointSlice', 'Ingress',
  'ConfigMap', 'Secret', 'PersistentVolumeClaim', 'ServiceAccount', 'Role',
  'RoleBinding', 'HorizontalPodAutoscaler', 'NetworkPolicy', 'PodDisruptionBudget',
  'Event', 'LimitRange', 'ResourceQuota',
])

/** The investigation's namespace (single-namespace scope), if any. */
export function investigationNamespace(view) {
  const st = view?.state || {}
  return st.namespaceScope?.primary || st.snapshot?.namespace || st.kubeContext?.namespace || ''
}

/**
 * Investigation surfaces (Overview, Graph, signals, inspector cross-links) use
 * `Kind/name` keys, which carry no namespace. Fill it from the investigation
 * for built-in namespaced kinds so the inspector never treats a Pod as
 * cluster-scoped. Unknown kinds keep their (possibly empty) namespace.
 */
export function withInspectNamespace(row, view, fallbackNamespace = '') {
  if (!row || row.namespace || !NAMESPACED_BUILTIN_KINDS.has(row.kind)) return row
  const ns = investigationNamespace(view) || fallbackNamespace
  return ns ? { ...row, namespace: ns } : row
}

/**
 * The investigation, as far as it says anything about objects of namespace:
 * nothing when it covers another one. Its events and findings carry only kind
 * and name, so they would be taken for those of a namesake.
 */
export function viewForNamespace(view, namespace) {
  const investigated = investigationNamespace(view)
  const scope = view?.state?.namespaceScope
  const covered = !namespace || !investigated || namespace === investigated
    || scope?.allNamespaces || scope?.namespaces?.includes(namespace)
  return covered ? view : {}
}

/**
 * Row for key in rows. Investigation rows may carry no namespace; they are in
 * the investigated one, so they never stand for an object of another.
 */
export function findInspectRow(rows, key, view) {
  if (!key) return null
  const want = parseInspectKey(key)?.namespace || ''
  for (const r of rows || []) {
    if (!rowKeysMatch(r.key, key)) continue
    const row = withInspectNamespace(r, view)
    if (!want || !row.namespace || row.namespace === want) return row
  }
  return null
}

/** Row for an object that is in no list, from the snapshot or its key alone. */
export function unlistedInspectRow(key, view) {
  return withInspectNamespace(inspectRowForKey(key, viewForNamespace(view, parseInspectKey(key)?.namespace), []), view)
}
