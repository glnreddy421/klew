package cli

import (
	"flag"
	"fmt"
	"io"

	"github.com/glnreddy421/klew/v2/internal/reach"
)

// Reach runs "klew reach FROM TO[:PORT]": whether the cluster's Services and
// NetworkPolicies let one workload connect to another.
func Reach(args []string, stdout, stderr io.Writer) int {
	var c clusterFlags
	var req reach.Request
	fs := flag.NewFlagSet("klew reach", flag.ContinueOnError)
	fs.SetOutput(stderr)
	c.register(fs)
	fs.StringVar(&req.Namespace, "n", "", "namespace of FROM, and of TO unless it names its own (default: the context's namespace, else default)")
	fs.StringVar(&req.Namespace, "namespace", "", "same as -n")
	fs.StringVar(&req.Protocol, "protocol", "TCP", "TCP, UDP or SCTP")
	fs.Usage = func() { reachHelp(fs.Output(), fs) }
	rest, code := parseMixed(fs, args)
	switch {
	case code >= 0:
		return code
	case len(rest) != 2:
		return usageFail(stderr, "reach", "takes FROM and TO, got %d arguments", len(rest))
	case c.output != "text" && c.output != "json":
		return usageFail(stderr, "reach", "-o must be text or json, not %q", c.output)
	}
	req.From, req.To = rest[0], rest[1]

	client, ctx, done, err := c.connect(req.Namespace)
	if err != nil {
		fmt.Fprintf(stderr, "klew reach: %v\n", err)
		return ExitError
	}
	defer done()
	if req.Namespace == "" {
		req.Namespace = firstNonEmpty(client.ContextNamespace, client.Namespace, "default")
	}
	r, err := reach.Check(ctx, client, req)
	if err != nil {
		fmt.Fprintf(stderr, "klew reach: %v\n", err)
		return ExitError
	}
	if c.output == "json" {
		if err := writeJSON(stdout, r); err != nil {
			fmt.Fprintf(stderr, "klew reach: %v\n", err)
			return ExitError
		}
	} else {
		writeReach(stdout, r)
	}
	switch r.Verdict {
	case reach.Allowed:
		return ExitHealthy
	case reach.Blocked:
		return ExitCritical
	}
	return ExitWarning
}

var reachMarks = map[reach.Status]string{
	reach.OK: "✓", reach.StatusBlock: "✗", reach.StatusPartial: "✗", reach.Unknown: "?", reach.Note: "·",
}

var reachAnswers = map[reach.Verdict]string{
	reach.Allowed: "Yes: nothing Klew checked blocks it",
	reach.Blocked: "No: it is blocked",
	reach.Partial: "Only partly: some of the pods are blocked",
	reach.Unclear: "Unclear: nothing Klew can read decides it",
}

func writeReach(w io.Writer, r reach.Result) {
	port := ""
	if r.Port != "" {
		port = " on " + r.Port
	}
	fmt.Fprintf(w, "%s → %s%s\n%s\n\n", r.From, r.To, port, reachAnswers[r.Verdict])
	for _, s := range r.Steps {
		fmt.Fprintf(w, "%s %s\n", reachMarks[s.Status], s.Name)
		wrapped(w, s.Detail)
	}
	if len(r.Caveats) > 0 {
		fmt.Fprintln(w, "\nKeep in mind")
		for _, c := range r.Caveats {
			wrapped(w, c)
		}
	}
}

func reachHelp(w io.Writer, fs *flag.FlagSet) {
	fmt.Fprint(w, `klew reach: can one workload connect to another?

Follows the connection through the cluster's objects: the Service and its
port, its ready endpoints, and the NetworkPolicies on both sides, including
whether the source may use DNS. Names the object that blocks it. It only gets
and lists, and sends no traffic: it says what the rules allow, not what a
packet did.

Usage:
  klew reach [-n NAMESPACE] FROM TO[:PORT] [options]

FROM is a workload or pod: checkout, deploy/checkout or pod/checkout-7f9c.
TO is a Service, workload or pod: payments, payments:8080, svc/payments or,
in another namespace, payments.billing. PORT may be left out when there is
only one.

Options:
`)
	fs.PrintDefaults()
	fmt.Fprint(w, `
Exit status:
  0 allowed · 1 error · 2 usage · 3 partly blocked or unclear · 4 blocked

Examples:
  klew reach -n shop checkout payments
  klew reach -n shop deploy/checkout payments.billing:8080
  klew reach -n shop checkout payments -o json
`)
}
