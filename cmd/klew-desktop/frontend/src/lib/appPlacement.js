/**
 * Copy for the "Klew is running from Downloads" banner. placement is the
 * result of CheckPlacement; returns null when there is nothing to say.
 */
export function placementCopy(placement) {
  if (!placement?.misplaced) return null
  const where = placement.where || 'a temporary location'
  const installed = placement.installedVersion ? `v${placement.installedVersion}` : ''
  switch (placement.action) {
    case 'move':
      return {
        title: `Klew is running from ${where}`,
        message: installed
          ? `Move it to Applications, replacing ${installed} there (it goes to the Trash), so you keep one copy and Klew can update itself.`
          : 'Move it to Applications so you keep one copy and Klew can update itself.',
        button: 'Move to Applications',
      }
    case 'open-installed':
      return {
        title: `Klew ${installed} is already in Applications`,
        message: `This copy runs from ${where}. Open the one in Applications instead; you can delete this copy.`,
        button: 'Open Klew in Applications',
      }
    case 'brew':
      return {
        title: `Klew is running from ${where}`,
        message: `Homebrew manages Klew in Applications${installed ? ` (${installed})` : ''}. Update it with Homebrew, then open Klew from Applications and delete this copy.`,
        button: 'Copy brew upgrade',
      }
    default:
      return {
        title: `Klew is running from ${where}`,
        message: placement.note
          ? `Klew can't move itself: ${placement.note}.`
          : 'Drag Klew into Applications so you keep one copy and Klew can update itself.',
        button: '',
      }
  }
}
