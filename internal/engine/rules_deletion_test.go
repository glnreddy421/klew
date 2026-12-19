package engine

import (
	"strings"
	"testing"
	"time"

	"github.com/glnreddy421/klew/v2/internal/kube"
	"github.com/glnreddy421/klew/v2/internal/model"
)

var deletionNow = time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)

func tsAgo(d time.Duration) string { return string(model.TimestampFrom(deletionNow.Add(-d))) }

func hasFact(f model.Finding, sub string) bool {
	for _, fact := range f.Facts {
		if strings.Contains(fact, sub) {
			return true
		}
	}
	return false
}

func terminatingNamespace(deleted time.Duration, conds ...any) obj {
	ns := obj{"kind": "Namespace", "metadata": obj{"name": "ns", "deletionTimestamp": tsAgo(deleted)}}
	with(ns, "status.phase", "Terminating")
	with(ns, "spec.finalizers", []any{"kubernetes"})
	if len(conds) > 0 {
		with(ns, "status.conditions", conds)
	}
	return ns
}

func TestNamespaceStuckTerminating(t *testing.T) {
	b := model.EvidenceBundle{CollectedAt: model.TimestampFrom(deletionNow), Namespace: "ns",
		Resources: map[string][]map[string]any{kube.NamespaceObject: {terminatingNamespace(3*time.Hour,
			cond("NamespaceDeletionDiscoveryFailure", "True", "DiscoveryFailed", "Discovery failed for some groups, 1 failing: unable to retrieve the complete list of server APIs: metrics.k8s.io/v1beta1: stale GroupVersion discovery"),
			cond("NamespaceContentRemaining", "True", "SomeResourcesRemain", "Some resources are remaining: certificates.cert-manager.io has 2 resource instances"),
			cond("NamespaceDeletionContentFailure", "False", "ContentDeleted", "All content successfully deleted"),
		)}}}
	got := namespaceTerminatingFindings(b)
	if len(got) != 1 {
		t.Fatalf("findings = %+v", got)
	}
	f := got[0]
	if f.Severity != model.SeverityCritical || f.State != "NamespaceStuckTerminating" || f.Object.Kind != "Namespace" {
		t.Fatalf("finding = %+v", f)
	}
	for _, want := range []string{"Terminating for 3h0m", "metrics.k8s.io/v1beta1", "APIService", "certificates.cert-manager.io has 2"} {
		if !hasFact(f, want) {
			t.Errorf("missing fact %q in %q", want, f.Facts)
		}
	}
	if hasFact(f, "All content successfully deleted") {
		t.Errorf("a False condition was reported: %q", f.Facts)
	}

	// Without conditions the remaining namespace finalizers are named.
	b.Resources[kube.NamespaceObject] = []map[string]any{terminatingNamespace(time.Hour)}
	if got := namespaceTerminatingFindings(b); len(got) != 1 || got[0].Severity != model.SeverityHigh || !hasFact(got[0], "finalizers remaining: kubernetes") {
		t.Fatalf("unexplained = %+v", got)
	}

	// A namespace deleted a moment ago, or an active one, is not stuck.
	b.Resources[kube.NamespaceObject] = []map[string]any{terminatingNamespace(time.Minute)}
	if got := namespaceTerminatingFindings(b); len(got) != 0 {
		t.Fatalf("fresh delete judged: %+v", got)
	}
	active := meta("Namespace", "ns")
	with(active, "status.phase", "Active")
	b.Resources[kube.NamespaceObject] = []map[string]any{active}
	if got := namespaceTerminatingFindings(b); len(got) != 0 {
		t.Fatalf("active judged: %+v", got)
	}
}

func TestPodStuckTerminating(t *testing.T) {
	b := model.EvidenceBundle{CollectedAt: model.TimestampFrom(deletionNow), Namespace: "ns",
		Nodes: []model.NodeSummary{{Name: "n1", Ready: false}, {Name: "n2", Ready: true}},
		Pods: []model.PodSummary{
			{Name: "api-1", Namespace: "ns", Node: "n1", DeleteBy: model.Timestamp(tsAgo(20 * time.Minute))},
			{Name: "api-2", Namespace: "ns", Node: "n2", DeleteBy: model.Timestamp(tsAgo(10 * time.Minute)), Finalizers: []string{"example.com/drain"}},
			{Name: "api-3", Namespace: "ns", Node: "n2", DeleteBy: model.Timestamp(tsAgo(time.Minute))},
			{Name: "api-4", Namespace: "ns", Node: "n2"},
		},
	}
	got := stuckDeletionFindings(b)
	if len(got) != 2 {
		t.Fatalf("findings = %+v", got)
	}
	if got[0].Object.Name != "api-1" || !hasFact(got[0], "20m after its grace period") || !hasFact(got[0], "node n1 is NotReady") {
		t.Errorf("dead node pod = %+v", got[0])
	}
	if got[1].Object.Name != "api-2" || hasFact(got[1], "NotReady") || !hasFact(got[1], "finalizers: example.com/drain") || !hasFact(got[1], "controller that added it") {
		t.Errorf("finalizer pod = %+v", got[1])
	}
}

func TestObjectsStuckDeleting(t *testing.T) {
	deleted := func(o obj, d time.Duration, fins ...any) obj {
		with(o, "metadata.deletionTimestamp", tsAgo(d))
		return with(o, "metadata.finalizers", fins)
	}
	pv := deleted(meta("PersistentVolume", "pv-1"), time.Hour, "kubernetes.io/pv-protection")
	delete(pv["metadata"].(obj), "namespace")
	with(pv, "spec.claimRef", obj{"namespace": "ns", "name": "data"})
	other := deleted(meta("Certificate", "elsewhere"), time.Hour, "x")
	with(other, "metadata.namespace", "other")
	b := model.EvidenceBundle{CollectedAt: model.TimestampFrom(deletionNow), Namespace: "ns",
		Pods: []model.PodSummary{{Name: "db-0", Namespace: "ns", PVCRefs: []string{"data"}}},
		Resources: map[string][]map[string]any{
			"persistentvolumeclaims": {deleted(meta("PersistentVolumeClaim", "data"), 2*time.Hour, "kubernetes.io/pvc-protection")},
			"persistentvolumes":      {pv},
			"statefulsets":           {deleted(meta("StatefulSet", "db"), 30*time.Minute, "foregroundDeletion")},
			// A user collector over the same kind must not report it twice.
			"my-claims":    {deleted(meta("PersistentVolumeClaim", "data"), 2*time.Hour, "kubernetes.io/pvc-protection")},
			"certificates": {deleted(meta("Certificate", "web-tls"), time.Minute, "x"), other},
		},
	}
	got := stuckDeletionFindings(b)
	byKind := map[string]model.Finding{}
	for _, f := range got {
		byKind[f.Object.Kind] = f
	}
	if len(got) != 3 {
		t.Fatalf("findings = %+v", got)
	}
	if f := byKind["PersistentVolumeClaim"]; !hasFact(f, "deleted 2h0m ago") || !hasFact(f, "still used by pod db-0") {
		t.Errorf("claim = %+v", f)
	}
	if f := byKind["PersistentVolume"]; !hasFact(f, "still bound to claim ns/data") {
		t.Errorf("volume = %+v", f)
	}
	if f := byKind["StatefulSet"]; !hasFact(f, "dependents to be deleted first") {
		t.Errorf("statefulset = %+v", f)
	}
}

func TestStuckDeletionRulesRegistered(t *testing.T) {
	b := model.EvidenceBundle{CollectedAt: model.TimestampFrom(deletionNow), Namespace: "ns",
		Resources: map[string][]map[string]any{kube.NamespaceObject: {terminatingNamespace(time.Hour)}}}
	if got := findingsOf(b, "namespace-terminating"); len(got) != 1 {
		t.Fatalf("namespace-terminating via registry = %+v", got)
	}
}

func TestDeletedPodExit137IsNotOOM(t *testing.T) {
	p := model.PodSummary{Name: "drain-0", DeleteBy: model.Timestamp(tsAgo(10 * time.Minute)),
		Containers: []model.ContainerStatus{{Name: "c", State: "terminated", ExitCode: 137, Reason: "Error"}}}
	if podActivelyOOMKilled(p) {
		t.Fatal("shutdown SIGKILL of a deleted pod judged OOM")
	}
	p.Containers[0].Reason = "OOMKilled"
	if !podActivelyOOMKilled(p) {
		t.Fatal("OOMKilled reason on a deleted pod ignored")
	}
	p.DeleteBy, p.Containers[0].Reason = "", "Error"
	if !podActivelyOOMKilled(p) {
		t.Fatal("exit 137 on a live pod no longer counted")
	}
}
