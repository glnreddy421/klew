package engine

import (
	"strings"
	"testing"
	"time"

	"github.com/glnreddy421/klew/v2/internal/model"
)

func TestUnknownServiceHost(t *testing.T) {
	line := "ERROR failed to deliver audit record to http://auditlog.shop.svc.cluster.local/: wget: bad address 'auditlog.shop.svc.cluster.local'"
	b := model.EvidenceBundle{
		Namespace: "shop",
		Services:  []model.ServiceSummary{{Name: "audit-log", Namespace: "shop"}, {Name: "web", Namespace: "shop"}},
		Logs: []model.LogRecord{
			{PodName: "notifier-1", ContainerName: "notifier", Lines: []string{line, line, line, "INFO ok"}},
			// A host that exists, and one in another namespace, are not reported.
			{PodName: "api-1", ContainerName: "api", Lines: []string{
				"ERROR timeout calling web.shop.svc.cluster.local", "ERROR timeout calling web.shop.svc.cluster.local", "ERROR timeout calling web.shop.svc.cluster.local",
				"ERROR dial db.other.svc failed", "ERROR dial db.other.svc failed", "ERROR dial db.other.svc failed",
			}},
		},
	}
	got := unknownServiceHostFindings(b)
	if len(got) != 1 || got[0].Object.Name != "notifier-1" {
		t.Fatalf("findings = %+v", got)
	}
	if f := got[0].Facts[0]; !strings.Contains(f, "no Service named auditlog") || !strings.Contains(f, "closest Service is audit-log") {
		t.Fatalf("fact = %q", f)
	}
}

func TestUnknownServiceHostNeedsRepeatedErrors(t *testing.T) {
	b := model.EvidenceBundle{
		Namespace: "shop",
		Services:  []model.ServiceSummary{{Name: "web", Namespace: "shop"}},
		Logs: []model.LogRecord{{PodName: "a", ContainerName: "a", Lines: []string{
			"ERROR bad address cache.shop.svc", "INFO cache.shop.svc ok", "INFO cache.shop.svc ok",
		}}},
	}
	if got := unknownServiceHostFindings(b); len(got) != 0 {
		t.Fatalf("one error line should not count: %+v", got)
	}
}

func TestMissingKeyFactsListKeyNames(t *testing.T) {
	msg := `couldn't find key password in Secret holdout/ledger-db`
	got := keyListFacts(msg, []model.KeyList{{Kind: "Secret", Name: "ledger-db", Namespace: "holdout", Keys: []string{"host", "passwd", "username"}}})
	if len(got) != 1 || got[0] != "Secret ledger-db has keys host, passwd, username, not password (closest: passwd)" {
		t.Fatalf("facts = %q", got)
	}
	if keyListFacts(msg, nil) != nil {
		t.Fatal("no key list: no fact")
	}
}

func TestLastErrorPrefersPreviousRunsErrorLine(t *testing.T) {
	b := model.EvidenceBundle{
		Logs:         []model.LogRecord{{PodName: "p", ContainerName: "c", Lines: []string{"INFO starting"}}},
		PreviousLogs: []model.LogRecord{{PodName: "p", ContainerName: "c", Lines: []string{"INFO checking", "FATAL required_version file not found", "INFO bye"}}},
	}
	idx := newLogIndex(b)
	if got := idx.lastError("p", "c", true); got != "FATAL required_version file not found" {
		t.Fatalf("previous: %q", got)
	}
	if got := idx.lastError("p", "c", false); got != "INFO starting" {
		t.Fatalf("current, no error line: %q", got)
	}
}

func TestHygieneNeverNamesAProblemsState(t *testing.T) {
	b := model.EvidenceBundle{Pods: []model.PodSummary{{Name: "n-1", OwnerRefs: []model.ObjectRef{{Kind: "ReplicaSet", Name: "n-abc"}}}},
		ReplicaSets: []model.ReplicaSetSummary{{Name: "n-abc", DeploymentOwner: "n"}}}
	findings := []model.Finding{
		{Rule: "errors-while-ready", Object: model.ObjectRef{Kind: "Pod", Name: "n-1"}, Severity: model.SeverityWarning, State: "ErrorsWhileReady"},
		{Rule: "single-replica", Object: model.ObjectRef{Kind: "Deployment", Name: "n"}, Severity: model.SeverityWarning, State: "SingleReplica"},
	}
	for _, order := range [][]model.Finding{findings, {findings[1], findings[0]}} {
		got := BuildProblems(b, order)
		if len(got) != 1 || got[0].State != "ErrorsWhileReady" {
			t.Fatalf("problems = %+v", got)
		}
	}
}

func TestRepeatedLogLinesAreQuotedOnce(t *testing.T) {
	facts := []string{model.LogExcerptPrefix + "2026-11-04T19:43:00Z ERROR open /exports/a.csv: read-only file system"}
	if !repeatsLogFact(facts, model.LogExcerptPrefix+"2026-11-04T19:43:11Z ERROR open /exports/a.csv: read-only file system") {
		t.Fatal("same line, other timestamp: want a repeat")
	}
	if repeatsLogFact(facts, model.LogExcerptPrefix+"ERROR something else") {
		t.Fatal("different line: not a repeat")
	}
}

// A crash-looping pod caught Ready between restarts, after Kubernetes stopped
// repeating its probe events, is still reported.
func TestRestartLoopBetweenRestarts(t *testing.T) {
	now := time.Date(2026, 11, 26, 21, 0, 0, 0, time.UTC)
	last := now.Add(-40 * time.Second)
	old := model.TimestampFrom(now.Add(-2 * time.Hour))
	b := model.EvidenceBundle{
		CollectedAt: model.TimestampFrom(now),
		Pods: []model.PodSummary{{Name: "rl-1", Namespace: "shop", Phase: "Running", Ready: true,
			Containers: []model.ContainerStatus{{Name: "nginx", Ready: true, State: "running", RestartCount: 27,
				LastReason: "Completed", LastFinishedAt: model.TimestampPtrFrom(&last), LivenessProbe: "http-get :80/healthz"}}}},
		Events: []model.EventRecord{{Reason: "Unhealthy", Message: "Liveness probe failed: HTTP probe failed with statuscode: 404",
			InvolvedObject: model.ObjectRef{Kind: "Pod", Name: "rl-1"}, LastSeen: old}},
	}
	got := livenessFindings(b)
	if len(got) != 1 || got[0].State != "RestartLoop" {
		t.Fatalf("findings = %+v", got)
	}
	joined := strings.Join(got[0].Facts, " | ")
	for _, want := range []string{"restarted 27 times", "statuscode: 404", "last reported 2h0m0s ago"} {
		if !strings.Contains(joined, want) {
			t.Errorf("facts %q lack %q", joined, want)
		}
	}
	// An old restart is not a loop.
	long := now.Add(-3 * time.Hour)
	b.Pods[0].Containers[0].LastFinishedAt = model.TimestampPtrFrom(&long)
	if got := livenessFindings(b); len(got) != 0 {
		t.Fatalf("old restart reported: %+v", got)
	}
}
