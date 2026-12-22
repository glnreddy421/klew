/**
 * Builds a `kubectl debug` command for the user to copy and run themselves.
 * Klew never runs it: starting a debug container is a write to the cluster.
 *
 * Flag rules follow kubectl's own validation (kubectl/pkg/cmd/debug):
 * - --target only works for an ephemeral container; kubectl rejects it with
 *   --copy-to ("Use --share-processes instead").
 * - --share-processes only applies to --copy-to, and only when passed.
 * - -c is never passed: in copy mode a name that matches an existing container
 *   changes that container instead of adding a debugger. Without -c kubectl
 *   picks a free name (debugger-xxxxx) in both modes.
 */

/** Suggested debug images. Edit this list to change the picker. */
export const DEBUG_IMAGES = [
  { image: 'nicolaka/netshoot', label: 'netshoot', hint: 'Network tools: curl, dig, tcpdump, ss, iperf' },
  { image: 'busybox', label: 'busybox', hint: 'Tiny; basic shell utilities' },
  { image: 'alpine', label: 'alpine', hint: 'Small; add tools with apk' },
  { image: 'ubuntu', label: 'ubuntu', hint: 'Full userland; add tools with apt' },
]

export const DEFAULT_DEBUG_IMAGE = DEBUG_IMAGES[0].image
export const DEFAULT_DEBUG_SHELL = 'sh'
export const DEBUG_PROFILE = 'general'

const MAX_POD_NAME = 253
const COPY_SUFFIX = '-debug'
const DNS_SUBDOMAIN = /^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$/

/**
 * Quotes one shell word. Plain words (image refs, context ARNs) stay bare;
 * anything else is wrapped in single quotes. A leading = or ~ is quoted so zsh
 * does not expand it.
 */
export function debugQuote(value) {
  const s = String(value ?? '')
  if (!s) return "''"
  if (/^[A-Za-z0-9._/:@+,%-][A-Za-z0-9._/:@+=,%-]*$/.test(s)) return s
  return `'${s.replace(/'/g, `'\\''`)}'`
}

/** Default name for the pod copy: <pod>-debug, kept within the name limit. */
export function defaultCopyName(pod) {
  const base = String(pod || '').trim()
  if (!base) return ''
  return `${base.slice(0, MAX_POD_NAME - COPY_SUFFIX.length).replace(/[-.]+$/, '')}${COPY_SUFFIX}`
}

export function isValidPodName(name) {
  const s = String(name || '')
  return s.length > 0 && s.length <= MAX_POD_NAME && DNS_SUBDOMAIN.test(s)
}

function splitWords(text) {
  return String(text || '').trim().split(/\s+/).filter(Boolean)
}

/**
 * Picks the container a debugger should target: the first one that is not
 * running and ready, else the first container.
 * @param {{ name: string, state?: { state?: string, ready?: string|boolean, reason?: string } }[]} containers
 */
export function defaultTargetContainer(containers = []) {
  const list = (containers || []).filter((c) => c?.name)
  if (!list.length) return ''
  const failing = list.find((c) => {
    const st = c.state || {}
    const state = String(st.state || '').toLowerCase()
    const ready = st.ready
    const notReady = ready === false || String(ready).toLowerCase() === 'false' || String(ready).toLowerCase() === 'no'
    return (state && state !== 'running') || notReady
  })
  return (failing || list[0]).name
}

/**
 * @param {object} opts
 * @param {string} [opts.context] kube context
 * @param {string} [opts.kubeconfig] non-default kubeconfig path
 * @param {string} opts.namespace
 * @param {string} opts.pod
 * @param {string} opts.image
 * @param {string} [opts.target] container to target (ephemeral mode only)
 * @param {boolean} [opts.copy] debug a copy of the pod (--copy-to)
 * @param {string} [opts.copyName] name for the copy; defaults to <pod>-debug
 * @param {boolean} [opts.shareProcesses] --share-processes (copy mode only)
 * @param {string} [opts.shell] command run in the debug container; defaults to sh
 * @returns {{ command: string, error: string, notes: string[] }}
 */
export function buildDebugCommand({
  context = '',
  kubeconfig = '',
  namespace = '',
  pod = '',
  image = '',
  target = '',
  copy = false,
  copyName = '',
  shareProcesses = false,
  shell = DEFAULT_DEBUG_SHELL,
} = {}) {
  const ns = String(namespace || '').trim()
  const podName = String(pod || '').trim()
  const img = String(image || '').trim()
  const ctx = String(context || '').trim()
  const cfg = String(kubeconfig || '').trim()
  const tgt = String(target || '').trim()
  const notes = []

  if (!podName) return { command: '', error: 'No pod selected.', notes }
  if (!ns) return { command: '', error: 'The pod has no namespace.', notes }
  if (!img) return { command: '', error: 'Choose an image or enter your own.', notes }
  if (/\s/.test(img)) return { command: '', error: 'Image names cannot contain spaces.', notes }

  const parts = ['kubectl']
  if (cfg) parts.push('--kubeconfig', debugQuote(cfg))
  if (ctx) parts.push(ctx.startsWith('-') ? `--context=${debugQuote(ctx)}` : `--context ${debugQuote(ctx)}`)
  parts.push('-n', debugQuote(ns), 'debug', '-it', debugQuote(podName), `--image=${debugQuote(img)}`)

  if (copy) {
    const name = String(copyName || '').trim() || defaultCopyName(podName)
    if (!isValidPodName(name)) {
      return { command: '', error: 'The copy name must be a valid pod name: lowercase letters, digits, - and .', notes }
    }
    if (name === podName) return { command: '', error: 'The copy needs a different name from the pod.', notes }
    parts.push(`--copy-to=${debugQuote(name)}`)
    if (shareProcesses) parts.push('--share-processes')
    if (tgt) notes.push('--target is left out: kubectl does not allow it with --copy-to.')
  } else if (tgt) {
    parts.push(`--target=${debugQuote(tgt)}`)
  }
  parts.push(`--profile=${DEBUG_PROFILE}`)

  const words = splitWords(shell)
  parts.push('--', ...(words.length ? words : [DEFAULT_DEBUG_SHELL]).map(debugQuote))
  return { command: parts.join(' '), error: '', notes }
}
