package engine

import (
	"strings"
	"testing"
	"time"

	"github.com/glnreddy421/klew/v2/internal/model"
)

func TestHelmStuckAfterTenMinutes(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	b := model.EvidenceBundle{CollectedAt: model.TimestampFrom(now), HelmPending: []model.HelmReleaseState{
		{Name: "orders", Namespace: "shop", Revision: 3, Status: "pending-upgrade", Since: model.TimestampFrom(now.Add(-42 * time.Minute)),
			Chart: "orders 1.1.0", Description: "Preparing upgrade", LastDeployed: 2},
		{Name: "cart", Namespace: "shop", Revision: 5, Status: "pending-upgrade", Since: model.TimestampFrom(now.Add(-2 * time.Minute))},
	}}
	got := helmStuckFindings(b)
	if len(got) != 1 {
		t.Fatalf("findings = %+v", got)
	}
	f := got[0]
	if f.Object.Kind != "HelmRelease" || f.Object.Name != "orders" || f.State != "HelmReleaseStuck" || f.Severity != model.SeverityHigh {
		t.Fatalf("finding = %+v", f)
	}
	facts := strings.Join(f.Facts, " | ")
	for _, want := range []string{"revision 3 has been pending-upgrade for 42m", "another operation", "Helm: Preparing upgrade", "last deployed revision: 2; helm -n shop history orders"} {
		if !strings.Contains(facts, want) {
			t.Fatalf("facts missing %q: %s", want, facts)
		}
	}
}

func TestHelmStuckFirstInstall(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	b := model.EvidenceBundle{CollectedAt: model.TimestampFrom(now), HelmPending: []model.HelmReleaseState{
		{Name: "orders", Namespace: "shop", Revision: 1, Status: "pending-install", Since: model.TimestampFrom(now.Add(-time.Hour))},
	}}
	got := helmStuckFindings(b)
	if len(got) != 1 || !strings.Contains(strings.Join(got[0].Facts, " "), "no earlier deployed revision") {
		t.Fatalf("findings = %+v", got)
	}
}
