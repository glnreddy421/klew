import { useEffect, useRef } from 'react'
import { HoverTip } from '../HoverTip.jsx'
import { displayContextName } from '../../lib/clusterContexts.js'
import { contextAfterClose, contextEnvTag, contextTabsFor } from '../../lib/contextTabs.js'
import { FavoriteStarIcon } from './ContextActionIcons.jsx'

/**
 * Context tabs in the top bar, like browser tabs: one per pinned context, in
 * pin order, plus the current context when it is not pinned (a temporary tab
 * with a pin button). Tabs share the width and squeeze like Chrome's, then
 * scroll. Every tab has ✕: it unpins the tab, and closing the current tab
 * moves to the tab beside it. ⌘1–⌘9 follow the pinned order; + opens the
 * quick switcher.
 */
export function PinnedContextBar({
  pinned = [],
  active = '',
  locked = false,
  recentContexts = [],
  contextAliases = {},
  contextTags = {},
  onSelect,
  onUnpin,
  onPin,
  onOpenSwitcher,
}) {
  const stripRef = useRef(null)
  const tabs = contextTabsFor(pinned, active)

  // Keep the current tab in view when it changes or tabs are added.
  useEffect(() => {
    const strip = stripRef.current
    const el = strip?.querySelector('.context-tab.is-active')
    if (!strip || !el) return
    const left = el.offsetLeft
    const right = left + el.offsetWidth
    if (left < strip.scrollLeft) strip.scrollLeft = left - 8
    else if (right > strip.scrollLeft + strip.clientWidth) strip.scrollLeft = right - strip.clientWidth + 8
  }, [active, tabs.length])

  // A vertical wheel scrolls the strip sideways once tabs are at their narrowest.
  function onWheel(e) {
    const strip = stripRef.current
    if (!strip || Math.abs(e.deltaY) <= Math.abs(e.deltaX)) return
    strip.scrollLeft += e.deltaY
  }

  function close(name) {
    const isPinned = pinned.includes(name)
    if (name === active) {
      const next = contextAfterClose(tabs, name, recentContexts)
      if (!next || locked) return
      onSelect?.(next)
    }
    if (isPinned) onUnpin?.(name)
  }

  return (
    <div className="context-tabs" role="tablist" aria-label="Context tabs">
      <div className="context-tabs-strip" ref={stripRef} onWheel={onWheel}>
        {tabs.map((name) => {
          const index = pinned.indexOf(name)
          const isPinned = index >= 0
          const isActive = name === active
          const label = displayContextName(contextAliases, name, { truncate: false })
          const env = contextEnvTag(contextTags?.[name])
          const closeTarget = isActive ? contextAfterClose(tabs, name, recentContexts) : name
          const canClose = isActive ? Boolean(closeTarget) && !locked : true
          const tip = isActive
            ? `${label} (current)`
            : locked ? 'Context locked' : `Switch to ${label}`
          const detail = locked && !isActive
            ? 'Stop the investigation to switch context.'
            : [label !== name ? name : '', isPinned && index < 9 ? `⌘${index + 1}` : '', !isPinned ? 'Not pinned' : '']
              .filter(Boolean).join(' · ') || undefined
          const closeTitle = !canClose
            ? (locked ? 'Stop the investigation to switch context' : 'No other context to switch to')
            : isActive
              ? `Close tab and switch to ${displayContextName(contextAliases, closeTarget, { truncate: false })}`
              : isPinned ? 'Close tab (unpin)' : 'Close tab'
          return (
            <div
              key={name}
              className={[
                'context-tab',
                isActive ? 'is-active' : '',
                isPinned ? '' : 'is-temporary',
              ].filter(Boolean).join(' ')}
            >
              <HoverTip label={tip} detail={detail} side="bottom" className="context-tab-tip">
                <button
                  type="button"
                  role="tab"
                  className="context-tab-main"
                  onClick={() => !locked && !isActive && onSelect?.(name)}
                  onAuxClick={(e) => { if (e.button === 1 && canClose) close(name) }}
                  disabled={locked && !isActive}
                  aria-selected={isActive}
                  aria-label={label}
                >
                  <span className={`context-env-dot tone-${env ? env.tone : 'none'}`} aria-hidden="true" />
                  <span className="context-tab-label mono">{label}</span>
                </button>
              </HoverTip>
              {!isPinned && (
                <button
                  type="button"
                  className="context-tab-action is-pin"
                  onClick={() => onPin?.(name)}
                  aria-label={`Pin ${label} as a tab`}
                  title="Pin as a tab"
                >
                  <FavoriteStarIcon size={11} />
                </button>
              )}
              <button
                type="button"
                className="context-tab-action is-close"
                onClick={() => close(name)}
                disabled={!canClose}
                aria-label={`Close tab ${label}`}
                title={closeTitle}
              >
                <svg viewBox="0 0 16 16" width="9" height="9" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" aria-hidden="true">
                  <path d="M4 4l8 8M12 4l-8 8" />
                </svg>
              </button>
            </div>
          )
        })}
      </div>
      <button
        type="button"
        className="context-tabs-add"
        onClick={onOpenSwitcher}
        aria-label="Open a context"
        title="Open a context (⌘P)"
      >
        <svg viewBox="0 0 16 16" width="11" height="11" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" aria-hidden="true">
          <path d="M8 3v10M3 8h10" />
        </svg>
      </button>
    </div>
  )
}
