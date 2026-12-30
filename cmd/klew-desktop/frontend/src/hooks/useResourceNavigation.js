import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import {
  CATEGORY_OVERVIEW_KIND,
  entitiesForKind,
  filterEntitiesBySearch,
  isCategoryOverview,
  pickDefaultKindSelection,
  resolveKindSelection,
  expandGroup,
  toggleExpandedGroup,
  visibleCategories,
} from '../lib/resourceNavigation.js'

/** Sidebar selection per context, so switching context tabs returns to it. */
const navMemory = new Map()

/**
 * Resource navigation state — independently expandable groups, kind selection.
 * Every category starts expanded the first time it appears; collapsing is
 * remembered for the life of the view.
 */
export function useResourceNavigation(tree, { enabled = true, memoryKey = '' } = {}) {
  const [expandedGroups, setExpandedGroups] = useState(() => new Set())
  const seenGroupsRef = useRef(new Set())
  const [selectedGroupId, setSelectedGroupId] = useState(null)
  const [selectedKind, setSelectedKind] = useState(null)
  const [selectedResourceId, setSelectedResourceId] = useState(null)
  const [showEmptyKinds, setShowEmptyKinds] = useState(true)
  const [entitySearchQuery, setEntitySearchQuery] = useState('')

  const categories = useMemo(
    () => (enabled ? visibleCategories(tree, showEmptyKinds) : []),
    [tree, showEmptyKinds, enabled],
  )

  // Expand categories on first sight only, so a group the user collapsed
  // stays collapsed when counts refresh.
  useEffect(() => {
    const fresh = categories.map((c) => c.id).filter((id) => !seenGroupsRef.current.has(id))
    if (!fresh.length) return
    fresh.forEach((id) => seenGroupsRef.current.add(id))
    setExpandedGroups((prev) => new Set([...prev, ...fresh]))
  }, [categories])

  const selectionRef = useRef({ selectedGroupId, selectedKind, selectedResourceId })
  selectionRef.current = { selectedGroupId, selectedKind, selectedResourceId }

  // Save the selection under the context being left; restore the next one's.
  const memoryKeyRef = useRef(memoryKey)
  useEffect(() => {
    const prev = memoryKeyRef.current
    if (prev === memoryKey) return
    memoryKeyRef.current = memoryKey
    if (prev) navMemory.set(prev, { ...selectionRef.current })
    const saved = memoryKey ? navMemory.get(memoryKey) : null
    if (!saved?.selectedGroupId) return
    setSelectedGroupId(saved.selectedGroupId)
    setSelectedKind(saved.selectedKind)
    setSelectedResourceId(saved.selectedResourceId || null)
    setExpandedGroups((prevGroups) => expandGroup(prevGroups, saved.selectedGroupId))
  }, [memoryKey])

  // Reconcile selection when the tree changes — not on every user click.
  useEffect(() => {
    if (!enabled) return
    const prev = selectionRef.current
    const next = resolveKindSelection(
      tree,
      { groupId: prev.selectedGroupId, kind: prev.selectedKind, resourceId: prev.selectedResourceId },
      showEmptyKinds,
    )
    if (
      next.groupId !== prev.selectedGroupId
      || next.kind !== prev.selectedKind
      || next.resourceId !== prev.selectedResourceId
    ) {
      setSelectedGroupId(next.groupId)
      setSelectedKind(next.kind)
      setSelectedResourceId(next.resourceId)
    }
  }, [tree, showEmptyKinds, enabled])

  // Open the selected category when selection moves; other open categories stay open.
  useEffect(() => {
    if (!enabled || !selectedGroupId) return
    setExpandedGroups((prev) => expandGroup(prev, selectedGroupId))
  }, [selectedGroupId, enabled])

  const entities = useMemo(() => {
    if (!enabled) return []
    return entitiesForKind(tree, selectedGroupId, selectedKind, selectedResourceId)
  }, [tree, selectedGroupId, selectedKind, selectedResourceId, enabled])

  const filteredEntities = useMemo(
    () => filterEntitiesBySearch(entities, entitySearchQuery),
    [entities, entitySearchQuery],
  )

  const selectedKindGroup = useMemo(() => {
    const cat = tree?.categories?.find((c) => c.id === selectedGroupId)
    return cat?.kinds?.find((k) =>
      selectedResourceId ? k.resourceId === selectedResourceId : k.kind === selectedKind,
    ) || null
  }, [tree, selectedGroupId, selectedKind, selectedResourceId])

  const toggleGroup = useCallback((groupId) => {
    setExpandedGroups((prev) => toggleExpandedGroup(prev, groupId))
  }, [])

  const selectKind = useCallback((groupId, kind, resourceId) => {
    // Seen at once by the reconcile effect, which on mount runs before the
    // next render and would otherwise put the default back.
    selectionRef.current = { selectedGroupId: groupId, selectedKind: kind, selectedResourceId: resourceId || null }
    setSelectedGroupId(groupId)
    setSelectedKind(kind)
    setSelectedResourceId(resourceId || null)
    setEntitySearchQuery('')
    setExpandedGroups((prev) => expandGroup(prev, groupId))
  }, [])

  // kind picks the virtual page: Overview (default) or Debug containers.
  const selectOverview = useCallback((groupId, kind = CATEGORY_OVERVIEW_KIND) => {
    selectKind(groupId, kind, null)
  }, [selectKind])

  const isOverviewSelected = isCategoryOverview(selectedKind)

  const toggleShowEmpty = useCallback(() => {
    setShowEmptyKinds((v) => !v)
  }, [])

  return {
    categories,
    expandedGroups,
    selectedGroupId,
    selectedKind,
    selectedResourceId,
    selectedKindGroup,
    showEmptyKinds,
    entitySearchQuery,
    entities,
    filteredEntities,
    toggleGroup,
    selectKind,
    selectOverview,
    isOverviewSelected,
    toggleShowEmpty,
    setEntitySearchQuery,
    pickDefault: () => pickDefaultKindSelection(tree, showEmptyKinds),
  }
}
