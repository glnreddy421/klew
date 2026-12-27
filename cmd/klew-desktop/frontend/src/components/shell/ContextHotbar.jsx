import { useEffect, useMemo, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import { HoverTip } from '../HoverTip.jsx'
import { displayContextName } from '../../lib/clusterContexts.js'
import { contextEnvTag, contextTabsFor } from '../../lib/contextTabs.js'
import { MAX_CONTEXT_LETTERS, hotbarLetters, moveContext } from '../../lib/contextHotbar.js'

const DRAG_THRESHOLD = 5

/**
 * Strip of pinned contexts on the far left, one icon each in pin order, plus
 * the current context when it is not pinned (dashed). Click switches, drag
 * reorders, right-click renames, changes the letters or unpins. ⌘1–⌘9 follow
 * the pinned order; + opens the quick switcher.
 */
export function ContextHotbar({
  pinned = [],
  active = '',
  statusTone = 'muted',
  connecting = false,
  locked = false,
  contextAliases = {},
  contextTags = {},
  contextLetters = {},
  onSelect,
  onTogglePin,
  onReorder,
  onRename,
  onLettersChange,
  onOpenSwitcher,
}) {
  const [dragOrder, setDragOrder] = useState(null)
  const [menu, setMenu] = useState(null)
  const dragRef = useRef(null)
  const draggedRef = useRef(false)
  const listRef = useRef(null)

  const order = dragOrder || pinned
  const names = contextTabsFor(order, active)
  const letters = useMemo(
    () => hotbarLetters(contextTabsFor(pinned, active), { aliases: contextAliases, custom: contextLetters }),
    [pinned, active, contextAliases, contextLetters],
  )

  useEffect(() => {
    listRef.current?.querySelector('.is-active')?.scrollIntoView({ block: 'nearest' })
  }, [active, names.length])

  function onPointerDown(e, name) {
    draggedRef.current = false
    if (e.button !== 0 || e.ctrlKey || !pinned.includes(name)) return
    dragRef.current = { name, y: e.clientY, order: pinned, moving: false }
    e.currentTarget.setPointerCapture?.(e.pointerId)
  }

  function onPointerMove(e) {
    const drag = dragRef.current
    if (!drag) return
    if (!drag.moving) {
      if (Math.abs(e.clientY - drag.y) < DRAG_THRESHOLD) return
      drag.moving = true
      draggedRef.current = true
    }
    const list = listRef.current?.getBoundingClientRect()
    if (!list) return
    const target = document.elementFromPoint(list.left + list.width / 2, e.clientY)
      ?.closest('[data-hotbar-context]')?.dataset.hotbarContext
    if (!target || target === drag.name || !drag.order.includes(target)) {
      setDragOrder(drag.order)
      return
    }
    drag.order = moveContext(drag.order, drag.name, target)
    setDragOrder(drag.order)
  }

  function endDrag(commit) {
    const drag = dragRef.current
    dragRef.current = null
    setDragOrder(null)
    // No click follows a cancelled drag, so don't swallow the next one.
    if (!commit) draggedRef.current = false
    if (commit && drag?.moving) onReorder?.(drag.order)
  }

  function openMenu(e, name) {
    e.preventDefault()
    const r = e.currentTarget.getBoundingClientRect()
    setMenu({ name, x: r.right + 6, y: r.top, trigger: e.currentTarget })
  }

  return (
    <nav className="context-hotbar" aria-label="Pinned contexts">
      <ul className="context-hotbar-list" ref={listRef}>
        {names.map((name) => {
          const index = pinned.indexOf(name)
          const isPinned = index >= 0
          const isActive = name === active
          const label = displayContextName(contextAliases, name, { truncate: false })
          const env = contextEnvTag(contextTags?.[name])
          const detail = [
            label !== name ? name : '',
            env?.tag,
            isPinned && index < 9 ? `⌘${index + 1}` : '',
            isPinned ? '' : 'Not pinned',
            locked && !isActive ? 'Stop the investigation to switch' : '',
          ].filter(Boolean).join(' · ')
          return (
            <li key={name}>
              <HoverTip label={isActive ? `${label} (current)` : label} detail={detail} side="right" disabled={Boolean(dragOrder || menu)}>
                <button
                  type="button"
                  data-hotbar-context={name}
                  className={[
                    'context-hotbar-item',
                    `tone-${env ? env.tone : 'none'}`,
                    isActive ? 'is-active' : '',
                    isPinned ? '' : 'is-temporary',
                    dragOrder && dragRef.current?.name === name ? 'is-dragging' : '',
                  ].filter(Boolean).join(' ')}
                  aria-current={isActive ? 'true' : undefined}
                  aria-disabled={locked && !isActive ? 'true' : undefined}
                  aria-label={label}
                  onPointerDown={(e) => onPointerDown(e, name)}
                  onPointerMove={onPointerMove}
                  onPointerUp={() => endDrag(true)}
                  onPointerCancel={() => endDrag(false)}
                  onContextMenu={(e) => openMenu(e, name)}
                  onClick={() => {
                    if (draggedRef.current) {
                      draggedRef.current = false
                      return
                    }
                    if (!locked && !isActive) onSelect?.(name)
                  }}
                >
                  {letters[name]}
                  {isActive && (
                    <span
                      className={`topbar-status-dot tone-${connecting ? 'warn is-busy' : statusTone}`}
                      aria-hidden="true"
                    />
                  )}
                </button>
              </HoverTip>
            </li>
          )
        })}
      </ul>
      <HoverTip label="Open a context" detail="⌘P" side="right">
        <button type="button" className="context-hotbar-add" onClick={onOpenSwitcher} aria-label="Open a context">
          <svg viewBox="0 0 16 16" width="13" height="13" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" aria-hidden="true">
            <path d="M8 3v10M3 8h10" />
          </svg>
        </button>
      </HoverTip>
      {menu && (
        <HotbarMenu
          key={menu.name}
          {...menu}
          label={displayContextName(contextAliases, menu.name, { truncate: false })}
          letters={letters[menu.name] || ''}
          index={pinned.indexOf(menu.name)}
          pinned={pinned}
          onTogglePin={onTogglePin}
          onReorder={onReorder}
          onRename={onRename}
          onLettersChange={onLettersChange}
          onClose={() => {
            setMenu(null)
            menu.trigger?.focus?.()
          }}
        />
      )}
    </nav>
  )
}

function HotbarMenu({
  name, label, letters, index, pinned, x, y,
  onTogglePin, onReorder, onRename, onLettersChange, onClose,
}) {
  const [editing, setEditing] = useState('')
  const [value, setValue] = useState('')
  const [top, setTop] = useState(y)
  const ref = useRef(null)
  const closeRef = useRef(onClose)
  closeRef.current = onClose

  useEffect(() => {
    const el = ref.current
    if (el) setTop(Math.max(8, Math.min(y, window.innerHeight - el.offsetHeight - 8)))
    el?.querySelector(editing ? 'input' : 'button')?.focus()
  }, [editing, y])

  useEffect(() => {
    function onDown(e) {
      if (!ref.current?.contains(e.target)) closeRef.current()
    }
    const close = () => closeRef.current()
    document.addEventListener('pointerdown', onDown, true)
    window.addEventListener('resize', close)
    return () => {
      document.removeEventListener('pointerdown', onDown, true)
      window.removeEventListener('resize', close)
    }
  }, [])

  function onKeyDown(e) {
    if (e.key === 'Escape') {
      e.stopPropagation()
      onClose()
      return
    }
    if (editing || (e.key !== 'ArrowDown' && e.key !== 'ArrowUp')) return
    e.preventDefault()
    const items = [...ref.current.querySelectorAll('button:not(:disabled)')]
    const at = items.indexOf(document.activeElement)
    items[(at + (e.key === 'ArrowDown' ? 1 : -1) + items.length) % items.length]?.focus()
  }

  const run = (fn) => () => {
    fn()
    onClose()
  }
  const edit = (kind, initial) => () => {
    setValue(initial)
    setEditing(kind)
  }
  const isPinned = index >= 0

  return createPortal(
    <div
      ref={ref}
      className="context-hotbar-menu"
      role={editing ? 'dialog' : 'menu'}
      aria-label={label}
      style={{ left: x, top }}
      onKeyDown={onKeyDown}
    >
      {editing ? (
        <form
          onSubmit={(e) => {
            e.preventDefault()
            if (editing === 'name') onRename?.(name, value)
            else onLettersChange?.(name, value)
            onClose()
          }}
        >
          <label>
            {editing === 'name' ? 'Display name' : 'Letters on the icon'}
            <input
              value={value}
              onChange={(e) => setValue(e.target.value)}
              onFocus={(e) => e.target.select()}
              maxLength={editing === 'letters' ? MAX_CONTEXT_LETTERS : undefined}
              placeholder={editing === 'name' ? name : 'Automatic'}
              spellCheck={false}
            />
          </label>
          <p>{editing === 'name' ? 'Leave empty to use the kubeconfig name.' : 'Up to two. Leave empty for automatic letters.'}</p>
          <button type="submit" className="context-hotbar-menu-save">Save</button>
        </form>
      ) : (
        <>
          <div className="context-hotbar-menu-title">{label}</div>
          <button type="button" role="menuitem" onClick={edit('name', label)}>Rename…</button>
          <button type="button" role="menuitem" onClick={edit('letters', letters)}>Change letters…</button>
          {isPinned && pinned.length > 1 && (
            <>
              <button type="button" role="menuitem" disabled={index === 0} onClick={run(() => onReorder?.(moveContext(pinned, name, pinned[index - 1])))}>Move up</button>
              <button type="button" role="menuitem" disabled={index === pinned.length - 1} onClick={run(() => onReorder?.(moveContext(pinned, name, pinned[index + 1])))}>Move down</button>
            </>
          )}
          <button type="button" role="menuitem" onClick={run(() => onTogglePin?.(name))}>{isPinned ? 'Unpin' : 'Pin'}</button>
        </>
      )}
    </div>,
    document.body,
  )
}
