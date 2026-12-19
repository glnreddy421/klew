package engine

import (
	"fmt"
	"regexp"
	"strings"

	"k8s.io/apimachinery/pkg/api/resource"

	"github.com/glnreddy421/klew/v2/internal/model"
)

const (
	// memoryNearLimitRatio is the share of its memory limit a container's
	// working set must reach before Klew warns that the next spike kills it.
	memoryNearLimitRatio = 0.9
	// heapHeadroomRatio is the most of the limit a heap cap should take: the
	// runtime also needs memory outside the heap (threads, metaspace,
	// buffers, native libraries).
	heapHeadroomRatio = 0.75
)

// The kubelet's eviction message, e.g. "The node was low on resource:
// memory. Threshold quantity: 100Mi, available: 85Mi. Container app was using
// 1200Mi, request is 256Mi, has larger consumption of memory."
var (
	evictedResourceRe = regexp.MustCompile(`low on resource: ([a-z-]+)`)
	evictedUsageRe    = regexp.MustCompile(`Container (\S+) was using (\S+), request is (\S+)`)
)

// memoryFindings explains memory trouble that OOMKilled alone does not: a
// container close to its limit, a heap cap at or above the limit, files in a
// memory-backed emptyDir counted against the limit, and pods the kubelet
// evicted because the node ran short of memory.
func memoryFindings(b model.EvidenceBundle) []model.Finding {
	usage := map[string]model.ContainerUsage{}
	if b.Metrics.Available {
		for _, u := range b.Metrics.Containers {
			usage[u.Pod+"/"+u.Container] = u
		}
	}
	var out []model.Finding
	for _, p := range b.Pods {
		if p.DeleteBy != "" {
			continue
		}
		if p.Reason == "Evicted" {
			if f, ok := evictionFinding(p); ok {
				out = append(out, f)
			}
			continue
		}
		for _, c := range p.Containers {
			if c.Init {
				continue
			}
			if f, ok := containerMemoryFinding(p, c, usage[p.Name+"/"+c.Name]); ok {
				out = append(out, f)
			}
		}
	}
	return out
}

// containerMemoryFinding reports one container's memory risk, if any.
func containerMemoryFinding(p model.PodSummary, c model.ContainerStatus, u model.ContainerUsage) (model.Finding, bool) {
	limit := memMi(c.LimitsMem)
	startOOM := oomAtStart(c)
	oom := c.Reason == "OOMKilled" || c.LastReason == "OOMKilled" || startOOM
	f := model.Finding{Object: model.ObjectRef{Kind: "Pod", Name: p.Name, Namespace: p.Namespace}}
	if startOOM {
		f.Facts = append(f.Facts, fmt.Sprintf("container %s is OOM-killed while it starts: its %s limit is already used up before its process runs", c.Name, orNone(c.LimitsMem)))
	}

	near := limit > 0 && u.MemUsageMi > 0 && float64(u.MemUsageMi) >= memoryNearLimitRatio*float64(limit)
	if near && !oom {
		f.State, f.Severity = "MemoryNearLimit", model.SeverityWarning
		f.Facts = append(f.Facts, fmt.Sprintf("container %s uses %dMi of its %s memory limit (%d%%); this is its working set, which the kernel counts when it OOM-kills, so a spike can kill it",
			c.Name, u.MemUsageMi, c.LimitsMem, u.MemUsageMi*100/limit))
	}

	heap := heapFact(c, limit)
	switch {
	case heap.aboveLimit:
		f.Facts = append(f.Facts, heap.fact)
		if f.State == "" {
			f.State, f.Severity = "HeapAboveLimit", model.SeverityWarning
		}
	case heap.fact != "" && (oom || near):
		f.Facts = append(f.Facts, heap.fact)
	}
	if len(c.MemoryVolumes) > 0 && (oom || near) {
		f.Facts = append(f.Facts, fmt.Sprintf("container %s mounts memory-backed emptyDir %s: files there stay in RAM and count against its memory limit", c.Name, strings.Join(c.MemoryVolumes, ", ")))
		if oom {
			f.Facts = append(f.Facts, "the volume outlives container restarts, so files left by an earlier run still fill the limit; delete the pod to empty it, and set the volume's sizeLimit below the memory limit")
		}
	}
	if len(f.Facts) == 0 {
		return f, false
	}
	if oom {
		// The pod-state rule names the OOM kill; these facts say why. At
		// warning they join that problem without taking over its state.
		f.State, f.Severity = "OOMKilled", model.SeverityWarning
		if heap.aboveLimit {
			f.Severity = model.SeverityHigh
		}
	}
	return f, true
}

type heapCheck struct {
	fact       string
	aboveLimit bool
}

// heapFact compares the container's heap cap with its memory limit.
func heapFact(c model.ContainerStatus, limitMi int64) heapCheck {
	if c.HeapSetting == "" || limitMi <= 0 {
		return heapCheck{}
	}
	heap := c.HeapMi
	if c.HeapPercent > 0 {
		heap = int64(c.HeapPercent * float64(limitMi) / 100)
	}
	if heap <= 0 {
		return heapCheck{}
	}
	switch {
	case heap >= limitMi:
		return heapCheck{aboveLimit: true, fact: fmt.Sprintf("container %s sets heap %s, at or above its %s memory limit; the runtime also needs memory outside the heap, so the kernel OOM-kills it first. Keep the heap near %d%% of the limit",
			c.Name, c.HeapSetting, c.LimitsMem, int(heapHeadroomRatio*100))}
	case float64(heap) > heapHeadroomRatio*float64(limitMi):
		return heapCheck{fact: fmt.Sprintf("container %s sets heap %s, %d%% of its %s memory limit, leaving %dMi for memory outside the heap (threads, metaspace, buffers)",
			c.Name, c.HeapSetting, heap*100/limitMi, c.LimitsMem, limitMi-heap)}
	default:
		return heapCheck{}
	}
}

// evictionFinding explains a pod the kubelet evicted for node pressure.
func evictionFinding(p model.PodSummary) (model.Finding, bool) {
	m := evictedResourceRe.FindStringSubmatch(p.Message)
	if m == nil {
		return model.Finding{}, false
	}
	f := model.Finding{
		Object:   model.ObjectRef{Kind: "Pod", Name: p.Name, Namespace: p.Namespace},
		Severity: model.SeverityWarning, State: "Evicted",
	}
	where := ""
	if p.Node != "" {
		where = " " + p.Node
	}
	f.Facts = append(f.Facts, fmt.Sprintf("the kubelet evicted the pod because node%s was low on %s", where, m[1]))
	for _, u := range evictedUsageRe.FindAllStringSubmatch(p.Message, -1) {
		f.Facts = append(f.Facts, fmt.Sprintf("container %s was using %s with a request of %s", u[1], u[2], strings.TrimSuffix(u[3], ",")))
	}
	if m[1] == "memory" {
		f.Facts = append(f.Facts, "under memory pressure the kubelet evicts first the pods using the most memory above their request; set the memory request near real use (request equal to limit makes the pod Guaranteed, evicted last)")
	}
	return f, true
}

// oomAtStart is true when the runtime could not start the container because
// its init process was OOM-killed: the limit was used up before it ran.
func oomAtStart(c model.ContainerStatus) bool {
	return strings.Contains(strings.ToLower(c.Message+" "+c.LastMessage), "oom-killed")
}

// memMi parses a memory quantity ("512Mi", "1G", "1073741824") into MiB.
func memMi(s string) int64 {
	if s == "" {
		return 0
	}
	q, err := resource.ParseQuantity(s)
	if err != nil {
		return 0
	}
	return q.Value() / (1 << 20)
}
