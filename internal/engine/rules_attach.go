package engine

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/glnreddy421/klew/v2/internal/model"
)

// The attach-detach controller's Multi-Attach event, e.g.
//
//	Multi-Attach error for volume "pvc-1a2b" Volume is already used by pod(s) db-7f9c-x2k4
//	Multi-Attach error for volume "pvc-1a2b" Volume is already exclusively attached to one node and can't be attached to another
var multiAttachRe = regexp.MustCompile(`Multi-Attach error for volume "([^"]+)"(?: Volume is already used by pod\(s\) (.+))?`)

// multiAttachFindings explains a pod that cannot start because a
// ReadWriteOnce volume it needs is still attached to another node: which
// node holds it, which pod still uses it, and why it has not moved.
func multiAttachFindings(b model.EvidenceBundle) []model.Finding {
	events := eventsByPod(b)
	claims := map[string]map[string]any{} // claim name → object
	for _, c := range b.Resources["persistentvolumeclaims"] {
		claims[objName(c)] = c
	}
	attachedTo := map[string][]string{} // PV name → nodes it is attached to
	for _, va := range b.Resources["volumeattachments"] {
		pv := nestedStr(va, "spec", "source", "persistentVolumeName")
		if attached, _ := nested(va, "status", "attached").(bool); pv != "" && attached {
			attachedTo[pv] = append(attachedTo[pv], nestedStr(va, "spec", "nodeName"))
		}
	}
	nodeReady := map[string]bool{}
	for _, n := range b.Nodes {
		nodeReady[n.Name] = n.Ready
	}
	workloads := map[string]model.WorkloadSummary{}
	for _, w := range b.Workloads {
		workloads[w.Kind+"/"+w.Name] = w
	}
	owners := newOwnerIndex(b)

	var out []model.Finding
	for _, p := range b.Pods {
		if p.DeleteBy != "" || p.Phase == "Running" || p.Phase == "Succeeded" {
			continue
		}
		msg := newestReasonMessage(events[p.Name], "FailedAttachVolume")
		m := multiAttachRe.FindStringSubmatch(msg)
		if m == nil {
			continue
		}
		volume := m[1]
		var holders []string
		for _, h := range strings.Split(m[2], ",") {
			if h = strings.TrimSpace(h); h != "" && h != p.Name {
				holders = append(holders, h)
			}
		}
		claim := claimForVolume(p, claims, volume)

		f := model.Finding{
			Object:   model.ObjectRef{Kind: "Pod", Name: p.Name, Namespace: p.Namespace},
			Severity: model.SeverityCritical, State: "MultiAttach",
		}
		what := "volume " + volume
		if claim != "" {
			what = fmt.Sprintf("volume %s (claim %s", volume, claim)
			if modes := stringList(nested(claims[claim], "spec", "accessModes")); len(modes) > 0 {
				what += ", " + strings.Join(modes, ", ")
			}
			what += ")"
		}
		var others []string
		for _, n := range attachedTo[volume] {
			if n != p.Node {
				others = append(others, n)
			}
		}
		switch {
		case len(others) > 0 && p.Node != "":
			f.Facts = append(f.Facts, fmt.Sprintf("%s is still attached to node %s, and this pod is on node %s; a ReadWriteOnce volume attaches to one node at a time", what, strings.Join(others, ", "), p.Node))
		case len(others) > 0:
			f.Facts = append(f.Facts, fmt.Sprintf("%s is still attached to node %s; a ReadWriteOnce volume attaches to one node at a time", what, strings.Join(others, ", ")))
		default:
			f.Facts = append(f.Facts, fmt.Sprintf("%s is still attached to another node; a ReadWriteOnce volume attaches to one node at a time", what))
		}

		// Pods that still use the claim, from the event or from the bundle.
		for _, o := range b.Pods {
			sameNode := p.Node != "" && o.Node == p.Node // a ReadWriteOnce volume is shared on one node
			if o.Name != p.Name && !sameNode && claim != "" && slices.Contains(o.PVCRefs, claim) && !slices.Contains(holders, o.Name) {
				holders = append(holders, o.Name)
			}
		}
		sameOwner := false
		myOwner := owners.of(model.ObjectRef{Kind: "Pod", Name: p.Name})
		for _, h := range holders {
			hp, known := podByName(b, h)
			switch {
			case !known:
				f.Facts = append(f.Facts, fmt.Sprintf("pod %s still uses it", h))
			case hp.DeleteBy != "":
				f.Facts = append(f.Facts, fmt.Sprintf("pod %s still uses it and is Terminating on node %s; the volume detaches once it is gone", h, hp.Node))
			default:
				f.Facts = append(f.Facts, fmt.Sprintf("pod %s on node %s still uses it", h, hp.Node))
			}
			if known && owners.of(model.ObjectRef{Kind: "Pod", Name: h}) == myOwner {
				sameOwner = true
			}
		}
		for _, n := range others {
			if ready, known := nodeReady[n]; known && !ready {
				f.Facts = append(f.Facts, fmt.Sprintf("node %s is NotReady, so the volume cannot be unmounted there; Kubernetes force-detaches it after about 6 minutes", n))
			}
		}
		if w, ok := workloads[myOwner]; ok && sameOwner && strings.HasPrefix(w.Strategy, "RollingUpdate") {
			f.Facts = append(f.Facts, fmt.Sprintf("%s rolls out with %s: the new pod needs the volume while the old one holds it; with a ReadWriteOnce claim use strategy Recreate or a StatefulSet", myOwner, w.Strategy))
		}
		out = append(out, f)
	}
	return out
}

// claimForVolume finds which of the pod's claims is bound to volume.
func claimForVolume(p model.PodSummary, claims map[string]map[string]any, volume string) string {
	for _, c := range p.PVCRefs {
		if obj, ok := claims[c]; ok && nestedStr(obj, "spec", "volumeName") == volume {
			return c
		}
	}
	if len(p.PVCRefs) == 1 {
		return p.PVCRefs[0]
	}
	return ""
}

func podByName(b model.EvidenceBundle, name string) (model.PodSummary, bool) {
	for _, p := range b.Pods {
		if p.Name == name {
			return p, true
		}
	}
	return model.PodSummary{}, false
}
