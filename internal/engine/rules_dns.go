package engine

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/glnreddy421/klew/v2/internal/model"
)

// A container that keeps failing to reach <name>.<namespace>.svc[.cluster.local]
// when this namespace has no Service called <name> is calling a name that
// cannot resolve: usually a typo in its config. unknownServiceHostFindings
// reports it with the closest Service name, so the cause is plain without
// opening the Deployment and the Services to compare them.

var serviceHostRe = regexp.MustCompile(`\b([a-z0-9]([-a-z0-9]*[a-z0-9])?)\.([a-z0-9]([-a-z0-9]*[a-z0-9])?)\.svc(\.cluster\.local)?\b`)

// minHostErrors keeps one stray line from counting.
const minHostErrors = 3

func unknownServiceHostFindings(b model.EvidenceBundle) []model.Finding {
	if b.Namespace == "" || len(b.Services) == 0 {
		return nil
	}
	services := map[string]bool{}
	var names []string
	for _, s := range b.Services {
		if s.Namespace == "" || s.Namespace == b.Namespace {
			services[s.Name] = true
			names = append(names, s.Name)
		}
	}
	sort.Strings(names)
	var out []model.Finding
	for _, lr := range b.Logs {
		counts := map[string]int{}
		for _, l := range lr.Lines {
			switch ClassifyLogSeverity(l) {
			case model.SeverityHigh, model.SeverityCritical:
			default:
				continue
			}
			for _, m := range serviceHostRe.FindAllStringSubmatch(strings.ToLower(l), -1) {
				if m[3] == b.Namespace && !services[m[1]] {
					counts[m[1]]++
				}
			}
		}
		for host, n := range counts {
			if n < minHostErrors {
				continue
			}
			fact := fmt.Sprintf("container %s keeps failing to reach %s.%s.svc, but namespace %s has no Service named %s",
				lr.ContainerName, host, b.Namespace, b.Namespace, host)
			if near := closest(host, names); near != "" {
				fact += fmt.Sprintf("; the closest Service is %s", near)
			}
			out = append(out, model.Finding{
				Object:   model.ObjectRef{Kind: "Pod", Name: lr.PodName, Namespace: b.Namespace},
				Severity: model.SeverityHigh, State: "UnknownServiceHost",
				Facts: []string{fact, fmt.Sprintf("%d of its recent error lines name that host", n)},
			})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Object.Name < out[j].Object.Name })
	return out
}
