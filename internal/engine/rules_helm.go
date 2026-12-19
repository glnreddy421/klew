package engine

import (
	"fmt"
	"time"

	"github.com/glnreddy421/klew/v2/internal/model"
)

// helmStuckAfter: Helm's default --timeout is 5m, so a revision still pending
// after twice that has almost always lost the process that was running it.
const helmStuckAfter = 10 * time.Minute

// helmStuckFindings reports Helm releases whose latest revision has been
// pending-install, -upgrade or -rollback for longer than helmStuckAfter.
// Helm refuses every further install, upgrade or rollback of such a release
// ("another operation (install/upgrade/rollback) is in progress"), so fixes
// to the chart or its values never reach the cluster.
func helmStuckFindings(b model.EvidenceBundle) []model.Finding {
	now := b.CollectedAt.Time()
	if now.IsZero() {
		now = time.Now()
	}
	var out []model.Finding
	for _, r := range b.HelmPending {
		since := r.Since.Time()
		if since.IsZero() || now.Sub(since) < helmStuckAfter {
			continue
		}
		facts := []string{
			fmt.Sprintf("Helm release %s revision %d has been %s for %s", r.Name, r.Revision, r.Status, humanDur(now.Sub(since))),
			"Helm rejects every new install, upgrade or rollback of this release while it is pending (\"another operation (install/upgrade/rollback) is in progress\")",
			"a Helm run that was interrupted or timed out (killed, lost connection, CI job cancelled) leaves a release in this state",
		}
		if r.Chart != "" {
			facts = append(facts, "chart "+r.Chart)
		}
		if r.Description != "" {
			facts = append(facts, "Helm: "+r.Description)
		}
		if r.LastDeployed > 0 {
			facts = append(facts, fmt.Sprintf("last deployed revision: %d; helm -n %s history %s lists them", r.LastDeployed, r.Namespace, r.Name))
		} else {
			facts = append(facts, fmt.Sprintf("no earlier deployed revision; helm -n %s history %s lists them", r.Namespace, r.Name))
		}
		out = append(out, model.Finding{
			Object:   model.ObjectRef{Kind: "HelmRelease", Name: r.Name, Namespace: r.Namespace},
			Severity: model.SeverityHigh, State: "HelmReleaseStuck", Facts: facts,
		})
	}
	return out
}
