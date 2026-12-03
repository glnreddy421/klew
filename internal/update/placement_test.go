package update

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func withHome(t *testing.T, home string) {
	t.Helper()
	old := homeDir
	homeDir = func() (string, error) { return home, nil }
	t.Cleanup(func() { homeDir = old })
}

func TestDecidePlacement(t *testing.T) {
	withHome(t, "/Users/me")
	const target = "/Applications/Klew.app"
	transl := "/private/var/folders/x/T/AppTranslocation/ABC/d/Klew 2.app"
	cases := []struct {
		name, app, original string
		in                  installedApp
		wantWhere, wantAct  string
	}{
		{"in Applications", "/Applications/Klew.app", "/Applications/Klew.app", installedApp{exists: true, version: "2.2.0", writable: true}, "", ""},
		{"dev build", "/Users/me/src/klew/build/bin/Klew.app", "/Users/me/src/klew/build/bin/Klew.app", installedApp{writable: true}, "", ""},
		{"Downloads, nothing installed", transl, "/Users/me/Downloads/Klew 2.app", installedApp{writable: true}, "Downloads", PlaceMove},
		{"Downloads, older installed", transl, "/Users/me/Downloads/Klew 2.app", installedApp{exists: true, version: "2.1.0", writable: true}, "Downloads", PlaceMove},
		{"Downloads, same installed", transl, "/Users/me/Downloads/Klew 2.app", installedApp{exists: true, version: "2.2.0", writable: true}, "Downloads", PlaceOpenInstalled},
		{"Downloads, older Homebrew", transl, "/Users/me/Downloads/Klew 2.app", installedApp{exists: true, version: "2.0.0", homebrew: true, writable: true}, "Downloads", PlaceBrew},
		{"Downloads, newer Homebrew", transl, "/Users/me/Downloads/Klew 2.app", installedApp{exists: true, version: "2.3.0", homebrew: true, writable: true}, "Downloads", PlaceOpenInstalled},
		{"older copy open", transl, "/Users/me/Downloads/Klew.app", installedApp{exists: true, version: "2.1.0", running: true, writable: true}, "Downloads", PlaceManual},
		{"Applications not writable", transl, "/Users/me/Downloads/Klew.app", installedApp{}, "Downloads", PlaceManual},
		{"disk image", "/Volumes/Klew/Klew.app", "/Volumes/Klew/Klew.app", installedApp{writable: true}, "a disk image", PlaceMove},
		{"original unknown", transl, "", installedApp{writable: true}, "a temporary location", PlaceMove},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := decidePlacement(tc.app, tc.original, "2.2.0", target, tc.in)
			if p.Misplaced != (tc.wantWhere != "") || p.Where != tc.wantWhere || p.Action != tc.wantAct {
				t.Fatalf("got misplaced=%v where=%q action=%q, want where=%q action=%q", p.Misplaced, p.Where, p.Action, tc.wantWhere, tc.wantAct)
			}
			if tc.wantAct == PlaceBrew && p.BrewCommand != BrewCaskUpgrade {
				t.Fatalf("brew command %q", p.BrewCommand)
			}
			if tc.wantAct == PlaceManual && p.Note == "" {
				t.Fatal("manual placement needs a note")
			}
		})
	}
}

// fakeMove stubs the macOS tools MoveToApplications uses.
func fakeMove(t *testing.T, teams map[string]string) *[]string {
	t.Helper()
	var calls []string
	oldVerify, oldTeam, oldCopy, oldClear := verifySignature, teamIDOf, copyBundle, clearQuarantine
	verifySignature = func(app string) error { calls = append(calls, "verify "+filepath.Base(app)); return nil }
	teamIDOf = func(app string) (string, error) {
		for dir, team := range teams {
			if filepath.Dir(app) == dir || app == dir {
				return team, nil
			}
		}
		return "", errors.New("unsigned")
	}
	copyBundle = func(src, dest string) error {
		calls = append(calls, "copy")
		return os.MkdirAll(filepath.Join(dest, "Contents"), 0o755)
	}
	clearQuarantine = func(app string) error { calls = append(calls, "clear"); return nil }
	t.Cleanup(func() { verifySignature, teamIDOf, copyBundle, clearQuarantine = oldVerify, oldTeam, oldCopy, oldClear })
	return &calls
}

func TestMoveToApplicationsReplacesOlderCopy(t *testing.T) {
	apps := t.TempDir()
	src := filepath.Join(t.TempDir(), "Klew 2.app")
	target := filepath.Join(apps, "Klew.app")
	for _, d := range []string{src, target} {
		if err := os.MkdirAll(filepath.Join(d, "Contents"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(target, "old"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	calls := fakeMove(t, map[string]string{filepath.Dir(src): "TEAM", apps: "TEAM"})
	var trashed []string
	trash := func(p string) error { trashed = append(trashed, p); return os.RemoveAll(p) }

	got, err := MoveToApplications(Placement{Action: PlaceMove, Source: src, Target: target}, trash)
	if err != nil {
		t.Fatal(err)
	}
	if got != target {
		t.Fatalf("got %q", got)
	}
	if len(trashed) != 1 || trashed[0] != target {
		t.Fatalf("trashed %v, want the old copy", trashed)
	}
	if _, err := os.Stat(filepath.Join(target, "old")); !os.IsNotExist(err) {
		t.Fatal("old copy still in place")
	}
	if left, _ := filepath.Glob(filepath.Join(apps, ".Klew-move-*")); len(left) != 0 {
		t.Fatalf("temporary copy left behind: %v", left)
	}
	want := []string{"verify Klew 2.app", "copy", "clear"}
	for i, w := range want {
		if (*calls)[i] != w {
			t.Fatalf("calls %v, want %v first", *calls, want)
		}
	}
}

func TestMoveToApplicationsRefusesAnotherTeam(t *testing.T) {
	apps := t.TempDir()
	src := filepath.Join(t.TempDir(), "Klew.app")
	target := filepath.Join(apps, "Klew.app")
	for _, d := range []string{src, target} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	fakeMove(t, map[string]string{filepath.Dir(src): "OTHER", apps: "TEAM"})
	trash := func(string) error { t.Fatal("nothing may be trashed"); return nil }
	if _, err := MoveToApplications(Placement{Action: PlaceMove, Source: src, Target: target}, trash); err == nil {
		t.Fatal("expected a team mismatch error")
	}
}

func TestMoveToApplicationsOnlyMoves(t *testing.T) {
	if _, err := MoveToApplications(Placement{Action: PlaceOpenInstalled}, nil); err == nil {
		t.Fatal("expected an error for a placement that is not a move")
	}
}
