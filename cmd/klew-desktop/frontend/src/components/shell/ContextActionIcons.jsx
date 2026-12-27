/** Icons for context list actions (pin, launch default). */

const VB = 24
const STROKE = 1.65

function svgProps({ size, className, extraClass }) {
  const cls = ['context-action-icon', extraClass, className].filter(Boolean).join(' ')
  return { className: cls, viewBox: `0 0 ${VB} ${VB}`, width: size, height: size, 'aria-hidden': true }
}

/** Thumbtack (Lucide "pin"); solid head when pinned. */
const PIN_HEAD =
  'M9 10.76a2 2 0 0 1-1.11 1.79l-1.78.9A2 2 0 0 0 5 15.24V16a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1v-.76a2 2 0 0 0-1.11-1.79l-1.78-.9A2 2 0 0 1 15 10.76V7a1 1 0 0 1 1-1 2 2 0 0 0 0-4H8a2 2 0 0 0 0 4 1 1 0 0 1 1 1z'

export function PinIcon({ filled = false, size = 16, className = '' }) {
  const props = svgProps({
    size,
    className,
    extraClass: ['context-action-pin', filled ? 'is-filled' : 'is-outline'].join(' '),
  })

  return (
    <svg {...props} fill="none" stroke="currentColor" strokeWidth={STROKE} strokeLinecap="round" strokeLinejoin="round">
      <path d="M12 17v5" />
      <path d={PIN_HEAD} fill={filled ? 'currentColor' : 'none'} />
    </svg>
  )
}

const HOME_SHELL = 'M4 10.2 12 3.6l8 6.6V20a1.6 1.6 0 0 1-1.6 1.6H5.6A1.6 1.6 0 0 1 4 20V10.2z'
const HOME_DOOR = 'M9.8 21.6V13.2h4.4v8.4'

export function LaunchDefaultIcon({ active = false, size = 16, className = '' }) {
  const props = svgProps({
    size,
    className,
    extraClass: ['context-action-home', active ? 'is-active' : 'is-outline'].join(' '),
  })

  return (
    <svg {...props} fill="none">
      <path
        d={HOME_SHELL}
        fill={active ? 'currentColor' : 'none'}
        fillOpacity={active ? 0.22 : 0}
        stroke="currentColor"
        strokeWidth={STROKE}
        strokeLinecap="round"
        strokeLinejoin="round"
      />
      <path
        d={HOME_DOOR}
        stroke="currentColor"
        strokeWidth={STROKE}
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </svg>
  )
}

/** Clock / history mark for per-context event recording. */
export function RecordHistoryIcon({ active = false, size = 16, className = '' }) {
  const props = svgProps({
    size,
    className,
    extraClass: ['context-action-record', active ? 'is-active' : 'is-outline'].join(' '),
  })

  return (
    <svg {...props} fill="none">
      <circle
        cx="12"
        cy="12"
        r="8.2"
        fill={active ? 'currentColor' : 'none'}
        fillOpacity={active ? 0.18 : 0}
        stroke="currentColor"
        strokeWidth={STROKE}
      />
      <path
        d="M12 7.6v4.6l3.1 1.9"
        stroke="currentColor"
        strokeWidth={STROKE}
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </svg>
  )
}
