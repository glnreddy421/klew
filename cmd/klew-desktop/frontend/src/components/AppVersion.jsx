import { useAppInfo } from '../hooks/useAppInfo'
import { appVersionDisplay } from '../lib/appVersion.js'

/** The running Klew version in small print; hover for commit and build date. */
export function AppVersion({ className = '' }) {
  const shown = appVersionDisplay(useAppInfo())
  if (!shown) return null
  return (
    <div
      className={['app-version', shown.dev ? 'is-dev' : '', className].filter(Boolean).join(' ')}
      title={shown.title}
    >
      Klew {shown.label}
    </div>
  )
}
