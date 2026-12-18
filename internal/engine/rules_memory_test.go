package engine

import (
	"testing"

	"github.com/glnreddy421/klew/v2/internal/model"
)

func memPod(c model.ContainerStatus) model.PodSummary {
	c.Name = "app"
	return model.PodSummary{Name: "api-1", Namespace: "ns", Phase: "Running", Ready: c.Ready, Containers: []model.ContainerStatus{c}}
}

func TestMemoryNearLimit(t *testing.T) {
	b := model.EvidenceBundle{Namespace: "ns",
		Pods: []model.PodSummary{memPod(model.ContainerStatus{Ready: true, State: "running", LimitsMem: "1Gi",
			MemoryVolumes: []string{"/cache (cache, sizeLimit 512Mi)"}})},
		Metrics: model.MetricsSummary{Available: true, Containers: []model.ContainerUsage{{Pod: "api-1", Container: "app", MemUsageMi: 950}}},
	}
	got := memoryFindings(b)
	if len(got) != 1 || got[0].State != "MemoryNearLimit" || got[0].Severity != model.SeverityWarning {
		t.Fatalf("findings = %+v", got)
	}
	for _, want := range []string{"uses 950Mi of its 1Gi memory limit (92%)", "memory-backed emptyDir /cache (cache, sizeLimit 512Mi)"} {
		if !hasFact(got[0], want) {
			t.Errorf("missing %q in %q", want, got[0].Facts)
		}
	}
	b.Metrics.Containers[0].MemUsageMi = 700
	if got := memoryFindings(b); len(got) != 0 {
		t.Fatalf("68%% of the limit flagged: %+v", got)
	}
}

func TestHeapAboveLimit(t *testing.T) {
	for _, c := range []model.ContainerStatus{
		{LimitsMem: "1Gi", HeapSetting: "-Xmx1g (JAVA_OPTS)", HeapMi: 1024},
		{LimitsMem: "512Mi", HeapSetting: "-XX:MaxRAMPercentage=100 (command)", HeapPercent: 100},
	} {
		c.Ready, c.State = true, "running"
		got := memoryFindings(model.EvidenceBundle{Pods: []model.PodSummary{memPod(c)}})
		if len(got) != 1 || got[0].State != "HeapAboveLimit" || !hasFact(got[0], "at or above its "+c.LimitsMem+" memory limit") {
			t.Fatalf("%s: findings = %+v", c.HeapSetting, got)
		}
	}
	// A heap with headroom on a healthy container says nothing.
	ok := model.ContainerStatus{Ready: true, State: "running", LimitsMem: "1Gi", HeapSetting: "-Xmx900m (command)", HeapMi: 900}
	if got := memoryFindings(model.EvidenceBundle{Pods: []model.PodSummary{memPod(ok)}}); len(got) != 0 {
		t.Fatalf("healthy container flagged: %+v", got)
	}
}

func TestOOMKilledCauses(t *testing.T) {
	c := model.ContainerStatus{State: "waiting", Reason: "CrashLoopBackOff", LastReason: "OOMKilled", LastExitCode: 137,
		LimitsMem: "1Gi", HeapSetting: "-Xmx900m (JAVA_TOOL_OPTIONS)", HeapMi: 900, MemoryVolumes: []string{"/dev/shm (dshm)"}}
	got := memoryFindings(model.EvidenceBundle{Pods: []model.PodSummary{memPod(c)}})
	if len(got) != 1 || got[0].State != "OOMKilled" || got[0].Severity != model.SeverityWarning {
		t.Fatalf("findings = %+v", got)
	}
	for _, want := range []string{"87% of its 1Gi memory limit, leaving 124Mi", "memory-backed emptyDir /dev/shm (dshm)"} {
		if !hasFact(got[0], want) {
			t.Errorf("missing %q in %q", want, got[0].Facts)
		}
	}
	// With nothing to explain the kill, the rule stays quiet.
	plain := model.ContainerStatus{State: "waiting", LastReason: "OOMKilled", LimitsMem: "1Gi"}
	if got := memoryFindings(model.EvidenceBundle{Pods: []model.PodSummary{memPod(plain)}}); len(got) != 0 {
		t.Fatalf("plain OOM got facts: %+v", got)
	}
}

func TestOOMKilledAtStart(t *testing.T) {
	c := model.ContainerStatus{State: "waiting", Reason: "RunContainerError", LimitsMem: "128Mi", LastReason: "StartError", LastExitCode: 128,
		Message:       "failed to create containerd task: ... unable to start container process: container init was OOM-killed (memory limit too low?)",
		MemoryVolumes: []string{"/cache (cache)"}}
	got := memoryFindings(model.EvidenceBundle{Pods: []model.PodSummary{memPod(c)}})
	if len(got) != 1 {
		t.Fatalf("findings = %+v", got)
	}
	for _, want := range []string{"OOM-killed while it starts", "memory-backed emptyDir /cache (cache)", "outlives container restarts"} {
		if !hasFact(got[0], want) {
			t.Errorf("missing %q in %q", want, got[0].Facts)
		}
	}
}

func TestEvictedForMemory(t *testing.T) {
	p := model.PodSummary{Name: "api-2", Namespace: "ns", Node: "node-a", Phase: "Failed", Reason: "Evicted",
		Message:    "The node was low on resource: memory. Threshold quantity: 100Mi, available: 85Mi. Container app was using 1200Mi, request is 256Mi, has larger consumption of memory.",
		Containers: []model.ContainerStatus{{Name: "app", State: "terminated", ExitCode: 137}}}
	got := memoryFindings(model.EvidenceBundle{Pods: []model.PodSummary{p}})
	if len(got) != 1 || got[0].State != "Evicted" {
		t.Fatalf("findings = %+v", got)
	}
	for _, want := range []string{"node node-a was low on memory", "container app was using 1200Mi with a request of 256Mi", "Guaranteed"} {
		if !hasFact(got[0], want) {
			t.Errorf("missing %q in %q", want, got[0].Facts)
		}
	}
	if podActivelyOOMKilled(p) {
		t.Error("an evicted pod's exit 137 read as OOMKilled")
	}
	if state, _, _ := podProblem(p, nil, newLogIndex(model.EvidenceBundle{}), nil); state != "Evicted" {
		t.Errorf("pod state = %q, want Evicted", state)
	}
}
