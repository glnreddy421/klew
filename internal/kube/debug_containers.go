package kube

import (
	"context"
	"sort"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/glnreddy421/klew/v2/internal/model"
	"github.com/glnreddy421/klew/v2/internal/redact"
)

const (
	// DebugContainersLimit caps the rows returned to the Debug containers panel.
	DebugContainersLimit = 500
	// debugPodsPageSize is one List page; pages keep a large cluster from
	// arriving as one huge response.
	debugPodsPageSize = 500
	// debugPodsScanMax stops paging after this many pods and marks the
	// result truncated.
	debugPodsScanMax   = 20000
	debugMessageMax    = 200
	debugListPageLimit = debugPodsScanMax / debugPodsPageSize
)

// Debug container states.
const (
	DebugStateRunning    = "running"
	DebugStateWaiting    = "waiting"
	DebugStateTerminated = "terminated"
)

// DebugContainer is one ephemeral (debug) container on a pod.
type DebugContainer struct {
	Namespace string `json:"namespace"`
	Pod       string `json:"pod"`
	PodUID    string `json:"podUid,omitempty"`
	Name      string `json:"name"`
	Image     string `json:"image"`
	Target    string `json:"target,omitempty"`
	State     string `json:"state"`
	StartedAt string `json:"startedAt,omitempty"`
	// FinishedAt is set for terminated containers.
	FinishedAt string `json:"finishedAt,omitempty"`
	ExitCode   *int32 `json:"exitCode,omitempty"`
	Reason     string `json:"reason,omitempty"`
	Message    string `json:"message,omitempty"`
}

// DebugContainerList is every debug container found in the scanned scope.
type DebugContainerList struct {
	Items []DebugContainer `json:"items"`
	// Total counts all debug containers found, before the row cap.
	Total       int                       `json:"total"`
	PodsScanned int                       `json:"podsScanned"`
	Truncated   bool                      `json:"truncated,omitempty"`
	AllScope    bool                      `json:"allNamespaces"`
	Denied      []string                  `json:"deniedNamespaces,omitempty"`
	AccessState model.ResourceAccessState `json:"accessState"`
	Error       string                    `json:"error,omitempty"`
}

// ParseEphemeralContainers returns the pod's debug containers, joining
// spec.ephemeralContainers with status.ephemeralContainerStatuses by name.
// A container with no status yet is reported as waiting.
func ParseEphemeralContainers(pod *corev1.Pod) []DebugContainer {
	if pod == nil || len(pod.Spec.EphemeralContainers) == 0 {
		return nil
	}
	statuses := make(map[string]corev1.ContainerStatus, len(pod.Status.EphemeralContainerStatuses))
	for _, s := range pod.Status.EphemeralContainerStatuses {
		statuses[s.Name] = s
	}
	out := make([]DebugContainer, 0, len(pod.Spec.EphemeralContainers))
	for _, ec := range pod.Spec.EphemeralContainers {
		d := DebugContainer{
			Namespace: pod.Namespace,
			Pod:       pod.Name,
			PodUID:    string(pod.UID),
			Name:      ec.Name,
			Image:     ec.Image,
			Target:    ec.TargetContainerName,
			State:     DebugStateWaiting,
		}
		st, ok := statuses[ec.Name]
		if !ok {
			d.Reason = "NoStatus"
			out = append(out, d)
			continue
		}
		if st.Image != "" && d.Image == "" {
			d.Image = st.Image
		}
		switch {
		case st.State.Running != nil:
			d.State = DebugStateRunning
			d.StartedAt = timeString(st.State.Running.StartedAt)
		case st.State.Terminated != nil:
			t := st.State.Terminated
			d.State = DebugStateTerminated
			d.StartedAt = timeString(t.StartedAt)
			d.FinishedAt = timeString(t.FinishedAt)
			code := t.ExitCode
			d.ExitCode = &code
			d.Reason = t.Reason
			d.Message = shortenMessage(redact.String(t.Message), debugMessageMax)
		case st.State.Waiting != nil:
			d.Reason = st.State.Waiting.Reason
			d.Message = shortenMessage(redact.String(st.State.Waiting.Message), debugMessageMax)
		}
		out = append(out, d)
	}
	return out
}

func timeString(t metav1.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// ListDebugContainers lists pods and returns their debug containers. It only
// reads. It first lists across all namespaces; when that is forbidden it lists
// each fallback namespace instead and reports the ones it could not list.
// Pods are read in pages and the scan stops after debugPodsScanMax pods.
func ListDebugContainers(ctx context.Context, c *Client, fallback []string) (DebugContainerList, error) {
	out := DebugContainerList{AccessState: model.ResourceAccessUnknown, Items: []DebugContainer{}}
	if c == nil || c.Clientset == nil {
		return out, nil
	}
	var all []DebugContainer
	err := listPodsPaged(ctx, c, "", &out, &all)
	switch {
	case err == nil:
		out.AllScope = true
	case apierrors.IsForbidden(err):
		listed := false
		for _, ns := range uniqueNamespaces(fallback) {
			if out.Truncated {
				break
			}
			nerr := listPodsPaged(ctx, c, ns, &out, &all)
			if nerr == nil {
				listed = true
				continue
			}
			if apierrors.IsForbidden(nerr) {
				out.Denied = append(out.Denied, ns)
				continue
			}
			out.AccessState = model.ResourceAccessError
			out.Error = nerr.Error()
			return out, nerr
		}
		if !listed {
			out.AccessState = model.ResourceAccessForbidden
			return out, nil
		}
	default:
		out.AccessState = model.ResourceAccessError
		out.Error = err.Error()
		return out, err
	}
	out.AccessState = model.ResourceAccessAllowed
	SortDebugContainers(all)
	out.Total = len(all)
	if len(all) > DebugContainersLimit {
		all = all[:DebugContainersLimit]
	}
	out.Items = all
	return out, nil
}

func listPodsPaged(ctx context.Context, c *Client, ns string, out *DebugContainerList, acc *[]DebugContainer) error {
	cont := ""
	for page := 0; page < debugListPageLimit; page++ {
		list, err := c.Clientset.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{Limit: debugPodsPageSize, Continue: cont})
		if err != nil {
			return err
		}
		out.PodsScanned += len(list.Items)
		for i := range list.Items {
			*acc = append(*acc, ParseEphemeralContainers(&list.Items[i])...)
		}
		cont = list.Continue
		if cont == "" {
			return nil
		}
		if out.PodsScanned >= debugPodsScanMax {
			out.Truncated = true
			return nil
		}
	}
	out.Truncated = cont != ""
	return nil
}

func uniqueNamespaces(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, ns := range in {
		if ns == "" || seen[ns] {
			continue
		}
		seen[ns] = true
		out = append(out, ns)
	}
	return out
}

// SortDebugContainers orders running first, then waiting, then terminated;
// newest start first within a state.
func SortDebugContainers(items []DebugContainer) {
	rank := map[string]int{DebugStateRunning: 0, DebugStateWaiting: 1, DebugStateTerminated: 2}
	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i], items[j]
		if rank[a.State] != rank[b.State] {
			return rank[a.State] < rank[b.State]
		}
		if a.StartedAt != b.StartedAt {
			return a.StartedAt > b.StartedAt
		}
		if a.Namespace != b.Namespace {
			return a.Namespace < b.Namespace
		}
		if a.Pod != b.Pod {
			return a.Pod < b.Pod
		}
		return a.Name < b.Name
	})
}

// Debug permission answers.
const (
	DebugAccessAllowed = "allowed"
	DebugAccessDenied  = "denied"
	DebugAccessUnknown = "unknown"
)

// DebugAccess says whether the current identity may launch a debug container
// in a namespace. Checks are SelfSubjectAccessReviews, which only ask the API
// server and change nothing in the cluster.
type DebugAccess struct {
	// Ephemeral covers patch pods/ephemeralcontainers (kubectl debug <pod>).
	Ephemeral string `json:"ephemeral"`
	// Copy covers create pods (kubectl debug --copy-to).
	Copy  string `json:"copy"`
	Error string `json:"error,omitempty"`
}

var (
	accessPatchEphemeral = Access{Resource: "pods", Subresource: "ephemeralcontainers", Verb: "patch"}
	accessCreatePods     = Access{Resource: "pods", Verb: "create"}
)

// CheckDebugAccess reviews the permissions kubectl debug needs in ns.
func CheckDebugAccess(ctx context.Context, c *Client, ns string) DebugAccess {
	out := DebugAccess{Ephemeral: DebugAccessUnknown, Copy: DebugAccessUnknown}
	if c == nil || c.Clientset == nil || ns == "" {
		return out
	}
	checks := checkAccess(ctx, c, ns, []Access{accessPatchEphemeral, accessCreatePods})
	answer := func(a Access) string {
		check, ok := checks[a.key(ns)]
		switch {
		case !ok:
			return DebugAccessUnknown
		case check.Error != "":
			if out.Error == "" {
				out.Error = check.Error
			}
			return DebugAccessUnknown
		case check.Allowed:
			return DebugAccessAllowed
		default:
			return DebugAccessDenied
		}
	}
	out.Ephemeral = answer(accessPatchEphemeral)
	out.Copy = answer(accessCreatePods)
	return out
}
