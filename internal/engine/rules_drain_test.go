package engine

import (
	"testing"

	"github.com/glnreddy421/klew/v2/internal/model"
)

func drainBundle(pods ...model.PodSummary) model.EvidenceBundle {
	return model.EvidenceBundle{Namespace: "ns",
		ReplicaSets: []model.ReplicaSetSummary{{Name: "web-rs", DeploymentOwner: "web"}},
		Services:    []model.ServiceSummary{{Name: "web", Namespace: "ns", Selector: "app=web", TargetPorts: []string{"8080"}}},
		Pods:        pods,
	}
}

func webPod(name string, containers ...model.ContainerStatus) model.PodSummary {
	return model.PodSummary{Name: name, Namespace: "ns", Labels: map[string]string{"app": "web"},
		OwnerRefs: []model.ObjectRef{{Kind: "ReplicaSet", Name: "web-rs"}}, Containers: containers}
}

func TestRolloutDrainNoPreStop(t *testing.T) {
	b := drainBundle(
		webPod("web-1", model.ContainerStatus{Name: "app", Ports: []string{"8080/TCP"}},
			model.ContainerStatus{Name: "metrics", Ports: []string{"9090/TCP"}}),
		webPod("web-2", model.ContainerStatus{Name: "app", Ports: []string{"8080/TCP"}}),
	)
	got := rolloutDrainFindings(b)
	if len(got) != 1 || got[0].Object.Kind != "Deployment" || got[0].Object.Name != "web" || got[0].State != "RolloutDropsRequests" {
		t.Fatalf("findings = %+v", got)
	}
	// Only the container serving the Service's target port is named.
	if !hasFact(got[0], "Service web routes to it and container app has no preStop") || hasFact(got[0], "metrics") {
		t.Errorf("facts = %q", got[0].Facts)
	}
	if !hasFact(got[0], "terminationGracePeriodSeconds (30s)") {
		t.Errorf("default grace period missing: %q", got[0].Facts)
	}
}

func TestRolloutDrainPreStopAndGrace(t *testing.T) {
	ok := webPod("web-1", model.ContainerStatus{Name: "app", Ports: []string{"8080/TCP"}, PreStop: "sleep 10s", PreStopSleepSeconds: 10})
	if got := rolloutDrainFindings(drainBundle(ok)); len(got) != 0 {
		t.Fatalf("a pod with a preStop sleep inside its grace period was flagged: %+v", got)
	}
	short := ok
	short.GracePeriodSeconds = 10
	got := rolloutDrainFindings(drainBundle(short))
	if len(got) != 1 || !hasFact(got[0], "preStop sleep 10s uses up the 10s grace period") || hasFact(got[0], "no preStop") {
		t.Fatalf("short grace = %+v", got)
	}
	// An exec hook of unknown length is trusted.
	exec := webPod("web-1", model.ContainerStatus{Name: "app", PreStop: "exec /drain"})
	exec.GracePeriodSeconds = 5
	if got := rolloutDrainFindings(drainBundle(exec)); len(got) != 0 {
		t.Fatalf("exec hook flagged: %+v", got)
	}
}

func TestRolloutDrainSkips(t *testing.T) {
	bare := webPod("solo", model.ContainerStatus{Name: "app"})
	bare.OwnerRefs = nil
	deleting := webPod("web-1", model.ContainerStatus{Name: "app"})
	deleting.DeleteBy = "2026-12-17T12:00:00Z"
	if got := rolloutDrainFindings(drainBundle(bare, deleting)); len(got) != 0 {
		t.Fatalf("bare or deleted pods flagged: %+v", got)
	}
	b := drainBundle(webPod("web-1", model.ContainerStatus{Name: "app"}))
	b.Services[0].Selector = ""
	if got := rolloutDrainFindings(b); len(got) != 0 {
		t.Fatalf("pods behind no Service flagged: %+v", got)
	}
}

func TestRolloutDrainIsAdvisory(t *testing.T) {
	if !HygieneRule(RolloutDrainRule) {
		t.Fatal("rollout-drain is not advisory")
	}
	// An advisory problem never names the verdict, even with nothing leading.
	corr := Correlation{}
	leadWithWorstProblem(&corr, []model.Problem{
		{Object: "Deployment/web", Severity: model.SeverityWarning, State: "RolloutDropsRequests", Rules: []string{RolloutDrainRule}},
		{Object: "Pod/x", Severity: model.SeverityWarning, State: "PodStuckTerminating", Rules: []string{"stuck-deletion"}},
	})
	if corr.LeadingSignal != "PodStuckTerminating" {
		t.Fatalf("leading = %+v", corr)
	}
	only := Correlation{}
	leadWithWorstProblem(&only, []model.Problem{{Object: "Deployment/web", Severity: model.SeverityWarning, State: "RolloutDropsRequests", Rules: []string{RolloutDrainRule}}})
	if only.LeadingSignal != "" {
		t.Fatalf("advisory led the verdict: %+v", only)
	}
}
