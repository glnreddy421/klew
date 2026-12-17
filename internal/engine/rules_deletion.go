package engine

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/glnreddy421/klew/v2/internal/kube"
	"github.com/glnreddy421/klew/v2/internal/model"
)

// stuckDeletionAfter is how long past its deletion an object may linger
// before it counts as stuck. Controllers usually finish within seconds; a
// few minutes leaves room for slow finalizers and large namespaces.
const stuckDeletionAfter = 5 * time.Minute

// Namespace deletion conditions, in the order they explain a stuck delete:
// failures first, then what is left.
var namespaceDeletionConditions = []struct{ condType, hint string }{
	{"NamespaceDeletionDiscoveryFailure", "an aggregated API (APIService) is unavailable, so the namespace controller cannot list everything it must delete; fix or remove that APIService"},
	{"NamespaceDeletionGroupVersionParsingFailure", ""},
	{"NamespaceDeletionContentFailure", ""},
	{"NamespaceContentRemaining", ""},
	{"NamespaceFinalizersRemaining", "these objects wait for their finalizers; the controllers that own them must be running to remove them"},
}

func deletionRules() []Rule {
	return []Rule{
		findingRule("namespace-terminating", namespaceTerminatingFindings),
		findingRule("stuck-deletion", stuckDeletionFindings),
	}
}

func bundleNow(b model.EvidenceBundle) time.Time {
	if t := b.CollectedAt.Time(); !t.IsZero() {
		return t
	}
	return time.Now()
}

func ago(d time.Duration) string {
	switch {
	case d >= 48*time.Hour:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	case d >= time.Hour:
		return fmt.Sprintf("%dh%dm", int(d.Hours()), int(d.Minutes())%60)
	default:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
}

// namespaceTerminatingFindings reports the investigated namespace when it has
// been Terminating for longer than stuckDeletionAfter, with the conditions
// that say what blocks it.
func namespaceTerminatingFindings(b model.EvidenceBundle) []model.Finding {
	now := bundleNow(b)
	var out []model.Finding
	for _, ns := range b.Resources[kube.NamespaceObject] {
		if nestedStr(ns, "status", "phase") != "Terminating" {
			continue
		}
		since := model.Timestamp(nestedStr(ns, "metadata", "deletionTimestamp")).Time()
		if since.IsZero() || now.Sub(since) < stuckDeletionAfter {
			continue
		}
		f := model.Finding{
			Object:   model.ObjectRef{Kind: "Namespace", Name: objName(ns)},
			Severity: model.SeverityHigh, State: "NamespaceStuckTerminating",
			Facts: []string{fmt.Sprintf("namespace %s has been Terminating for %s", objName(ns), ago(now.Sub(since)))},
		}
		explained := false
		for _, c := range namespaceDeletionConditions {
			status, reason, message, ok := statusCondition(ns, c.condType)
			if !ok || status != "True" {
				continue
			}
			explained = true
			fact := c.condType
			if message != "" {
				fact += ": " + message
			} else if reason != "" {
				fact += ": " + reason
			}
			f.Facts = append(f.Facts, fact)
			if c.hint != "" {
				f.Facts = append(f.Facts, c.hint)
			}
			if c.condType == "NamespaceDeletionDiscoveryFailure" {
				f.Severity = model.SeverityCritical
			}
		}
		if !explained {
			if fins := stringList(nested(ns, "spec", "finalizers")); len(fins) > 0 {
				f.Facts = append(f.Facts, "namespace finalizers remaining: "+strings.Join(fins, ", "))
			}
		}
		out = append(out, f)
	}
	return out
}

// stuckDeletionFindings reports objects in the namespace that were deleted
// but are still there: pods past their grace period, and any collected object
// (built-in or from a user collector) held by finalizers.
func stuckDeletionFindings(b model.EvidenceBundle) []model.Finding {
	now := bundleNow(b)
	var out []model.Finding
	nodeReady := map[string]bool{}
	for _, n := range b.Nodes {
		nodeReady[n.Name] = n.Ready
	}
	for _, p := range b.Pods {
		due := p.DeleteBy.Time()
		if due.IsZero() || now.Sub(due) < stuckDeletionAfter {
			continue
		}
		f := model.Finding{
			Object:   model.ObjectRef{Kind: "Pod", Name: p.Name, Namespace: p.Namespace},
			Severity: model.SeverityWarning, State: "PodStuckTerminating",
			Facts: []string{fmt.Sprintf("pod %s is still Terminating %s after its grace period ended", p.Name, ago(now.Sub(due)))},
		}
		if ready, known := nodeReady[p.Node]; known && !ready {
			f.Facts = append(f.Facts, fmt.Sprintf("node %s is NotReady, so its kubelet cannot confirm the containers stopped", p.Node))
		}
		f.Facts = append(f.Facts, finalizerFacts(b, "Pod", p.Name, p.Finalizers)...)
		out = append(out, f)
	}

	seen := map[string]bool{}
	keys := make([]string, 0, len(b.Resources))
	for k := range b.Resources {
		if k != kube.NamespaceObject {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		for _, o := range b.Resources[k] {
			ns := nestedStr(o, "metadata", "namespace")
			if ns != b.Namespace && k != "persistentvolumes" {
				continue // other namespaces and unrelated cluster-scoped objects
			}
			since := model.Timestamp(nestedStr(o, "metadata", "deletionTimestamp")).Time()
			if since.IsZero() || now.Sub(since) < stuckDeletionAfter {
				continue
			}
			ref := objRef(o, "")
			id := ref.Kind + "/" + ref.Namespace + "/" + ref.Name
			if ref.Kind == "" || seen[id] {
				continue
			}
			seen[id] = true
			fins := stringList(nested(o, "metadata", "finalizers"))
			f := model.Finding{
				Object: ref, Severity: model.SeverityWarning, State: "StuckDeleting",
				Facts: []string{fmt.Sprintf("%s %s was deleted %s ago and still exists", ref.Kind, ref.Name, ago(now.Sub(since)))},
			}
			f.Facts = append(f.Facts, finalizerFacts(b, ref.Kind, ref.Name, fins, o)...)
			out = append(out, f)
		}
	}
	return out
}

// finalizerFacts names the finalizers holding an object and, for the
// well-known ones, what they wait for.
func finalizerFacts(b model.EvidenceBundle, kind, name string, fins []string, obj ...map[string]any) []string {
	if len(fins) == 0 {
		return nil
	}
	out := []string{"finalizers: " + strings.Join(fins, ", ")}
	for _, fin := range fins {
		switch fin {
		case "kubernetes.io/pvc-protection":
			var users []string
			for _, p := range b.Pods {
				for _, c := range p.PVCRefs {
					if c == name {
						users = append(users, p.Name)
					}
				}
			}
			if len(users) > 0 {
				out = append(out, fmt.Sprintf("claim %s is still used by pod %s; it is removed once no pod uses it", name, listNames(users, 5)))
			} else {
				out = append(out, "pvc-protection holds the claim while a pod uses it")
			}
		case "kubernetes.io/pv-protection":
			if len(obj) > 0 {
				if claim := nestedStr(obj[0], "spec", "claimRef", "name"); claim != "" {
					out = append(out, fmt.Sprintf("volume is still bound to claim %s/%s", nestedStr(obj[0], "spec", "claimRef", "namespace"), claim))
				}
			}
		case "foregroundDeletion":
			out = append(out, kind+" waits for its dependents to be deleted first (foreground deletion)")
		case "orphan":
		default:
			out = append(out, fmt.Sprintf("finalizer %s is removed by the controller that added it; check that controller is running and can reach %s", fin, name))
		}
	}
	return out
}

func stringList(v any) []string {
	items, _ := v.([]any)
	out := make([]string, 0, len(items))
	for _, it := range items {
		if s, ok := it.(string); ok && s != "" {
			out = append(out, s)
		}
	}
	return out
}
