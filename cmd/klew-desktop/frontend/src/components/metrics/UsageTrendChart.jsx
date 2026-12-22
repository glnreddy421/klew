import { useRef, useState } from 'react'
import { usageChartMax } from '../../lib/usageHistory.js'

const W = 300
const H = 64
/** Shortest time span drawn, so the first few readings don't stretch edge to edge. */
const MIN_SPAN_MS = 5 * 60 * 1000

function agoLabel(ms) {
  const s = Math.max(0, Math.round(ms / 1000))
  if (s < 60) return 'now'
  const m = Math.round(s / 60)
  return `${m}m ago`
}

/**
 * Usage over time for one resource (CPU or memory) from in-app readings:
 * a filled line for usage, dashed for the summed requests, dotted for limits.
 */
export function UsageTrendChart({
  samples = [],
  field,
  requestField,
  limitField,
  fmt = (v) => String(v),
  tone = 'ok',
  label = 'Usage',
}) {
  const svgRef = useRef(null)
  const [hover, setHover] = useState(null)
  const points = samples.filter((s) => s?.[field] != null)

  if (points.length < 2) {
    return (
      <div className={`usage-trend is-empty tone-${tone}`}>
        <span className="usage-trend-empty muted">The graph builds up as this page refreshes</span>
      </div>
    )
  }

  const end = points[points.length - 1].t
  const start = Math.min(points[0].t, end - MIN_SPAN_MS)
  const span = Math.max(1, end - start)
  const max = usageChartMax(points, field, { requestField, limitField })
  const x = (t) => ((t - start) / span) * W
  const y = (v) => H - (Math.max(0, Number(v) || 0) / max) * (H - 4) - 2

  const line = points.map((p, i) => `${i ? 'L' : 'M'}${x(p.t).toFixed(1)},${y(p[field]).toFixed(1)}`).join(' ')
  const area = `${line} L${x(end).toFixed(1)},${H} L${x(points[0].t).toFixed(1)},${H} Z`
  const last = points[points.length - 1]
  const refLine = (key) => (last?.[key] > 0 ? y(last[key]) : null)
  const requestY = requestField ? refLine(requestField) : null
  const limitY = limitField ? refLine(limitField) : null

  function onMove(e) {
    const rect = svgRef.current?.getBoundingClientRect()
    if (!rect) return
    const t = start + ((e.clientX - rect.left) / rect.width) * span
    let best = points[0]
    for (const p of points) if (Math.abs(p.t - t) < Math.abs(best.t - t)) best = p
    setHover(best)
  }

  const shown = hover || last
  return (
    <div className={`usage-trend tone-${tone}`}>
      <div className="usage-trend-readout">
        <span className="usage-trend-readout-value mono">{fmt(shown[field])}</span>
        <span className="muted">{hover ? agoLabel(end - hover.t) : 'now'}</span>
        <span className="usage-trend-legend muted">
          {requestY != null && <span className="usage-trend-key is-request">request</span>}
          {limitY != null && <span className="usage-trend-key is-limit">limit</span>}
        </span>
      </div>
      <svg
        ref={svgRef}
        className="usage-trend-svg"
        viewBox={`0 0 ${W} ${H}`}
        preserveAspectRatio="none"
        role="img"
        aria-label={`${label} over the last ${Math.round(span / 60000)} minutes, now ${fmt(last[field])}`}
        onMouseMove={onMove}
        onMouseLeave={() => setHover(null)}
      >
        <path className="usage-trend-area" d={area} />
        {limitY != null && <line className="usage-trend-ref is-limit" x1="0" x2={W} y1={limitY} y2={limitY} />}
        {requestY != null && <line className="usage-trend-ref is-request" x1="0" x2={W} y1={requestY} y2={requestY} />}
        <path className="usage-trend-line" d={line} />
        {hover && (
          <line className="usage-trend-cursor" x1={x(hover.t)} x2={x(hover.t)} y1="0" y2={H} />
        )}
      </svg>
      <div className="usage-trend-axis muted">
        <span>{agoLabel(end - start)}</span>
        <span>now</span>
      </div>
    </div>
  )
}
