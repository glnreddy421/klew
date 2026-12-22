import { useState } from 'react'
import { HoverTip } from '../HoverTip.jsx'
import { displayContextName } from '../../lib/clusterContexts.js'
import { contextEnvTag } from '../../lib/contextTabs.js'
import { FavoriteStarIcon } from './ContextActionIcons.jsx'

/** Pinned contexts shown before the bar needs expanding. */
export const PINNED_BAR_COLLAPSED = 4
const EXPANDED_KEY = 'klew.pinnedBarExpanded'

function readExpanded() {
  try {
    return localStorage.getItem(EXPANDED_KEY) === '1'
  } catch {
    return false
  }
}

/**
 * The top bar's hotbar: contexts the user pinned, in pin order, one click to
 * switch. Shows the first few; the rest expand in place. ⌘1–⌘9 follow the
 * same order.
 */
export function PinnedContextBar({
  pinned = [],
  active = '',
  locked = false,
  contextAliases = {},
  contextTags = {},
  onSelect,
  onUnpin,
  onOpenPicker,
}) {
  const [expanded, setExpandedState] = useState(readExpanded)
  function setExpanded(next) {
    setExpandedState(next)
    try {
      localStorage.setItem(EXPANDED_KEY, next ? '1' : '0')
    } catch {
      /* storage unavailable: keep it for this session */
    }
  }

  if (!pinned.length) {
    return (
      <button
        type="button"
        className="pinned-context-empty"
        onClick={onOpenPicker}
        title="Pin contexts from the list to keep them here"
      >
        <FavoriteStarIcon size={12} />
        <span>Pin contexts</span>
      </button>
    )
  }

  const overflow = pinned.length > PINNED_BAR_COLLAPSED
  let shown = expanded || !overflow ? pinned : pinned.slice(0, PINNED_BAR_COLLAPSED)
  // Keep the active context visible when it is pinned past the fold.
  if (!expanded && overflow && pinned.includes(active) && !shown.includes(active)) {
    shown = [...shown.slice(0, PINNED_BAR_COLLAPSED - 1), active]
  }
  const hiddenCount = pinned.length - shown.length

  return (
    <div className={`pinned-context-bar ${expanded ? 'is-expanded' : ''}`} role="list" aria-label="Pinned contexts">
      {shown.map((name) => {
        const index = pinned.indexOf(name)
        const label = displayContextName(contextAliases, name)
        const fullLabel = displayContextName(contextAliases, name, { truncate: false })
        const env = contextEnvTag(contextTags?.[name])
        const isActive = name === active
        return (
          <div key={name} className={`pinned-context-chip ${isActive ? 'is-active' : ''}`} role="listitem">
            <HoverTip
              label={isActive ? `${fullLabel} (current)` : locked ? 'Context locked' : `Switch to ${fullLabel}`}
              detail={locked && !isActive
                ? 'Stop the investigation to switch context.'
                : index < 9 ? `⌘${index + 1}` : undefined}
              side="bottom"
            >
              <button
                type="button"
                className="pinned-context-chip-main"
                onClick={() => !locked && !isActive && onSelect?.(name)}
                disabled={locked && !isActive}
                aria-current={isActive ? 'true' : undefined}
                aria-label={`Switch to ${fullLabel}`}
              >
                {env && <span className={`context-env-dot tone-${env.tone}`} aria-hidden="true" />}
                <span className="mono">{label}</span>
              </button>
            </HoverTip>
            <button
              type="button"
              className="pinned-context-chip-close"
              onClick={() => onUnpin?.(name)}
              aria-label={`Unpin ${fullLabel}`}
              title={`Unpin ${fullLabel}`}
            >
              <svg viewBox="0 0 16 16" width="9" height="9" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" aria-hidden="true">
                <path d="M4 4l8 8M12 4l-8 8" />
              </svg>
            </button>
          </div>
        )
      })}
      {overflow && (
        <button
          type="button"
          className="pinned-context-toggle"
          onClick={() => setExpanded(!expanded)}
          aria-expanded={expanded}
          title={expanded ? 'Show fewer pinned contexts' : `Show all ${pinned.length} pinned contexts`}
        >
          {expanded ? (
            <svg viewBox="0 0 16 16" width="11" height="11" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
              <path d="M10 4L6 8l4 4" />
            </svg>
          ) : (
            <>+{hiddenCount}</>
          )}
        </button>
      )}
    </div>
  )
}
