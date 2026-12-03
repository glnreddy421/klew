package main

import (
	"os/exec"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/glnreddy421/klew/v2/internal/update"
	"github.com/glnreddy421/klew/v2/internal/version"
)

// CheckPlacement reports whether Klew runs from Downloads, a disk image or a
// temporary location, and what moving it to Applications would do.
func (a *App) CheckPlacement() update.Placement {
	return update.CheckPlacement(version.Version, originalAppPath)
}

// MoveToApplications puts this copy of Klew in Applications (an older copy
// there goes to the Trash), opens it, moves the copy it ran from to the Trash
// and quits. It returns a message, and keeps running, if it cannot.
func (a *App) MoveToApplications() string {
	p := a.CheckPlacement()
	if p.Action != update.PlaceMove {
		if p.Note != "" {
			return p.Note
		}
		return "Klew does not need to move."
	}
	target, err := update.MoveToApplications(p, moveToTrash)
	if err != nil {
		return err.Error()
	}
	return a.switchTo(target, p)
}

// OpenInstalledCopy opens the Klew already in Applications and quits this one.
func (a *App) OpenInstalledCopy() string {
	p := a.CheckPlacement()
	if !p.Misplaced || p.Target == "" {
		return "There is no other copy of Klew to open."
	}
	return a.switchTo(p.Target, update.Placement{})
}

// switchTo opens the app at target, trashes the copy this one ran from when
// p names it, and quits.
func (a *App) switchTo(target string, p update.Placement) string {
	if err := exec.Command("open", "-n", target).Run(); err != nil {
		return "Klew is in Applications but could not be opened: " + err.Error()
	}
	if p.Original != "" {
		// Best effort: macOS may ask for access to Downloads first.
		_ = moveToTrash(p.Original)
	}
	if a.ctx != nil {
		runtime.Quit(a.ctx)
	}
	return ""
}
