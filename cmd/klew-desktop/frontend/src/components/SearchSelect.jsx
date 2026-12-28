import { useEffect, useRef, useState } from 'react'
import { ChevronDown, PopoverPortal, usePopover, usePopoverFilter } from './shell/ClusterNamespacePopover.jsx'
import { filterOptions } from '../lib/reach.js'

const MAX_SHOWN = 100

/**
 * Pick one of options ({ value, label, note }) with a fuzzy search. With
 * parseCustom, text it accepts can be used even when it is not listed;
 * format then turns such a value into its label.
 */
export function SearchSelect({
  id,
  label,
  value,
  options,
  onChange,
  placeholder = 'Pick one',
  emptyText = 'Nothing to pick',
  footnote = '',
  loading = false,
  parseCustom,
  format = String,
}) {
  const { open, setOpen, anchorRef, panelRef } = usePopover()
  const { filter, setFilter, inputRef } = usePopoverFilter(open)
  const [active, setActive] = useState(0)
  const listRef = useRef(null)
  const buttonRef = useRef(null)

  const matches = filterOptions(options, filter)
  const custom = parseCustom?.(filter) || ''
  const rows = matches.slice(0, MAX_SHOWN)
  if (custom && !options.some((o) => o.value === custom)) rows.push({ value: custom, label: `Use ${format(custom)}`, note: '' })

  useEffect(() => setActive(0), [filter, open])
  useEffect(() => {
    listRef.current?.querySelector('[data-active="true"]')?.scrollIntoView({ block: 'nearest' })
  }, [active])

  const pick = (row) => {
    onChange(row.value)
    setOpen(false)
    buttonRef.current?.focus()
  }

  function onKeyDown(e) {
    if ((e.key === 'ArrowDown' || e.key === 'ArrowUp') && rows.length) {
      e.preventDefault()
      setActive((i) => (i + (e.key === 'ArrowDown' ? 1 : -1) + rows.length) % rows.length)
    } else if (e.key === 'Enter') {
      e.preventDefault()
      if (rows[active]) pick(rows[active])
    }
  }

  const current = options.find((o) => o.value === value)
  const text = current?.label || format(value || '')

  return (
    <div className="search-select" ref={anchorRef}>
      <button
        ref={buttonRef}
        type="button"
        id={id}
        className="search-select-btn"
        onClick={() => setOpen((v) => !v)}
        aria-expanded={open}
        aria-haspopup="listbox"
        aria-label={`${label}: ${value ? text : placeholder}`}
        title={value || undefined}
      >
        <span className={`search-select-value ${value ? '' : 'is-empty'}`}>{value ? text : placeholder}</span>
        {current?.note && <span className="search-select-note">{current.note}</span>}
        <ChevronDown />
      </button>
      <PopoverPortal
        open={open}
        anchorRef={anchorRef}
        panelRef={panelRef}
        className="shell-scope-popover target-picker search-select-panel"
        role="dialog"
        ariaLabel={label}
      >
        <div className="target-picker-search">
          <input
            ref={inputRef}
            type="text"
            value={filter}
            onChange={(e) => setFilter(e.target.value)}
            onKeyDown={onKeyDown}
            placeholder={parseCustom ? 'Search or type…' : 'Search…'}
            spellCheck={false}
            autoComplete="off"
            aria-label={`Search ${label}`}
          />
        </div>
        <ul className="target-picker-list" role="listbox" aria-label={label} ref={listRef}>
          {rows.map((o, i) => (
            <li key={o.value}>
              <button
                type="button"
                role="option"
                aria-selected={o.value === value}
                data-active={i === active}
                className={`target-picker-row ${o.value === value ? 'is-on' : ''} ${i === active ? 'is-active' : ''}`}
                onClick={() => pick(o)}
                onMouseMove={() => setActive(i)}
              >
                <span className="target-picker-name mono">{o.label}</span>
                {o.note && <span className="target-picker-kind">{o.note}</span>}
              </button>
            </li>
          ))}
          {matches.length > MAX_SHOWN && (
            <li className="target-picker-note">Showing {MAX_SHOWN} of {matches.length}. Keep typing to narrow.</li>
          )}
          {!rows.length && (
            <li className="target-picker-note">
              {loading ? 'Loading…' : filter.trim() ? `Nothing matches "${filter.trim()}"` : emptyText}
            </li>
          )}
        </ul>
        {footnote && <p className="target-picker-warn">{footnote}</p>}
      </PopoverPortal>
    </div>
  )
}
