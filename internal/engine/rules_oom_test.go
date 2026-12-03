package engine

import (
	"strings"
	"testing"

	"github.com/glnreddy421/klew/v2/internal/model"
)

func TestNodeOOMKillOfAWorkerIsTiedToItsPod(t *testing.T) {
	api := model.PodSummary{Name: "api-1", Namespace: "ns", Node: "node-a", Containers: []model.ContainerStatus{{
		Name: "api", Ready: true, State: "running", Image: "python:3.12", LimitsMem: "1Gi", RequestsMem: "640Mi",
		Command: []string{"gunicorn", "app:app", "-w", "2"}}}}
	elsewhere := api
	elsewhere.Name, elsewhere.Node = "api-2", "node-b"
	web := model.PodSummary{Name: "web-1", Namespace: "ns", Node: "node-a", Containers: []model.ContainerStatus{{Name: "web", Image: "nginx:1.27"}}}
	b := model.EvidenceBundle{
		Pods: []model.PodSummary{api, elsewhere, web},
		NodeOOMEvents: []model.EventRecord{
			{Reason: "OOMKilling", Count: 3, InvolvedObject: model.ObjectRef{Kind: "Node", Name: "node-a"},
				Message: "Memory cgroup out of memory: Killed process 12263 (gunicorn) total-vm:1450000kB, anon-rss:1040000kB"},
			{Reason: "SystemOOM", InvolvedObject: model.ObjectRef{Kind: "Node", Name: "node-a"},
				Message: "System OOM encountered, victim process: postgres, pid: 991"},
		},
	}
	got := nodeOOMFindings(b)
	if len(got) != 1 || got[0].Object.Name != "api-1" || got[0].State != "ProcessOOMKilled" {
		t.Fatalf("findings = %+v", got)
	}
	all := strings.Join(got[0].Facts, " | ")
	for _, want := range []string{"node node-a's kernel OOM-killed process gunicorn (pid 12263) (3 times)", "memory limit 1Gi, request 640Mi", "may never show the spike"} {
		if !strings.Contains(all, want) {
			t.Errorf("missing %q in %s", want, all)
		}
	}
	// A container already reported as OOMKilled is not reported twice.
	b.Pods[0].Containers[0].LastReason = "OOMKilled"
	b.Pods[0].Containers[0].State = "waiting"
	b.Pods[0].Containers[0].Reason = "CrashLoopBackOff"
	b.Pods[0].Containers[0].Ready = false
	if got := nodeOOMFindings(b); len(got) != 0 {
		t.Fatalf("already OOMKilled pod reported again: %+v", got)
	}
}

func TestExit137WithoutOOMLabelIsExplained(t *testing.T) {
	c := model.ContainerStatus{Name: "worker", LastReason: "Error", LastExitCode: 137}
	facts := strings.Join(containerFacts(nil, c, "CrashLoopBackOff", nil), " | ")
	if !strings.Contains(facts, "exit 137 means it was killed with SIGKILL") || !strings.Contains(facts, "did not label it OOMKilled") {
		t.Fatalf("facts = %s", facts)
	}
	oom := model.ContainerStatus{Name: "api", LastReason: "OOMKilled", LastExitCode: 137, LimitsMem: "64Mi"}
	facts = strings.Join(containerFacts(nil, oom, "CrashLoopBackOff", nil), " | ")
	if !strings.Contains(facts, "memory limit 64Mi") || !strings.Contains(facts, "often miss a short spike") || strings.Contains(facts, "did not label") {
		t.Fatalf("OOM facts = %s", facts)
	}
}
