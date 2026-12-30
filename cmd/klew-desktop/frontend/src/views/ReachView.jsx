import { Fragment } from 'react'
import { SearchSelect } from '../components/SearchSelect.jsx'
import {
  choicesFor, parseChoiceKey, parseNamespace, parsePort, parseStepObject, portLabel, reachHeadline, reachPath, stepTone, verdictTone,
} from '../lib/reach.js'

const MAX_OBJECTS = 4

/** Reach screen: can one workload connect to another, and what stops it? */
export function ReachView({ reach, namespaces = [], onOpenObject }) {
  const { answer } = reach
  const nsOptions = namespaces.map((n) => ({ value: n, label: n }))
  const { result } = answer

  return (
    <div className="reach-view">
      <div className="reach-form" role="group" aria-label="Connection to check">
        <Side
          title="From"
          side="from"
          nsOptions={nsOptions}
          ns={reach.fromNs}
          onNs={reach.setFromNs}
          value={reach.from}
          onValue={reach.setFrom}
          choices={reach.fromChoices}
          placeholder="Pick a workload or pod"
        />
        <span className="reach-form-arrow" aria-hidden="true"><Glyph tone="arrow" /></span>
        <Side
          title="To"
          side="to"
          nsOptions={nsOptions}
          ns={reach.toNs}
          onNs={reach.setToNs}
          value={reach.to}
          onValue={reach.setTo}
          choices={reach.toChoices}
          placeholder="Pick a Service, workload or pod"
        />
        <div className="reach-side reach-port">
          <span className="reach-side-title">Port</span>
          <SearchSelect
            label="Port"
            value={reach.port}
            options={reach.ports}
            onChange={reach.setPort}
            placeholder="Port"
            emptyText={reach.to ? 'No ports declared. Type a number.' : 'Pick a destination first'}
            parseCustom={parsePort}
            format={portLabel}
          />
        </div>
      </div>

      <div aria-live="polite">
        {answer.error && <p className="reach-error" role="alert">{answer.error}</p>}
        {!result && !answer.error && (
          <p className="reach-hint">
            {answer.loading ? 'Checking…' : hint(reach)}
          </p>
        )}
      </div>
      {result && (
        <Answer result={result} loading={answer.loading} onAgain={reach.checkAgain} onOpenObject={onOpenObject} />
      )}
    </div>
  )
}

function hint({ from, to, port }) {
  if (!from || !to) return 'Pick both ends to see whether they can connect, and what stops them if not.'
  return port ? '' : 'Pick a port to check.'
}

function Side({ title, side, nsOptions, ns, onNs, value, onValue, choices, placeholder }) {
  const unlisted = choices.unlisted || []
  return (
    <div className="reach-side">
      <span className="reach-side-title">{title}</span>
      <div className="reach-side-fields">
        <SearchSelect
          label={`${title}: namespace`}
          value={ns}
          options={nsOptions}
          onChange={onNs}
          placeholder="Namespace"
          emptyText="Type a namespace"
          parseCustom={parseNamespace}
        />
        <SearchSelect
          label={title}
          value={value}
          options={choicesFor(side, choices)}
          onChange={onValue}
          format={(key) => parseChoiceKey(key).name}
          placeholder={placeholder}
          loading={choices.loading}
          emptyText={ns ? `Nothing to pick in ${ns}` : 'Pick a namespace first'}
          footnote={choices.error
            ? `Could not list: ${choices.error}`
            : unlisted.length ? `Could not be listed: ${unlisted.join(', ')}` : ''}
        />
      </div>
    </div>
  )
}

function Answer({ result, loading, onAgain, onOpenObject }) {
  const tone = verdictTone(result.verdict)
  const { nodes, links } = reachPath(result)
  return (
    <section className={`reach-answer ${loading ? 'is-loading' : ''}`} aria-busy={loading}>
      <header className="reach-answer-head">
        <h3 className={`reach-verdict tone-${tone}`} aria-live="polite">{reachHeadline(result)}</h3>
        <button type="button" className="btn btn-outline" onClick={onAgain} disabled={loading}>
          {loading ? 'Checking…' : 'Check again'}
        </button>
      </header>

      <div className="reach-path" aria-hidden="true">
        {nodes.map((n, i) => (
          <Fragment key={`${n.title}-${n.sub}`}>
            {i > 0 && (
              <span className={`reach-link tone-${links[i - 1]}`}>
                <Glyph tone={links[i - 1] === 'ok' ? 'arrow' : links[i - 1]} />
              </span>
            )}
            <span className="reach-node">
              <span className="reach-node-title">{n.title}</span>
              <span className="reach-node-sub">{n.sub}</span>
            </span>
          </Fragment>
        ))}
      </div>

      <ol className="reach-steps">
        {(result.steps || []).map((s, i) => (
          <Step key={`${s.name}-${i}`} step={s} onOpenObject={onOpenObject} />
        ))}
      </ol>

      {result.caveats?.length > 0 && (
        <div className="reach-caveats">
          {result.caveats.map((c) => <p key={c}>{sentence(c)}</p>)}
        </div>
      )}
    </section>
  )
}

const STATUS_WORD = { ok: 'Passes', no: 'Blocked', warn: 'Partly blocked', unknown: 'Unknown', note: 'Note' }

function Step({ step, onOpenObject }) {
  const tone = stepTone(step.status)
  const objects = (step.objects || []).map(parseStepObject).filter(Boolean)
  return (
    <li className="reach-step">
      <span className={`reach-step-mark tone-${tone}`} role="img" aria-label={STATUS_WORD[tone]}><Glyph tone={tone} /></span>
      <div>
        <div className="reach-step-name">{step.name}</div>
        <p className="reach-step-detail">{sentence(step.detail)}</p>
        {objects.length > 0 && (
          <div className="reach-step-objects">
            {objects.slice(0, MAX_OBJECTS).map((o) => (
              <button
                key={`${o.kind}/${o.namespace}/${o.name}`}
                type="button"
                className="reach-object"
                onClick={() => onOpenObject?.(o)}
                title={`Open ${o.kind} ${o.name} in ${o.namespace}`}
              >
                <span className="muted">{o.kind}</span> {o.name}
              </button>
            ))}
            {objects.length > MAX_OBJECTS && <span className="muted">and {objects.length - MAX_OBJECTS} more</span>}
          </div>
        )}
      </div>
    </li>
  )
}

function sentence(text) {
  const t = String(text || '')
  return t.charAt(0).toUpperCase() + t.slice(1)
}

const GLYPHS = {
  ok: 'M3.5 8.5l3 3 6-7',
  no: 'M4.5 4.5l7 7M11.5 4.5l-7 7',
  warn: 'M8 3.5v5.5M8 12v.2',
  unknown: 'M5.8 6a2.2 2.2 0 1 1 3.3 1.9c-.7.4-1.1.9-1.1 1.6M8 12.3v.1',
  note: 'M8 7.5V12M8 4.2v.1',
  arrow: 'M2.5 8h11M9.5 4l4 4-4 4',
}

function Glyph({ tone }) {
  return (
    <svg viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d={GLYPHS[tone] || GLYPHS.unknown} />
    </svg>
  )
}
