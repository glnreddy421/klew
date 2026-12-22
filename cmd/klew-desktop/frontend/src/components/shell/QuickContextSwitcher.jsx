import { useEffect, useMemo, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import { displayContextName } from '../../lib/clusterContexts.js'
import { contextEnvTag, contextQueryScore, groupContextsForSwitcher } from '../../lib/contextTabs.js'
import { EnvBadge } from './ClusterNamespacePopover.jsx'
import { FavoriteStarIcon } from './ContextActionIcons.jsx'

/**
 * ⌘P quick switcher: a search box over every context, pinned first, then
 * recent, then the rest. Type a few letters, Enter switches. Scales to any
 * number of contexts, where the tabs hold only the few that are pinned.
 */
export function QuickContextSwitcher({
  open,
  onClose,
  contexts = [],
  favorites = [],
  recent = [],
  contextTags = {},
  contextAliases = {},
  active = '',
  locked = false,
  onSelect,
}) {
  const [query, setQuery] = useState('')
  const [cursor, setCursor] = useState(0)
  const listRef = useRef(null)

  useEffect(() => {
    if (open) {
      setQuery('')
      setCursor(0)
    }
  }, [open])

  const sections = useMemo(() => {
    const grouped = groupContextsForSwitcher(contexts, { favorites, recent, tags: contextTags })
    const q = query.trim()
    if (!q) return grouped
    // Searching: one list, best matches first, pinned and recent breaking ties.
    const rank = new Map()
    grouped.forEach((s, si) => s.items.forEach((c, i) => rank.set(c.name, si * 10000 + i)))
    const hits = contexts
      .map((c) => ({ c, score: contextQueryScore(q, c.name, contextAliases?.[c.name]) }))
      .filter((x) => x.score > 0)
      .sort((a, b) => b.score - a.score || (rank.get(a.c.name) ?? 0) - (rank.get(b.c.name) ?? 0))
      .map((x) => x.c)
    return hits.length ? [{ id: 'matches', title: '', items: hits }] : []
  }, [contexts, favorites, recent, contextTags, contextAliases, query])

  const flat = useMemo(() => sections.flatMap((s) => s.items), [sections])

  useEffect(() => {
    setCursor((c) => Math.min(c, Math.max(0, flat.length - 1)))
  }, [flat.length])

  useEffect(() => {
    listRef.current?.querySelector('.quick-switcher-item.is-cursor')?.scrollIntoView({ block: 'nearest' })
  }, [cursor])

  if (!open) return null

  function choose(name) {
    if (!name) return
    onClose?.()
    if (!locked && name !== active) onSelect?.(name)
  }

  function onKeyDown(e) {
    if (e.key === 'Escape') {
      e.preventDefault()
      onClose?.()
    } else if (e.key === 'ArrowDown') {
      e.preventDefault()
      setCursor((c) => (flat.length ? (c + 1) % flat.length : 0))
    } else if (e.key === 'ArrowUp') {
      e.preventDefault()
      setCursor((c) => (flat.length ? (c - 1 + flat.length) % flat.length : 0))
    } else if (e.key === 'Enter') {
      e.preventDefault()
      choose(flat[cursor]?.name)
    }
  }

  let index = -1
  return createPortal(
    <div className="quick-switcher-backdrop" onMouseDown={onClose}>
      <div
        className="quick-switcher"
        role="dialog"
        aria-label="Switch context"
        onMouseDown={(e) => e.stopPropagation()}
        onKeyDown={onKeyDown}
      >
        <input
          className="quick-switcher-input"
          autoFocus
          value={query}
          onChange={(e) => { setQuery(e.target.value); setCursor(0) }}
          placeholder={`Switch context… (${contexts.length})`}
          aria-label="Search contexts"
          aria-controls="quick-switcher-list"
          spellCheck={false}
        />
        {locked && (
          <p className="quick-switcher-note">Stop the investigation to switch context.</p>
        )}
        <ul className="quick-switcher-list" id="quick-switcher-list" role="listbox" ref={listRef}>
          {flat.length === 0 && <li className="quick-switcher-empty">No contexts match “{query}”.</li>}
          {sections.map((s) => [
            s.title ? <li key={`h-${s.id}`} className="quick-switcher-section" role="presentation">{s.title}</li> : null,
            ...s.items.map((c) => {
              index += 1
              const i = index
              const isActive = c.name === active
              const pinIndex = favorites.indexOf(c.name)
              const label = displayContextName(contextAliases, c.name, { truncate: false })
              const env = contextEnvTag(contextTags?.[c.name])
              return (
                <li
                  key={`${s.id}-${c.name}`}
                  role="option"
                  aria-selected={i === cursor}
                  className={['quick-switcher-item', i === cursor ? 'is-cursor' : '', isActive ? 'is-active' : ''].filter(Boolean).join(' ')}
                  onMouseMove={() => setCursor(i)}
                  onClick={() => choose(c.name)}
                >
                  <span className={`context-env-dot tone-${env ? env.tone : 'none'}`} aria-hidden="true" />
                  <span className="quick-switcher-name mono">{label}</span>
                  {label !== c.name && <span className="quick-switcher-real mono">{c.name}</span>}
                  {env && <EnvBadge env={env} />}
                  <span className="quick-switcher-meta">
                    {isActive && <span className="quick-switcher-current">current</span>}
                    {pinIndex >= 0 && (
                      <span className="quick-switcher-pin" title="Pinned as a tab">
                        <FavoriteStarIcon size={11} filled />
                        {pinIndex < 9 && <kbd>⌘{pinIndex + 1}</kbd>}
                      </span>
                    )}
                  </span>
                </li>
              )
            }),
          ])}
        </ul>
        <div className="quick-switcher-foot">
          <span><kbd>↑</kbd><kbd>↓</kbd> move</span>
          <span><kbd>↵</kbd> switch</span>
          <span><kbd>esc</kbd> close</span>
        </div>
      </div>
    </div>,
    document.body,
  )
}
