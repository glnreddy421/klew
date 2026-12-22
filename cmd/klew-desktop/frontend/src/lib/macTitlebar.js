/**
 * macOS window chrome. The native title bar is hidden (see main.go), so the top bar holds the window buttons and drags the window.
 *
 * - html.mac-inset-titlebar: leaves room for the window buttons (style.css).
 * - html.is-window-fullscreen: in full screen the buttons are gone, so is the room.
 * - Double-clicking a drag area zooms the window, like a native title bar.
 */
import { Environment, WindowIsFullscreen, WindowToggleMaximise } from '../../wailsjs/runtime/runtime'

const DRAG_PROPERTY = '--wails-draggable'

export function isDragArea(el) {
  if (!el || typeof window === 'undefined') return false
  return window.getComputedStyle(el).getPropertyValue(DRAG_PROPERTY).trim() === 'drag'
}

export async function initMacTitlebar() {
  let env
  try {
    env = await Environment()
  } catch {
    return // not running inside the desktop app
  }
  if (env?.platform !== 'darwin') return
  const root = document.documentElement
  root.classList.add('mac-inset-titlebar')

  const syncFullscreen = () => {
    WindowIsFullscreen()
      .then((full) => root.classList.toggle('is-window-fullscreen', Boolean(full)))
      .catch(() => {})
  }
  syncFullscreen()
  window.addEventListener('resize', syncFullscreen)

  window.addEventListener('dblclick', (e) => {
    if (isDragArea(e.target)) WindowToggleMaximise()
  })
}
