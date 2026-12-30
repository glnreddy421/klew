import { useCallback, useEffect, useRef, useState } from 'react'
import { CheckReach, ReachChoices } from '../../wailsjs/go/main/App'
import { portsFor } from '../lib/reach.js'

const EMPTY_FORM = { fromNs: '', from: '', toNs: '', to: '', port: '' }
const NO_CHOICES = { items: [], unlisted: [], loading: false, error: '' }
const LOADING = { ...NO_CHOICES, loading: true }

/** Objects of one namespace to pick from, re-read when the pair changes. */
function useChoices(active, context, kubeconfig, namespace, token) {
  const [state, setState] = useState(NO_CHOICES)
  // What the objects were read from. Those of another cluster or namespace
  // must not be offered, not even for the moment a new list takes to load.
  const source = JSON.stringify([context, kubeconfig, namespace])
  useEffect(() => {
    if (!active || !namespace) {
      setState(NO_CHOICES)
      return undefined
    }
    let stale = false
    setState((prev) => ({ ...prev, source, items: prev.source === source ? prev.items : [], loading: true, error: '' }))
    ReachChoices({ context, kubeconfig, namespace })
      .then((r) => {
        if (!stale) setState({ source, items: r?.items || [], unlisted: r?.unlisted || [], loading: false, error: '' })
      })
      .catch((err) => {
        if (!stale) setState({ ...NO_CHOICES, source, error: String(err) })
      })
    return () => { stale = true }
  }, [active, context, kubeconfig, namespace, source, token])
  if (state.source && state.source !== source) return LOADING
  return state
}

/**
 * State of the Reach screen: both ends, the port and the last answer. It
 * lives above the screen, so opening a policy and coming back keeps it. The
 * check runs by itself once both ends and a port are known.
 */
export function useReach({ active, context, kubeconfig, defaultNamespace }) {
  const [form, setForm] = useState(EMPTY_FORM)
  const [token, setToken] = useState(0)
  const [answer, setAnswer] = useState({ result: null, error: '', loading: false })

  const contextRef = useRef(context)
  useEffect(() => {
    if (contextRef.current === context) return
    contextRef.current = context
    setForm(EMPTY_FORM)
  }, [context])

  const fromNs = form.fromNs || defaultNamespace || ''
  const toNs = form.toNs || fromNs
  const fromChoices = useChoices(active, context, kubeconfig, fromNs, token)
  const otherChoices = useChoices(active && toNs !== fromNs, context, kubeconfig, toNs, token)
  const toChoices = toNs === fromNs ? fromChoices : otherChoices

  // With one port there is nothing to choose.
  const ports = portsFor(form.to, toChoices)
  const port = form.port || (ports.length === 1 ? ports[0].value : '')

  const { from, to } = form
  useEffect(() => {
    if (!active) return undefined
    if (!from || !to || !port) {
      setAnswer({ result: null, error: '', loading: false })
      return undefined
    }
    let stale = false
    setAnswer((prev) => ({ ...prev, loading: true, error: '' }))
    const [number, protocol] = port.split('/')
    CheckReach({ context, kubeconfig, namespace: fromNs, from, toNamespace: toNs, to, port: number, protocol })
      .then((result) => { if (!stale) setAnswer({ result, error: '', loading: false }) })
      .catch((err) => { if (!stale) setAnswer({ result: null, error: String(err), loading: false }) })
    return () => { stale = true }
  }, [active, context, kubeconfig, fromNs, from, toNs, to, port, token])

  const setFromNs = useCallback((ns) => setForm((f) => ({ ...f, fromNs: ns, from: '', toNs: f.toNs || f.fromNs || defaultNamespace || '' })), [defaultNamespace])
  const setToNs = useCallback((ns) => setForm((f) => ({ ...f, toNs: ns, to: '', port: '' })), [])
  // Picking an object fixes its namespace, so browsing elsewhere in the app
  // does not move it to another one.
  const setFrom = useCallback((key) => setForm((f) => ({ ...f, fromNs: f.fromNs || defaultNamespace || '', from: key })), [defaultNamespace])
  const setTo = useCallback((key) => setForm((f) => ({ ...f, toNs: f.toNs || f.fromNs || defaultNamespace || '', to: key, port: '' })), [defaultNamespace])
  const setPort = useCallback((value) => setForm((f) => ({ ...f, port: value })), [])
  const checkAgain = useCallback(() => setToken((n) => n + 1), [])

  /** Fills one end from a table row and clears the other. */
  const start = useCallback(({ from: source, to: dest }) => {
    const row = source || dest
    const key = `${row.kind}/${row.name}`
    setForm(source
      ? { ...EMPTY_FORM, fromNs: row.namespace, from: key }
      : { ...EMPTY_FORM, fromNs: row.namespace, toNs: row.namespace, to: key })
  }, [])

  return {
    fromNs, from, toNs, to, port, ports, fromChoices, toChoices, answer,
    setFromNs, setFrom, setToNs, setTo, setPort, checkAgain, start,
  }
}
