package engine

import (
	"testing"

	"github.com/glnreddy421/klew/v2/internal/model"
)

func attachBundle() model.EvidenceBundle {
	rs := []model.ObjectRef{{Kind: "ReplicaSet", Name: "db-new"}}
	old := []model.ObjectRef{{Kind: "ReplicaSet", Name: "db-old"}}
	claim := with(meta("PersistentVolumeClaim", "data"), "spec.volumeName", "pvc-1a2b")
	with(claim, "spec.accessModes", []any{"ReadWriteOnce"})
	va := obj{"kind": "VolumeAttachment", "metadata": obj{"name": "csi-1"}}
	with(va, "spec.source.persistentVolumeName", "pvc-1a2b")
	with(va, "spec.nodeName", "n1")
	with(va, "status.attached", true)
	return model.EvidenceBundle{Namespace: "ns",
		Workloads:   []model.WorkloadSummary{{Kind: "Deployment", Name: "db", Strategy: "RollingUpdate maxSurge=25% maxUnavailable=25%"}},
		ReplicaSets: []model.ReplicaSetSummary{{Name: "db-new", DeploymentOwner: "db"}, {Name: "db-old", DeploymentOwner: "db"}},
		Nodes:       []model.NodeSummary{{Name: "n1", Ready: true}, {Name: "n2", Ready: true}},
		Pods: []model.PodSummary{
			{Name: "db-new-1", Namespace: "ns", Node: "n2", Phase: "Pending", OwnerRefs: rs, PVCRefs: []string{"data"}},
			{Name: "db-old-1", Namespace: "ns", Node: "n1", Phase: "Running", OwnerRefs: old, PVCRefs: []string{"data"}},
		},
		Events: []model.EventRecord{{Type: "Warning", Reason: "FailedAttachVolume", InvolvedObject: model.ObjectRef{Kind: "Pod", Name: "db-new-1"},
			Message: `Multi-Attach error for volume "pvc-1a2b" Volume is already used by pod(s) db-old-1`}},
		Resources: map[string][]map[string]any{"persistentvolumeclaims": {claim}, "volumeattachments": {va}},
	}
}

func TestMultiAttachRollingDeployment(t *testing.T) {
	got := multiAttachFindings(attachBundle())
	if len(got) != 1 || got[0].Object.Name != "db-new-1" || got[0].State != "MultiAttach" || got[0].Severity != model.SeverityCritical {
		t.Fatalf("findings = %+v", got)
	}
	for _, want := range []string{
		"volume pvc-1a2b (claim data, ReadWriteOnce) is still attached to node n1, and this pod is on node n2",
		"pod db-old-1 on node n1 still uses it",
		"Deployment/db rolls out with RollingUpdate maxSurge=25% maxUnavailable=25%",
		"strategy Recreate",
	} {
		if !hasFact(got[0], want) {
			t.Errorf("missing %q in %q", want, got[0].Facts)
		}
	}
}

func TestMultiAttachDeadNode(t *testing.T) {
	b := attachBundle()
	b.Workloads[0].Strategy = "Recreate"
	b.Nodes[0].Ready = false
	b.Pods[1].DeleteBy = "2026-12-17T12:00:00Z"
	b.Events[0].Message = `Multi-Attach error for volume "pvc-1a2b" Volume is already exclusively attached to one node and can't be attached to another`
	got := multiAttachFindings(b)
	if len(got) != 1 {
		t.Fatalf("findings = %+v", got)
	}
	f := got[0]
	if !hasFact(f, "pod db-old-1 still uses it and is Terminating on node n1") || !hasFact(f, "node n1 is NotReady") || hasFact(f, "rolls out with") {
		t.Errorf("facts = %q", f.Facts)
	}
}

func TestMultiAttachWithoutAttachments(t *testing.T) {
	b := attachBundle()
	delete(b.Resources, "volumeattachments") // no permission to list them
	got := multiAttachFindings(b)
	if len(got) != 1 || !hasFact(got[0], "still attached to another node") || !hasFact(got[0], "pod db-old-1 on node n1 still uses it") {
		t.Fatalf("findings = %+v", got)
	}
	// Other attach failures and running pods are left to the pod-state rule.
	b.Events[0].Message = "AttachVolume.Attach failed for volume \"pvc-1a2b\" : timed out"
	if got := multiAttachFindings(b); len(got) != 0 {
		t.Fatalf("plain attach failure judged: %+v", got)
	}
}

func TestMultiAttachSameNodeUserIsNotHolder(t *testing.T) {
	b := attachBundle()
	b.Events[0].Message = `Multi-Attach error for volume "pvc-1a2b" Volume is already exclusively attached to one node and can't be attached to another`
	b.Pods[1].Node = "n2" // shares the node with the new pod
	got := multiAttachFindings(b)
	if len(got) != 1 || hasFact(got[0], "db-old-1") {
		t.Fatalf("same-node user named as holder: %+v", got)
	}
}
