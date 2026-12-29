package engine

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/glnreddy421/klew/v2/internal/model"
)

// sandboxCause is one way a pod's network fails to be set up before any
// container starts, recognised by the text network plugins put in the
// kubelet's FailedCreatePodSandBox event.
type sandboxCause struct {
	state string
	re    *regexp.Regexp
	hint  string
}

// sandboxCauses are tried in order; the first match wins.
var sandboxCauses = []sandboxCause{
	{"NoPodIPs", regexp.MustCompile(`(?i)failed to assign an IP address to container|no IP addresses available|no more free IP|assigned 0 out of \d+ requested IP|no more IPs available|range is full|insufficient.* IP addresses`),
		"there is no free pod IP to give it: the node's or subnet's pod IP range is used up, or IPs of deleted pods were never released"},
	{"RuntimeClassNotConfigured", regexp.MustCompile(`(?i)no runtime for ".*" is configured|runtime handler ".*" not found|unknown runtime handler`),
		"the pod's runtimeClassName names a runtime this node's container runtime does not have"},
	{"SandboxImagePull", regexp.MustCompile(`(?i)failed to (get|pull) sandbox image`),
		"the node cannot pull the pause image every pod needs; check its registry access"},
	{"NetworkPluginNotReady", regexp.MustCompile(`(?i)cni plugin not initialized|network ?plugin is not ready|no networks found in|failed to find plugin|failed to load cni|cilium-agent|cilium\.sock|cilium API|is the agent running|calico/nodename|flannel/subnet\.env|127\.0\.0\.1:50051`),
		"the network plugin (CNI) is not running or not installed on that node; check its DaemonSet's pod there"},
	{"NetworkPluginUnauthorized", regexp.MustCompile(`(?i)(cni|network|clusterinformation).*unauthorized|unauthorized.*(cni|network)`),
		"the network plugin's credentials for the API server were rejected; restarting its pod on that node usually renews them"},
	{"NetworkSetupFailed", regexp.MustCompile(`(?i)failed to set ?up network for sandbox|failed to setup pod network|\bcni\b`),
		"the network plugin (CNI) returned an error while connecting the pod; check its pod's logs on that node"},
}

// sandboxPrefixRe strips the wrapping every sandbox error carries, which has
// a new sandbox ID on each retry.
var sandboxPrefixRe = regexp.MustCompile(`^Failed to create pod sandbox: (?:rpc error: code = \w+ desc = )?(?:failed to set ?up network for sandbox "[0-9a-f]+": )?`)

const podSandboxRule = "pod-sandbox"

// sandboxRule adds a signal for each cause seen, so the verdict can lead with
// it. Only pods that are still stuck count: the event alone also marks a
// retry that worked.
func sandboxRule(b model.EvidenceBundle) RuleResult {
	findings := sandboxFindings(b)
	return RuleResult{Findings: findings, Signals: sandboxSignals(findings)}
}

// sandboxSignals makes one signal per cause from the findings of sandboxRule,
// skipping those of other rules.
func sandboxSignals(findings []model.Finding) []model.Signal {
	var out []model.Signal
	seen := map[string]int{}
	for _, f := range findings {
		if f.Rule != podSandboxRule {
			continue
		}
		if i, ok := seen[f.State]; ok {
			out[i].Count++
			continue
		}
		seen[f.State] = len(out)
		out = append(out, model.Signal{
			ID: "pod_sandbox:" + f.State, Label: f.State, Severity: f.Severity, Strength: "strong", Source: "EVENT",
			Count: 1, Score: 90, Confidence: 0.9, Evidence: "Pod/" + f.Object.Name + ": " + f.Facts[0], ObjectRef: f.Object,
		})
	}
	return out
}

// leadWithSandboxCause names the cause when a sandbox failure leads the
// verdict: the raw event only says that creating the sandbox failed. It uses
// the finding itself, as the problem it was grouped into may be named after
// another failure of the same workload.
func leadWithSandboxCause(corr *Correlation, b model.EvidenceBundle, findings []model.Finding) {
	raw := corr.LeadingSignal == "FailedCreatePodSandBox" || corr.LeadingSignal == "ContainerCreating"
	for _, f := range findings {
		if f.Rule != podSandboxRule || !raw && f.State != corr.LeadingSignal {
			continue
		}
		corr.LeadingSignal = f.State
		corr.HypothesisLabel = fmt.Sprintf("%s on %s", f.State, newOwnerIndex(b).of(f.Object))
		corr.Reasons = append([]string(nil), f.Facts[:min(2, len(f.Facts))]...)
		return
	}
}

// sandboxFindings reports pods that never started because the node could not
// create their sandbox, mostly network failures: what went wrong, and whether
// one node or several are affected.
func sandboxFindings(b model.EvidenceBundle) []model.Finding {
	events := eventsByPod(b)
	type failed struct {
		pod   model.PodSummary
		cause sandboxCause
		msg   string
	}
	var pods []failed
	nodes := map[string]map[string]bool{} // cause → nodes with a pod failing that way
	for _, p := range b.Pods {
		if p.DeleteBy != "" || !waitingToStart(p) {
			continue
		}
		msg := newestReasonMessage(eventsSince(events[p.Name], p.CreatedAt), "FailedCreatePodSandBox")
		if msg == "" {
			continue
		}
		cause := sandboxCause{state: "SandboxFailed"}
		for _, c := range sandboxCauses {
			if c.re.MatchString(msg) {
				cause = c
				break
			}
		}
		pods = append(pods, failed{p, cause, msg})
		if p.Node != "" {
			if nodes[cause.state] == nil {
				nodes[cause.state] = map[string]bool{}
			}
			nodes[cause.state][p.Node] = true
		}
	}

	nodeReady := map[string]bool{}
	for _, n := range b.Nodes {
		nodeReady[n.Name] = n.Ready
	}
	out := make([]model.Finding, 0, len(pods))
	for _, f := range pods {
		var facts []string
		if f.cause.hint != "" {
			facts = append(facts, f.cause.hint)
		}
		facts = append(facts, "the node reports: "+strings.TrimSpace(sandboxPrefixRe.ReplaceAllString(f.msg, "")))
		if fact := sandboxSpread(b, f.pod.Node, nodes[f.cause.state]); fact != "" {
			facts = append(facts, fact)
		}
		if ready, known := nodeReady[f.pod.Node]; known && !ready {
			facts = append(facts, fmt.Sprintf("node %s is NotReady", f.pod.Node))
		}
		out = append(out, model.Finding{
			Object: model.ObjectRef{Kind: "Pod", Name: f.pod.Name, Namespace: f.pod.Namespace},
			Rule:   podSandboxRule, Severity: model.SeverityCritical, State: f.cause.state, Facts: facts,
		})
	}
	return out
}

// eventsSince drops events from before created: a StatefulSet's pod keeps its
// name when it is replaced, and the old pod's events with it.
func eventsSince(events []model.EventRecord, created model.Timestamp) []model.EventRecord {
	if created.IsZero() {
		return events
	}
	var out []model.EventRecord
	for _, e := range events {
		if t := eventTime(e); t.IsZero() || !t.Before(created) {
			out = append(out, e)
		}
	}
	return out
}

// waitingToStart reports whether p has a node but none of its containers has
// ever run: an earlier sandbox failure no longer matters once one has.
func waitingToStart(p model.PodSummary) bool {
	if p.Phase != "Pending" || len(p.Containers) == 0 {
		return false
	}
	for _, c := range p.Containers {
		if c.State == "running" || c.State == "terminated" || c.LastReason != "" {
			return false
		}
		if c.Reason != "" && c.Reason != "ContainerCreating" && c.Reason != "PodInitializing" {
			return false
		}
	}
	return true
}

// sandboxSpread says whether the failure is confined to one node, which
// points at that node, or seen on several, which points at the cluster.
func sandboxSpread(b model.EvidenceBundle, node string, affected map[string]bool) string {
	if len(affected) > 1 {
		names := make([]string, 0, len(affected))
		for n := range affected {
			names = append(names, n)
		}
		sort.Strings(names)
		return fmt.Sprintf("pods fail this way on %d nodes (%s), so the cause is likely cluster-wide", len(names), listNames(names, 4))
	}
	if node == "" {
		return ""
	}
	for _, p := range b.Pods {
		if p.Ready && p.Node != "" && p.Node != node {
			return fmt.Sprintf("only node %s shows this; pods of this namespace run on other nodes", node)
		}
	}
	return "it was placed on node " + node
}
