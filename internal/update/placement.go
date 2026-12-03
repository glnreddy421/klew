package update

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// A Klew opened straight from Downloads or a disk image runs from a temporary
// copy macOS makes (App Translocation), cannot update itself, and leaves one
// more copy behind with every manual update ("Klew 2.app", "Klew 3.app"…).
// Placement spots that and says what moving it to Applications would do;
// MoveToApplications does it.

// Placement actions.
const (
	// PlaceMove: copy this app into Applications, replacing an older copy.
	PlaceMove = "move"
	// PlaceOpenInstalled: Applications already has this version or newer.
	PlaceOpenInstalled = "open-installed"
	// PlaceBrew: Homebrew manages the copy in Applications; upgrade it there.
	PlaceBrew = "brew"
	// PlaceManual: Klew cannot do it; Note says why.
	PlaceManual = "manual"
)

// BrewCaskUpgrade upgrades the Klew app that Homebrew installed.
const BrewCaskUpgrade = "brew upgrade --cask klew"

// Placement describes where this copy of Klew runs from.
type Placement struct {
	// Misplaced is true when Klew runs from Downloads, a disk image or a
	// temporary location; everything else is left alone.
	Misplaced bool `json:"misplaced"`
	// Where names that place for people: "Downloads", "a disk image", …
	Where string `json:"where,omitempty"`
	// Source is the app bundle this process runs from.
	Source string `json:"source,omitempty"`
	// Original is the copy on disk, e.g. ~/Downloads/Klew 2.app; when macOS
	// runs a temporary copy, the one it was made from. Empty when unknown.
	Original string `json:"original,omitempty"`
	// Target is where Klew belongs: /Applications/Klew.app.
	Target           string `json:"target,omitempty"`
	Version          string `json:"version,omitempty"`
	InstalledVersion string `json:"installedVersion,omitempty"`
	Action           string `json:"action,omitempty"`
	BrewCommand      string `json:"brewCommand,omitempty"`
	Note             string `json:"note,omitempty"`
}

// installedApp is what Applications holds.
type installedApp struct {
	exists   bool
	version  string
	homebrew bool
	running  bool
	writable bool
}

// Hooks for tests.
var (
	applicationsDir   = "/Applications"
	homeDir           = os.UserHomeDir
	caskroomDirs      = []string{"/opt/homebrew/Caskroom/klew", "/usr/local/Caskroom/klew"}
	appRunningAt      = processRunningAt
	clearQuarantine   = xattrClearQuarantine
	copyBundle        = dittoCopy
	inspectInstalled  = inspectApplications
	currentBundlePath = runningBundlePath
)

// CheckPlacement reports where this copy of Klew (version) runs from.
// original maps a translocated bundle to its copy on disk ("" when unknown).
func CheckPlacement(version string, original func(string) string) Placement {
	app, err := currentBundlePath()
	if err != nil {
		return Placement{}
	}
	orig := ""
	switch {
	case !strings.Contains(app, "/AppTranslocation/"):
		orig = app
	case original != nil:
		orig = original(app)
	}
	target := filepath.Join(applicationsDir, appBundleName)
	return decidePlacement(app, orig, normalizeTag(version), target, inspectInstalled(target))
}

// decidePlacement is CheckPlacement without the filesystem.
func decidePlacement(app, original, version, target string, in installedApp) Placement {
	where := misplacedWhere(app, original)
	if where == "" {
		return Placement{}
	}
	p := Placement{
		Misplaced: true, Where: where, Source: app, Original: original,
		Target: target, Version: version, InstalledVersion: in.version,
	}
	switch {
	case in.exists && in.homebrew && Compare(in.version, version) >= 0:
		p.Action = PlaceOpenInstalled
	case in.exists && in.homebrew:
		p.Action = PlaceBrew
		p.BrewCommand = BrewCaskUpgrade
	case in.exists && Compare(in.version, version) >= 0:
		p.Action = PlaceOpenInstalled
	case in.exists && in.running:
		p.Action = PlaceManual
		p.Note = "an older Klew in Applications is open; quit it, then try again"
	case !in.writable:
		p.Action = PlaceManual
		p.Note = "Klew cannot write to " + filepath.Dir(target) + "; drag Klew into Applications yourself"
	default:
		p.Action = PlaceMove
	}
	return p
}

// misplacedWhere names the place Klew should not run from, or "".
func misplacedWhere(app, original string) string {
	at := app
	if original != "" {
		at = original
	}
	if home, err := homeDir(); err == nil && home != "" {
		if inDir(at, filepath.Join(home, "Downloads")) {
			return "Downloads"
		}
		if inDir(at, filepath.Join(home, "Desktop")) {
			return "the Desktop"
		}
	}
	switch {
	case strings.HasPrefix(at, "/Volumes/"):
		return "a disk image"
	case strings.Contains(at, "/AppTranslocation/"):
		return "a temporary location"
	}
	return ""
}

func inDir(p, dir string) bool {
	rel, err := filepath.Rel(dir, p)
	return err == nil && rel != "." && !strings.HasPrefix(rel, "..")
}

func inspectApplications(target string) installedApp {
	in := installedApp{writable: checkWritable(filepath.Dir(target)) == nil}
	fi, err := os.Stat(target)
	if err != nil || !fi.IsDir() {
		return in
	}
	in.exists = true
	in.version, _ = bundleVersionOf(target)
	in.running = appRunningAt(target)
	for _, d := range caskroomDirs {
		if fi, err := os.Stat(d); err == nil && fi.IsDir() {
			in.homebrew = true
		}
	}
	return in
}

// MoveToApplications copies the running app into Applications, in place of
// an older copy, and returns the new app's path. trash moves a file to the
// Trash. The new copy is checked (valid signature, and the same Apple team
// as the copy it replaces) before anything is replaced.
func MoveToApplications(p Placement, trash func(string) error) (string, error) {
	if p.Action != PlaceMove {
		return "", errors.New("this copy does not need to move")
	}
	if err := verifySignature(p.Source); err != nil {
		return "", fmt.Errorf("this copy of Klew is not validly signed: %w", err)
	}
	if _, err := os.Stat(p.Target); err == nil {
		want, err := teamIDOf(p.Target)
		if err != nil {
			return "", fmt.Errorf("cannot read the signature of %s: %w", p.Target, err)
		}
		got, err := teamIDOf(p.Source)
		if err != nil || got != want {
			return "", fmt.Errorf("this copy is not signed by the same team as %s", p.Target)
		}
	}
	tmp := filepath.Join(filepath.Dir(p.Target), fmt.Sprintf(".Klew-move-%d.app", os.Getpid()))
	_ = os.RemoveAll(tmp)
	fail := func(err error) (string, error) {
		_ = os.RemoveAll(tmp)
		return "", err
	}
	if err := copyBundle(p.Source, tmp); err != nil {
		return fail(fmt.Errorf("copy Klew to %s: %w", filepath.Dir(p.Target), err))
	}
	// The running copy already passed Gatekeeper; without this the copy
	// would be quarantined and run from a temporary location again.
	if err := clearQuarantine(tmp); err != nil {
		return fail(fmt.Errorf("clear the download flag: %w", err))
	}
	if err := verifySignature(tmp); err != nil {
		return fail(fmt.Errorf("the copy's signature is not valid: %w", err))
	}
	if _, err := os.Stat(p.Target); err == nil {
		if err := trash(p.Target); err != nil {
			return fail(fmt.Errorf("move the older Klew to the Trash: %w", err))
		}
	}
	if err := os.Rename(tmp, p.Target); err != nil {
		return fail(fmt.Errorf("put Klew in %s (the older copy is in the Trash): %w", filepath.Dir(p.Target), err))
	}
	return p.Target, nil
}

func runningBundlePath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	app := filepath.Dir(filepath.Dir(filepath.Dir(exe)))
	if filepath.Base(filepath.Dir(exe)) != "MacOS" || !strings.HasSuffix(app, ".app") {
		return "", errors.New("not running from an app bundle")
	}
	return app, nil
}

func processRunningAt(app string) bool {
	return exec.Command("pgrep", "-f", "^"+filepath.Join(app, "Contents", "MacOS")+"/").Run() == nil
}

func xattrClearQuarantine(app string) error {
	out, err := exec.Command("xattr", "-dr", "com.apple.quarantine", app).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s", strings.TrimSpace(string(out)))
	}
	return nil
}

func dittoCopy(src, dest string) error {
	out, err := exec.Command("ditto", src, dest).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s", strings.TrimSpace(string(out)))
	}
	return nil
}
