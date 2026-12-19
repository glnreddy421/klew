package engine

import (
	"testing"

	"github.com/glnreddy421/klew/v2/internal/model"
)

func cpuBundle(usageM int64, limit, request string) model.EvidenceBundle {
	return model.EvidenceBundle{Namespace: "ns",
		Pods: []model.PodSummary{{Name: "api-1", Namespace: "ns", Ready: true, Phase: "Running",
			Containers: []model.ContainerStatus{
				{Name: "api", Ready: true, State: "running", LimitsCPU: limit, RequestsCPU: request},
				{Name: "proxy", Ready: true, State: "running"},
			}}},
		Metrics: model.MetricsSummary{Available: true, Containers: []model.ContainerUsage{
			{Pod: "api-1", Container: "api", CPUUsageM: usageM, Window: "14.6s"},
			{Pod: "api-1", Container: "proxy", CPUUsageM: 900},
		}},
	}
}

func TestCPUThrottled(t *testing.T) {
	got := cpuThrottlingFindings(cpuBundle(480, "500m", "100m"))
	if len(got) != 1 || got[0].State != "CPUThrottled" || got[0].Severity != model.SeverityWarning {
		t.Fatalf("findings = %+v", got)
	}
	for _, want := range []string{"container api averages 480m CPU over 15s against its 500m limit (96%)", "it requests 100m"} {
		if !hasFact(got[0], want) {
			t.Errorf("missing %q in %q", want, got[0].Facts)
		}
	}
}

func TestCPUThrottledWithProbeTimeouts(t *testing.T) {
	b := cpuBundle(1000, "1", "")
	b.Events = []model.EventRecord{
		podEvent("api-1", "Unhealthy", `Readiness probe failed: Get "http://10.0.0.5:8080/ready": context deadline exceeded (Client.Timeout exceeded while awaiting headers)`),
		podEvent("api-1", "Unhealthy", "Readiness probe failed: HTTP probe failed with statuscode: 503"),
	}
	b.Events[0].Timestamp = "2026-12-17T12:00:00Z"
	b.Events[1].Timestamp = "2026-12-17T12:00:05Z"
	got := cpuThrottlingFindings(b)
	if len(got) != 1 || got[0].Severity != model.SeverityHigh || !hasFact(got[0], "probes are timing out") || !hasFact(got[0], "context deadline exceeded") {
		t.Fatalf("findings = %+v", got)
	}
}

func TestCPUNotThrottled(t *testing.T) {
	if got := cpuThrottlingFindings(cpuBundle(400, "500m", "")); len(got) != 0 {
		t.Fatalf("80%% of the limit judged throttled: %+v", got)
	}
	b := cpuBundle(480, "500m", "")
	b.Metrics.Available = false
	if got := cpuThrottlingFindings(b); len(got) != 0 {
		t.Fatalf("judged without metrics: %+v", got)
	}
}
