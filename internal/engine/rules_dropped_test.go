package engine

import (
	"testing"

	"github.com/glnreddy421/klew/v2/internal/model"
)

func droppedBundle(errorAt string) model.EvidenceBundle {
	b := drainBundle(webPod("web-rs-abcde", model.ContainerStatus{Name: "app", Ports: []string{"8080/TCP"}}))
	b.Services[0].ClusterIP = "10.96.0.15"
	b.Events = []model.EventRecord{{Reason: "Killing", Type: "Normal", Message: "Stopping container app",
		InvolvedObject: model.ObjectRef{Kind: "Pod", Name: "web-7d9f8c-x2k4q"}, Timestamp: "2026-12-18T12:00:00Z"}}
	b.Logs = []model.LogRecord{
		{PodName: "client-6b5d4-q8w2e", ContainerName: "app",
			Lines: []string{"GET http://web:8080/orders ok", "GET http://web:8080/orders failed: dial tcp 10.96.0.15:8080: connect: connection refused", "payment 502 from billing:9000"},
			Times: []model.Timestamp{"2026-12-18T11:59:50Z", model.Timestamp(errorAt), model.Timestamp(errorAt)}},
		// The stopping pod's own lines are ignored.
		{PodName: "web-7d9f8c-x2k4q", ContainerName: "app", Lines: []string{"connection reset by web:8080"}, Times: []model.Timestamp{model.Timestamp(errorAt)}},
	}
	return b
}

func TestDroppedRequestsAfterPodStop(t *testing.T) {
	got := droppedRequestFindings(droppedBundle("2026-12-18T12:00:01Z"))
	if len(got) != 1 || got[0].State != "RolloutDroppedRequests" || got[0].Severity != model.SeverityHigh || got[0].Object.Name != "web" {
		t.Fatalf("findings = %+v", got)
	}
	for _, want := range []string{"1 failed request(s) to Service web in the logs of client-6b5d4-q8w2e", "last at 12:00:00", "log: GET http://web:8080/orders failed"} {
		if !hasFact(got[0], want) {
			t.Errorf("missing %q in %q", want, got[0].Facts)
		}
	}
}

func TestDroppedRequestsNeedTiming(t *testing.T) {
	// An error long after the stop is not linked to it.
	if got := droppedRequestFindings(droppedBundle("2026-12-18T12:05:00Z")); len(got) != 0 {
		t.Fatalf("error 5 minutes later linked: %+v", got)
	}
	// Without a stop event there is nothing to line up with.
	b := droppedBundle("2026-12-18T12:00:01Z")
	b.Events = nil
	if got := droppedRequestFindings(b); len(got) != 0 {
		t.Fatalf("linked without a stop: %+v", got)
	}
	// A workload with a safe preStop is not a drain risk at all.
	b = droppedBundle("2026-12-18T12:00:01Z")
	b.Pods[0].Containers[0].PreStop, b.Pods[0].Containers[0].PreStopSleepSeconds = "sleep 10s", 10
	if got := droppedRequestFindings(b); len(got) != 0 {
		t.Fatalf("safe workload flagged: %+v", got)
	}
}

func TestOwnedPodName(t *testing.T) {
	for _, tc := range []struct {
		kind, workload, pod string
		want                bool
	}{
		{"Deployment", "web", "web-7d9f8c-x2k4q", true},
		{"Deployment", "web", "web-api-7d9f8c-x2k4q", false},
		{"StatefulSet", "db", "db-0", true},
		{"StatefulSet", "db", "db-backup-0", false},
		{"DaemonSet", "agent", "agent-x2k4q", true},
	} {
		if got := ownedPodName(tc.kind, tc.workload, tc.pod); got != tc.want {
			t.Errorf("ownedPodName(%s, %s, %s) = %v", tc.kind, tc.workload, tc.pod, got)
		}
	}
}

func TestDroppedRequestsLeadLogVerdict(t *testing.T) {
	problems := []model.Problem{
		{Object: "Deployment/client", Severity: model.SeverityWarning, State: "NoMemoryLimit", Facts: []string{"no memory limit: app"}},
		{Object: "Deployment/web", Severity: model.SeverityHigh, State: "RolloutDroppedRequests", Facts: []string{"2 failed request(s) to Service web"}},
	}
	corr := &Correlation{LeadingSignal: "Timeout logs", HypothesisLabel: "Dependency issue"}
	leadWithWorstProblem(corr, problems)
	if corr.LeadingSignal != "RolloutDroppedRequests" || corr.HypothesisLabel != "RolloutDroppedRequests on Deployment/web" {
		t.Fatalf("corr = %+v", corr)
	}
	// A specific, non-log lead is kept.
	corr = &Correlation{LeadingSignal: "OOMKilled", HypothesisLabel: "Memory limit exceeded"}
	leadWithWorstProblem(corr, problems)
	if corr.LeadingSignal != "OOMKilled" {
		t.Fatalf("OOM lead replaced: %+v", corr)
	}
}
