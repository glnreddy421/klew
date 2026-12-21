/** Label and tooltip for the running Klew build, from GetAppInfo. */

function clean(value, missing) {
  const s = String(value || '').trim()
  return s && s !== missing ? s : ''
}

/**
 * @param {{ version?: string, commit?: string, date?: string } | null} info
 * @returns {{ label: string, title: string, dev: boolean } | null}
 */
export function appVersionDisplay(info) {
  const version = clean(info?.version, '').replace(/^v/, '')
  if (!version) return null
  const commit = clean(info?.commit, 'none')
  const date = clean(info?.date, 'unknown')
  // Release builds stamp the commit and date; local builds (wails dev) do not.
  const dev = !commit && !date
  const label = dev ? `v${version} dev` : `v${version}`
  const parts = [`Klew v${version}`]
  if (commit) parts.push(`commit ${commit}`)
  if (date) parts.push(`built ${date}`)
  if (dev) parts.push('local development build')
  return { label, title: parts.join(' · '), dev }
}
