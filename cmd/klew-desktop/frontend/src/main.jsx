import React from 'react'
import ReactDOM from 'react-dom/client'
import App from './App.jsx'
import { ErrorBoundary } from './components/ErrorBoundary.jsx'
import { initTheme } from './lib/themes'
import { initUiFont } from './lib/fonts'
import { initSettingsCache } from './lib/settingsCache'
import { initMacTitlebar } from './lib/macTitlebar'
import { loadPreferences } from './lib/preferences'
import { applyTextScale } from './lib/textScale'
import './style.css'

async function boot() {
  initTheme()
  initMacTitlebar()
  await initSettingsCache()
  await initUiFont()
  applyTextScale(loadPreferences().textScale)
  ReactDOM.createRoot(document.getElementById('root')).render(
    <React.StrictMode>
      <ErrorBoundary>
        <App />
      </ErrorBoundary>
    </React.StrictMode>,
  )
}

boot()
