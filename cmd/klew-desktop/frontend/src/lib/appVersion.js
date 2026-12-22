/** Label and tooltip for the running Klew build, from GetAppInfo. */

function clean(value, missing) {
  const s = String(value || '').trim()
  return s && s !== missing ? s : ''
}

/** "2.2.1-36-g7c40efb" (git describe) → "2.2.1"; release versions are unchanged. */
function releaseNumber(version) {
  return version.replace(/-\d+-g[0-9a-f]+$/, '')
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
  const parts = [`Klew v${version}`]
  if (commit) parts.push(`commit ${commit}`)
  if (date) parts.push(`built ${date}`)
  if (dev) parts.push('local development build')
  return { label: `v${releaseNumber(version)}`, title: parts.join(' · '), dev }
}
