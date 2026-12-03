package engine

import (
	"fmt"
	"strings"

	"github.com/glnreddy421/klew/v2/internal/model"
)

// hpaTargetFindings reports a HorizontalPodAutoscaler whose scaleTargetRef
// names a workload that does not exist. It never scales anything, and the
// workload it was meant for runs unscaled, which looks healthy.
func hpaTargetFindings(b model.EvidenceBundle) []model.Finding {
	if len(b.HPAs) == 0 {
		return nil
	}
	have := map[string]bool{}
	byKind := map[string][]string{}
	for _, w := range b.Workloads {
		have[w.Kind+"/"+w.Name] = true
		byKind[w.Kind] = append(byKind[w.Kind], w.Name)
	}
	var out []model.Finding
	for _, h := range b.HPAs {
		target := h.TargetKind + "/" + h.TargetName
		if h.TargetName == "" || have[target] {
			continue
		}
		event := newestEventMessage(b, "HorizontalPodAutoscaler", h.Name)
		// Without the scaling failure event, only judge kinds Klew lists.
		if !strings.Contains(event, "FailedGetScale") && len(byKind[h.TargetKind]) == 0 {
			continue
		}
		fact := fmt.Sprintf("HPA %s targets %s, which does not exist", h.Name, target)
		if near := closestOrPrefix(h.TargetName, byKind[h.TargetKind]); near != "" {
			fact += fmt.Sprintf("; the closest %s is %s", h.TargetKind, near)
		}
		facts := []string{fact, "it scales nothing, so its intended workload runs at a fixed replica count"}
		if event != "" {
			facts = append(facts, event)
		}
		out = append(out, model.Finding{
			Object:   model.ObjectRef{Kind: "HorizontalPodAutoscaler", Name: h.Name, Namespace: h.Namespace},
			Severity: model.SeverityHigh, State: "TargetNotFound", Facts: facts,
		})
	}
	return out
}

// closestOrPrefix returns a name within two edits of s, else one that s
// starts with or that starts with s (ranker for ranker-v2).
func closestOrPrefix(s string, names []string) string {
	if near := closest(s, names); near != "" {
		return near
	}
	for _, n := range names {
		if strings.HasPrefix(s, n) || strings.HasPrefix(n, s) {
			return n
		}
	}
	return ""
}
