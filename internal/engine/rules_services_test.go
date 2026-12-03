package engine

import (
	"strings"
	"testing"
	"time"

	"github.com/glnreddy421/klew/v2/internal/model"
)

func podOf(name, app, rs string, ports ...string) model.PodSummary {
	return model.PodSummary{Name: name, Namespace: "ns", Labels: map[string]string{"app": app},
		OwnerRefs:  []model.ObjectRef{{Kind: "ReplicaSet", Name: rs}},
		Containers: []model.ContainerStatus{{Name: app, Ready: true, State: "running", Ports: ports}}}
}

func TestServiceTargetPortMismatch(t *testing.T) {
	b := model.EvidenceBundle{
		Pods: []model.PodSummary{podOf("inv-1", "inventory", "inv-rs", "8080/TCP")},
		Services: []model.ServiceSummary{
			{Name: "inventory", Namespace: "ns", Selector: "app=inventory", Ports: []string{"80/TCP"}, TargetPorts: []string{"9090"}},
			{Name: "ok", Namespace: "ns", Selector: "app=inventory", Ports: []string{"80/TCP"}, TargetPorts: []string{"8080"}},
			{Name: "named", Namespace: "ns", Selector: "app=inventory", Ports: []string{"80/TCP"}, TargetPorts: []string{"http"}},
		},
	}
	got := servicePortFindings(b)
	if len(got) != 2 || got[0].Object.Name != "inventory" || !strings.Contains(got[0].Facts[0], "targetPort 9090, but its pods declare only 8080/TCP") {
		t.Fatalf("findings = %+v", got)
	}
	// A named targetPort no container uses leaves the endpoints portless.
	if got[1].Object.Name != "named" || !strings.Contains(got[1].Facts[0], `named targetPort "http", but no container`) {
		t.Fatalf("named finding = %+v", got[1])
	}
	b.Pods[0].Containers[0].PortNames = []string{"web=8080"}
	if got := servicePortFindings(b); len(got) != 2 || !strings.Contains(got[1].Facts[0], "they declare only web=8080") {
		t.Fatalf("named finding with other names = %+v", got)
	}
	b.Pods[0].Containers[0].PortNames = []string{"http=8080"}
	if got := servicePortFindings(b); len(got) != 1 {
		t.Fatalf("matching port name judged: %+v", got)
	}
	// Pods that declare no ports are not judged.
	b.Pods[0].Containers[0].Ports = nil
	if got := servicePortFindings(b); len(got) != 0 {
		t.Fatalf("undeclared ports judged: %+v", got)
	}
}

func TestServiceSelectsOtherWorkload(t *testing.T) {
	b := model.EvidenceBundle{
		Workloads:   []model.WorkloadSummary{{Kind: "Deployment", Name: "thumbnails"}, {Kind: "Deployment", Name: "catalog"}},
		ReplicaSets: []model.ReplicaSetSummary{{Name: "th-rs", DeploymentOwner: "thumbnails"}, {Name: "ca-rs", DeploymentOwner: "catalog"}},
		Pods:        []model.PodSummary{podOf("th-1", "thumbnails", "th-rs"), podOf("ca-1", "catalog", "ca-rs")},
		Services: []model.ServiceSummary{
			{Name: "thumbnails", Namespace: "ns", Selector: "app=catalog"},
			{Name: "catalog", Namespace: "ns", Selector: "app=catalog"},
		},
	}
	got := serviceOwnerFindings(b)
	if len(got) != 1 || got[0].Object.Name != "thumbnails" || !strings.Contains(got[0].Facts[0], "picks pods of Deployment/catalog, not of Deployment/thumbnails") {
		t.Fatalf("findings = %+v", got)
	}
}

func TestRuntimeStartErrorIsQuoted(t *testing.T) {
	msg := `failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/transcode": stat /app/transcode: no such file or directory`
	if got := runtimeStartError(msg); got != `exec: "/app/transcode": stat /app/transcode: no such file or directory` {
		t.Fatalf("got %q", got)
	}
	facts := containerFacts(nil, model.ContainerStatus{Name: "t", LastReason: "StartError", LastExitCode: 128, LastMessage: msg}, "CrashLoopBackOff", nil)
	if !strings.Contains(strings.Join(facts, "|"), "the runtime could not start it: exec:") {
		t.Fatalf("facts = %q", facts)
	}
}

func TestRunningInitContainerSaysWhatItWaitsFor(t *testing.T) {
	p := model.PodSummary{Name: "d-1", Namespace: "ns", Phase: "Pending",
		Containers: []model.ContainerStatus{
			{Name: "wait-for-queue", Init: true, State: "running"},
			{Name: "app", State: "waiting", Reason: "PodInitializing"},
		}}
	b := model.EvidenceBundle{Pods: []model.PodSummary{p},
		Logs: []model.LogRecord{{PodName: "d-1", ContainerName: "wait-for-queue", Lines: []string{"nslookup: can't resolve 'rabbitmq'", "waiting for rabbitmq"}}}}
	_, _, facts := podProblem(p, nil, newLogIndex(b), nil)
	if !strings.Contains(strings.Join(facts, "|"), model.LogExcerptPrefix+"nslookup: can't resolve 'rabbitmq'") &&
		!strings.Contains(strings.Join(facts, "|"), model.LogExcerptPrefix+"waiting for rabbitmq") {
		t.Fatalf("facts = %q", facts)
	}
}

func TestJobRefusedPodsIsReported(t *testing.T) {
	now := time.Date(2026, 11, 26, 21, 0, 0, 0, time.UTC)
	b := model.EvidenceBundle{
		CollectedAt: model.TimestampFrom(now),
		Jobs:        []model.JobSummary{{Name: "nightly-1", Namespace: "ns"}},
		Events: []model.EventRecord{{Reason: "FailedCreate", Message: `pods "nightly-1-x" is forbidden: exceeded quota: pod-budget`,
			InvolvedObject: model.ObjectRef{Kind: "Job", Name: "nightly-1"}, LastSeen: model.TimestampFrom(now.Add(-time.Minute))}},
	}
	got := jobFindings(b)
	if len(got) != 1 || got[0].State != "PodCreationRejected" || !strings.Contains(got[0].Facts[0], "exceeded quota") {
		t.Fatalf("findings = %+v", got)
	}
}

func TestRecoveryAfterBackoff(t *testing.T) {
	var lines []string
	for i := 0; i < 20; i++ {
		lines = append(lines, "ERROR purge rate limited (429), backing off", "INFO purge completed after backoff")
	}
	p, lr := readyPodWithLogs(lines)
	if _, ok := erroringContainer(p, lr); ok {
		t.Fatal("errors that recover after backoff must not be reported")
	}
}

func TestHPATargetMissing(t *testing.T) {
	b := model.EvidenceBundle{
		Workloads: []model.WorkloadSummary{{Kind: "Deployment", Name: "ranker"}},
		HPAs: []model.HPASummary{
			{Name: "ranker", Namespace: "ns", TargetKind: "Deployment", TargetName: "ranker-v2"},
			{Name: "ok", Namespace: "ns", TargetKind: "Deployment", TargetName: "ranker"},
		},
	}
	got := hpaTargetFindings(b)
	if len(got) != 1 || !strings.Contains(got[0].Facts[0], "targets Deployment/ranker-v2, which does not exist; the closest Deployment is ranker") {
		t.Fatalf("findings = %+v", got)
	}
}

func TestMountFailureExplainsContainerCreating(t *testing.T) {
	ev := []model.EventRecord{{Reason: "FailedMount", Message: `MountVolume.SetUp failed for volume "creds" : secret "smtp-credentials" not found`}}
	facts := containerFacts(ev, model.ContainerStatus{Name: "m", State: "waiting", Reason: "ContainerCreating"}, "ContainerCreating", nil)
	if len(facts) != 1 || !strings.Contains(facts[0], `secret "smtp-credentials" not found`) {
		t.Fatalf("facts = %q", facts)
	}
}

func TestLastErrorPrefersTheLineThatSaysWhatWentWrong(t *testing.T) {
	b := model.EvidenceBundle{PreviousLogs: []model.LogRecord{{PodName: "q", ContainerName: "q", Lines: []string{
		"query-api: unknown flag: --shards", "usage: query-api [--port N] [--replicas N]"}}}}
	if got := newLogIndex(b).lastError("q", "q", true); got != "query-api: unknown flag: --shards" {
		t.Fatalf("got %q", got)
	}
}

func TestServiceForScaledToZeroWorkload(t *testing.T) {
	b := model.EvidenceBundle{
		Permissions: []model.PermissionCheck{{Resource: "endpointslices", Verb: "list", Allowed: true}},
		Workloads:   []model.WorkloadSummary{{Kind: "Deployment", Name: "templates", Replicas: 0, Selector: "app=templates"}},
		Services:    []model.ServiceSummary{{Name: "templates", Namespace: "ns", Selector: "app=templates"}},
	}
	got := serviceSelectorFindings(b)
	if len(got) != 1 || !strings.Contains(strings.Join(got[0].Facts, "|"), "Deployment/templates is scaled to 0 replicas") {
		t.Fatalf("findings = %+v", got)
	}
}
