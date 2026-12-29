package engine

import (
	"testing"

	"github.com/glnreddy421/klew/v2/internal/model"
)

func startingPod(name, node string) model.PodSummary {
	return model.PodSummary{Name: name, Namespace: "ns", Node: node, Phase: "Pending",
		Containers: []model.ContainerStatus{{Name: "app", State: "waiting", Reason: "ContainerCreating"}}}
}

func TestSandboxCauses(t *testing.T) {
	const wrap = `Failed to create pod sandbox: rpc error: code = Unknown desc = `
	const net = wrap + `failed to setup network for sandbox "0a1b2c": `
	for msg, want := range map[string]string{
		net + `plugin type="aws-cni" name="aws-cni" failed (add): add cmd: failed to assign an IP address to container`:                                      "NoPodIPs",
		net + `plugin type="bridge" failed (add): failed to allocate for range 0: no IP addresses available in range set: 10.244.1.1-10.244.1.254`:           "NoPodIPs",
		net + `plugin type="flannel" failed (add): loadFlannelSubnetEnv failed: open /run/flannel/subnet.env: no such file or directory`:                     "NetworkPluginNotReady",
		net + `plugin type="cilium-cni" failed (add): unable to connect to Cilium agent: dial unix /var/run/cilium/cilium.sock: connect: connection refused`: "NetworkPluginNotReady",
		net + `plugin type="calico" failed (add): error getting ClusterInformation: connection is unauthorized: Unauthorized`:                                "NetworkPluginUnauthorized",
		net + `plugin type="weave-net" failed (add): something new`:                                                                                          "NetworkSetupFailed",
		wrap + `failed to get sandbox image "registry.k8s.io/pause:3.10": failed to pull image`:                                                              "SandboxImagePull",
		wrap + `no runtime for "gvisor" is configured`:                                                                                                       "RuntimeClassNotConfigured",
		wrap + `failed to create containerd task: disk quota exceeded`:                                                                                       "SandboxFailed",
	} {
		b := model.EvidenceBundle{Namespace: "ns", Pods: []model.PodSummary{startingPod("web-1", "node-3")},
			Events: []model.EventRecord{podEvent("web-1", "FailedCreatePodSandBox", msg)}}
		got := findingsOf(b, "pod-sandbox")
		if len(got) != 1 || got[0].State != want || got[0].Severity != model.SeverityCritical {
			t.Errorf("%s\n got %+v, want %s", msg, got, want)
			continue
		}
		if hasFact(got[0], "rpc error") || hasFact(got[0], "0a1b2c") {
			t.Errorf("wrapping kept: %q", got[0].Facts)
		}
	}
}

func TestSandboxSpread(t *testing.T) {
	const msg = `Failed to create pod sandbox: cni plugin not initialized`
	ok := model.PodSummary{Name: "ok", Namespace: "ns", Node: "node-1", Phase: "Running", Ready: true}
	b := model.EvidenceBundle{Namespace: "ns",
		Pods:   []model.PodSummary{ok, startingPod("web-1", "node-3")},
		Events: []model.EventRecord{podEvent("web-1", "FailedCreatePodSandBox", msg), podEvent("web-2", "FailedCreatePodSandBox", msg)}}
	if got := sandboxFindings(b); len(got) != 1 || !hasFact(got[0], "only node node-3 shows this") {
		t.Errorf("one node: %+v", got)
	}
	b.Pods = append(b.Pods, startingPod("web-2", "node-4"))
	if got := sandboxFindings(b); len(got) != 2 || !hasFact(got[0], "on 2 nodes (node-3, node-4)") {
		t.Errorf("two nodes: %+v", got)
	}
}

func TestSandboxIgnoresPodsThatStarted(t *testing.T) {
	p := startingPod("web-1", "node-3")
	p.Containers[0].State, p.Containers[0].Reason = "running", ""
	q := startingPod("web-2", "node-3")
	q.DeleteBy = "2026-01-01T00:00:00Z"
	b := model.EvidenceBundle{Namespace: "ns", Pods: []model.PodSummary{p, q}, Events: []model.EventRecord{
		podEvent("web-1", "FailedCreatePodSandBox", "cni"), podEvent("web-2", "FailedCreatePodSandBox", "cni")}}
	if got := sandboxFindings(b); len(got) != 0 {
		t.Errorf("findings = %+v", got)
	}
}

// The cause leads the live verdict, even when another pod of the same
// workload gives the grouped problem a different name.
func TestSandboxCauseLeadsLive(t *testing.T) {
	stuck, pull := startingPod("web-1", "node-3"), startingPod("web-0", "node-3")
	pull.Containers[0].Reason = "ErrImageNeverPull"
	owner := []model.ObjectRef{{Kind: "StatefulSet", Name: "web"}}
	stuck.OwnerRefs, pull.OwnerRefs = owner, owner
	b := model.EvidenceBundle{Namespace: "ns", CollectedAt: "2026-01-01T01:00:00Z", Pods: []model.PodSummary{pull, stuck},
		Events: []model.EventRecord{podEvent("web-1", "FailedCreatePodSandBox", `Failed to create pod sandbox: no IP addresses available in range set`)}}
	st := BootstrapState(b, model.NamespaceScope{}, "", model.ModeLive)
	r := NewStore(st)
	r.ApplySnapshot(b, model.WorkloadGraph{}, nil, model.Verdict{})
	v := r.State().Verdict
	if v.Status != model.VerdictCritical || v.LeadingSignal != "NoPodIPs" || v.LikelyTrigger != "NoPodIPs on StatefulSet/web" {
		t.Errorf("verdict = %+v", v)
	}
}

func TestSandboxCauseOnlyReplacesItsOwnSignal(t *testing.T) {
	findings := []model.Finding{{Rule: podSandboxRule, Object: model.ObjectRef{Kind: "Pod", Name: "api"}, State: "NoPodIPs", Facts: []string{"why"}}}
	corr := Correlation{LeadingSignal: "OOMKilled"}
	leadWithSandboxCause(&corr, model.EvidenceBundle{}, findings)
	if corr.LeadingSignal != "OOMKilled" {
		t.Errorf("replaced a specific signal: %+v", corr)
	}
}

func TestSandboxIgnoresEventsOfAnEarlierPod(t *testing.T) {
	p := startingPod("db-0", "node-3")
	p.CreatedAt = "2026-01-01T00:10:00Z"
	e := podEvent("db-0", "FailedCreatePodSandBox", "cni plugin not initialized")
	e.LastSeen = "2026-01-01T00:05:00Z"
	b := model.EvidenceBundle{Namespace: "ns", Pods: []model.PodSummary{p}, Events: []model.EventRecord{e}}
	if got := sandboxFindings(b); len(got) != 0 {
		t.Errorf("old event used: %+v", got)
	}
	b.Events[0].LastSeen = "2026-01-01T00:11:00Z"
	if got := sandboxFindings(b); len(got) != 1 {
		t.Errorf("current event dropped: %+v", got)
	}
}

// Signals of different causes need their own IDs: the overview shows one per ID.
func TestSandboxSignalsAreDistinct(t *testing.T) {
	got := sandboxSignals([]model.Finding{
		{Rule: podSandboxRule, State: "NoPodIPs", Facts: []string{"a"}},
		{Rule: podSandboxRule, State: "SandboxImagePull", Facts: []string{"b"}},
		{Rule: podSandboxRule, State: "NoPodIPs", Facts: []string{"c"}},
	})
	if len(got) != 2 || got[0].ID == got[1].ID || got[0].Count != 2 {
		t.Errorf("signals = %+v", got)
	}
}
