package cli

import (
	"flag"
	"fmt"
	"io"

	"github.com/glnreddy421/klew/v2/internal/upgrade"
)

// UpgradeCheck runs "klew upgrade-check": what would break when the cluster
// moves to a newer Kubernetes version.
func UpgradeCheck(args []string, stdout, stderr io.Writer) int {
	var c clusterFlags
	var target string
	fs := flag.NewFlagSet("klew upgrade-check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	c.register(fs)
	fs.StringVar(&target, "to", "", "Kubernetes version to upgrade to, e.g. 1.38 (default: the next minor version)")
	fs.Usage = func() { upgradeHelp(fs.Output(), fs) }
	rest, code := parseMixed(fs, args)
	switch {
	case code >= 0:
		return code
	case len(rest) > 0:
		return usageFail(stderr, "upgrade-check", "takes no arguments, got %q", rest[0])
	case c.output != "text" && c.output != "json":
		return usageFail(stderr, "upgrade-check", "-o must be text or json, not %q", c.output)
	}
	client, ctx, done, err := c.connect("")
	if err != nil {
		fmt.Fprintf(stderr, "klew upgrade-check: %v\n", err)
		return ExitError
	}
	defer done()
	r, err := upgrade.Check(ctx, client, target)
	if err != nil {
		fmt.Fprintf(stderr, "klew upgrade-check: %v\n", err)
		return ExitError
	}
	if c.output == "json" {
		if err := writeJSON(stdout, r); err != nil {
			fmt.Fprintf(stderr, "klew upgrade-check: %v\n", err)
			return ExitError
		}
	} else {
		writeUpgrade(stdout, r)
	}
	switch r.Worst() {
	case upgrade.Blocker:
		return ExitCritical
	case upgrade.Warning:
		return ExitWarning
	}
	return ExitHealthy
}

func writeUpgrade(w io.Writer, r upgrade.Report) {
	fmt.Fprintf(w, "%s: %s → %s\n", r.Context, r.Current, r.Target)
	blockers := 0
	for _, it := range r.Items {
		if it.Level == upgrade.Blocker {
			blockers++
		}
	}
	switch {
	case blockers > 0:
		fmt.Fprintf(w, "Fix before upgrading: %d. Also worth a look: %d\n", blockers, len(r.Items)-blockers)
	case len(r.Items) > 0:
		fmt.Fprintf(w, "Nothing Klew checked breaks. Worth a look: %d\n", len(r.Items))
	default:
		fmt.Fprintln(w, "Nothing Klew checked stands in the way")
	}
	for _, it := range r.Items {
		mark := "!"
		if it.Level == upgrade.Blocker {
			mark = "✗"
		}
		fmt.Fprintf(w, "\n%s %s\n", mark, it.Title)
		wrapped(w, it.Detail)
		for _, o := range it.Objects {
			fmt.Fprintf(w, "    %s\n", o)
		}
		if more := it.Total - len(it.Objects); more > 0 {
			fmt.Fprintf(w, "    and %d more\n", more)
		}
	}
	section := func(title string, lines []string) {
		if len(lines) == 0 {
			return
		}
		fmt.Fprintf(w, "\n%s\n", title)
		for _, l := range lines {
			wrapped(w, l)
		}
	}
	section("Not checked", r.NotChecked)
	section("Keep in mind", r.Notes)
}

func upgradeHelp(w io.Writer, fs *flag.FlagSet) {
	fmt.Fprint(w, `klew upgrade-check: what would break on a newer Kubernetes version?

Looks for API versions the new version no longer serves (still called by a
client, or used to write an object), nodes too old for the new control plane,
and PodDisruptionBudgets that make node drains wait. It only gets and lists.

Usage:
  klew upgrade-check [-to VERSION] [options]

Options:
`)
	fs.PrintDefaults()
	fmt.Fprint(w, `
Reading which deprecated APIs are still called needs access to the API
server's /metrics, which usually takes cluster-admin or a monitoring role.
What could not be read is listed under Not checked.

Exit status:
  0 nothing found · 1 error · 2 usage · 3 warnings · 4 something breaks

Examples:
  klew upgrade-check
  klew upgrade-check -to 1.38 -o json
`)
}
