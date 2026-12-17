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
	ctx := newAttachIndex(b)
	events := eventsByPod(b)
	var out []model.Finding
	for _, p := range b.Pods {
		if p.DeleteBy != "" || p.Phase == "Running" || p.Phase == "Succeeded" {
			continue
		}
		m := multiAttachRe.FindStringSubmatch(newestReasonMessage(events[p.Name], "FailedAttachVolume"))
		if m == nil {
			continue
		}
		out = append(out, ctx.finding(b, p, m[1], m[2]))
	}
	return out
}

// attachIndex holds the lookups multiAttachFindings needs.
type attachIndex struct {
	claims     map[string]map[string]any // claim name → object
	attachedTo map[string][]string       // PV name → nodes it is attached to
	nodeReady  map[string]bool
	workloads  map[string]model.WorkloadSummary
	owners     ownerIndex
}

func newAttachIndex(b model.EvidenceBundle) attachIndex {
	x := attachIndex{
		claims:     map[string]map[string]any{},
		attachedTo: map[string][]string{},
		nodeReady:  map[string]bool{},
		workloads:  map[string]model.WorkloadSummary{},
		owners:     newOwnerIndex(b),
	}
	for _, c := range b.Resources["persistentvolumeclaims"] {
		x.claims[objName(c)] = c
	}
	for _, va := range b.Resources["volumeattachments"] {
		pv := nestedStr(va, "spec", "source", "persistentVolumeName")
		if attached, _ := nested(va, "status", "attached").(bool); pv != "" && attached {
			x.attachedTo[pv] = append(x.attachedTo[pv], nestedStr(va, "spec", "nodeName"))
		}
	}
	for _, n := range b.Nodes {
		x.nodeReady[n.Name] = n.Ready
	}
	for _, w := range b.Workloads {
		x.workloads[w.Kind+"/"+w.Name] = w
	}
	return x
}

// finding builds the Multi-Attach finding for pod p, blocked on volume;
// eventHolders is the event's comma-separated list of pods using it.
func (x attachIndex) finding(b model.EvidenceBundle, p model.PodSummary, volume, eventHolders string) model.Finding {
	claim := claimForVolume(p, x.claims, volume)
	f := model.Finding{
		Object:   model.ObjectRef{Kind: "Pod", Name: p.Name, Namespace: p.Namespace},
		Severity: model.SeverityCritical, State: "MultiAttach",
	}
	var others []string
	for _, n := range x.attachedTo[volume] {
		if n != p.Node {
			others = append(others, n)
		}
	}
	f.Facts = append(f.Facts, attachedFact(x.describeVolume(volume, claim), others, p.Node))

	holders := volumeHolders(b, p, claim, eventHolders)
	holderFacts, sameOwner := x.holderFacts(b, p, holders)
	f.Facts = append(f.Facts, holderFacts...)
	for _, n := range others {
		if ready, known := x.nodeReady[n]; known && !ready {
			f.Facts = append(f.Facts, fmt.Sprintf("node %s is NotReady, so the volume cannot be unmounted there; Kubernetes force-detaches it after about 6 minutes", n))
		}
	}
	myOwner := x.owners.of(model.ObjectRef{Kind: "Pod", Name: p.Name})
	if w, ok := x.workloads[myOwner]; ok && sameOwner && strings.HasPrefix(w.Strategy, "RollingUpdate") {
		f.Facts = append(f.Facts, fmt.Sprintf("%s rolls out with %s: the new pod needs the volume while the old one holds it; with a ReadWriteOnce claim use strategy Recreate or a StatefulSet", myOwner, w.Strategy))
	}
	return f
}

func (x attachIndex) describeVolume(volume, claim string) string {
	if claim == "" {
		return "volume " + volume
	}
	what := fmt.Sprintf("volume %s (claim %s", volume, claim)
	if modes := stringList(nested(x.claims[claim], "spec", "accessModes")); len(modes) > 0 {
		what += ", " + strings.Join(modes, ", ")
	}
	return what + ")"
}

func attachedFact(what string, others []string, node string) string {
	switch {
	case len(others) > 0 && node != "":
		return fmt.Sprintf("%s is still attached to node %s, and this pod is on node %s; a ReadWriteOnce volume attaches to one node at a time", what, strings.Join(others, ", "), node)
	case len(others) > 0:
		return fmt.Sprintf("%s is still attached to node %s; a ReadWriteOnce volume attaches to one node at a time", what, strings.Join(others, ", "))
	default:
		return fmt.Sprintf("%s is still attached to another node; a ReadWriteOnce volume attaches to one node at a time", what)
	}
}

// volumeHolders lists pods that still use the claim, from the event and
// from the bundle. Pods on p's own node are left out: a ReadWriteOnce volume
// is shared on one node.
func volumeHolders(b model.EvidenceBundle, p model.PodSummary, claim, eventHolders string) []string {
	var holders []string
	for _, h := range strings.Split(eventHolders, ",") {
		if h = strings.TrimSpace(h); h != "" && h != p.Name {
			holders = append(holders, h)
		}
	}
	if claim == "" {
		return holders
	}
	for _, o := range b.Pods {
		sameNode := p.Node != "" && o.Node == p.Node
		if o.Name != p.Name && !sameNode && slices.Contains(o.PVCRefs, claim) && !slices.Contains(holders, o.Name) {
			holders = append(holders, o.Name)
		}
	}
	return holders
}

// holderFacts describes each holder, and reports whether one shares p's owner.
func (x attachIndex) holderFacts(b model.EvidenceBundle, p model.PodSummary, holders []string) ([]string, bool) {
	var facts []string
	sameOwner := false
	myOwner := x.owners.of(model.ObjectRef{Kind: "Pod", Name: p.Name})
	for _, h := range holders {
		hp, known := podByName(b, h)
		switch {
		case !known:
			facts = append(facts, fmt.Sprintf("pod %s still uses it", h))
		case hp.DeleteBy != "":
			facts = append(facts, fmt.Sprintf("pod %s still uses it and is Terminating on node %s; the volume detaches once it is gone", h, hp.Node))
		default:
			facts = append(facts, fmt.Sprintf("pod %s on node %s still uses it", h, hp.Node))
		}
		if known && x.owners.of(model.ObjectRef{Kind: "Pod", Name: h}) == myOwner {
			sameOwner = true
		}
	}
	return facts, sameOwner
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
