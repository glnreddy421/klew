package engine

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"k8s.io/apimachinery/pkg/labels"

	"github.com/glnreddy421/klew/v2/internal/model"
)

// RolloutDrainRule flags workloads that will drop requests whenever a pod
// stops (rollout, scale-in, node drain): Kubernetes sends SIGTERM and removes
// the pod from endpoints at the same time, and kube-proxy, ingress
// controllers and cloud load balancers take a few seconds to stop routing to
// it. It is advisory: nothing is failing now.
const RolloutDrainRule = "rollout-drain"

// defaultGracePeriod is what Kubernetes uses when a pod sets none.
const defaultGracePeriod = 30

func rolloutDrainFindings(b model.EvidenceBundle) []model.Finding {
	var out []model.Finding
	for _, r := range drainRisks(b) {
		out = append(out, model.Finding{
			Object:   model.ObjectRef{Kind: r.kind, Name: r.name, Namespace: b.Namespace},
			Severity: model.SeverityWarning, State: "RolloutDropsRequests", Facts: r.facts,
		})
	}
	return out
}

// drainRisk is a workload behind a Service whose pods drop requests when
// they stop.
type drainRisk struct {
	kind, name string
	services   []string
	grace      int64
	facts      []string
}

// drainWorkload is a rolled workload and the Services that route to it.
type drainWorkload struct {
	services []string
	pod      model.PodSummary
	targets  map[string]bool
}

// drainRisks lists the workloads whose serving containers have no preStop
// hook, or a preStop sleep that uses up the grace period, sorted by name.
func drainRisks(b model.EvidenceBundle) []drainRisk {
	byOwner := drainWorkloads(b)
	keys := make([]string, 0, len(byOwner))
	for k := range byOwner {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out []drainRisk
	for _, key := range keys {
		w := byOwner[key]
		grace := w.pod.GracePeriodSeconds
		if grace == 0 {
			grace = defaultGracePeriod
		}
		facts := drainFacts(servingContainers(w.pod, w.targets), w.services, grace)
		if len(facts) == 0 {
			continue
		}
		kind, name, _ := strings.Cut(key, "/")
		out = append(out, drainRisk{kind: kind, name: name, services: w.services, grace: grace, facts: facts})
	}
	return out
}

// drainWorkloads maps each Deployment, StatefulSet or DaemonSet that a
// Service selects to the Services and target ports that reach it.
func drainWorkloads(b model.EvidenceBundle) map[string]*drainWorkload {
	owners := newOwnerIndex(b)
	byOwner := map[string]*drainWorkload{}
	for _, svc := range b.Services {
		if svc.Selector == "" {
			continue
		}
		want, err := labels.ConvertSelectorToLabelsMap(svc.Selector)
		if err != nil {
			continue
		}
		sel := labels.SelectorFromSet(want)
		for _, p := range b.Pods {
			if p.DeleteBy != "" || !sel.Matches(labels.Set(p.Labels)) {
				continue
			}
			owner := owners.of(model.ObjectRef{Kind: "Pod", Name: p.Name})
			kind, _, _ := strings.Cut(owner, "/")
			if kind != "Deployment" && kind != "StatefulSet" && kind != "DaemonSet" {
				continue // bare pods and Jobs are not rolled
			}
			w := byOwner[owner]
			if w == nil {
				w = &drainWorkload{pod: p, targets: map[string]bool{}}
				byOwner[owner] = w
			}
			if !slices.Contains(w.services, svc.Name) {
				w.services = append(w.services, svc.Name)
			}
			for _, t := range svc.TargetPorts {
				w.targets[t] = true
			}
		}
	}
	return byOwner
}

func drainFacts(serving []model.ContainerStatus, services []string, grace int64) []string {
	var noHook, facts []string
	for _, c := range serving {
		switch {
		case c.PreStop == "":
			noHook = append(noHook, c.Name)
		case c.PreStopSleepSeconds > 0 && grace <= c.PreStopSleepSeconds:
			facts = append(facts, fmt.Sprintf("container %s's preStop %s uses up the %ds grace period, so it is killed (exit 137) before it can finish in-flight requests; set terminationGracePeriodSeconds above the sleep plus shutdown time", c.Name, c.PreStop, grace))
		}
	}
	if len(noHook) > 0 {
		facts = append([]string{fmt.Sprintf("Service %s routes to it and container %s has no preStop hook, so requests still routed to a stopping pod fail with 502/503 or resets during rollouts, scale-in and node drains",
			strings.Join(services, ", "), strings.Join(noHook, ", "))}, facts...)
		facts = append(facts, fmt.Sprintf("endpoints, ingress controllers and load balancers take a few seconds after SIGTERM to stop routing; a preStop sleep of 5-15s (lifecycle.preStop.sleep) covers that, within terminationGracePeriodSeconds (%ds)", grace))
	}
	return facts
}

// servingContainers are the pod's containers that receive Service traffic:
// those declaring a target port, or every app container when none declares
// one (a Service can target an undeclared port).
func servingContainers(p model.PodSummary, targets map[string]bool) []model.ContainerStatus {
	var app, matched []model.ContainerStatus
	for _, c := range p.Containers {
		if c.Init {
			continue
		}
		app = append(app, c)
		if declaresTarget(c, targets) {
			matched = append(matched, c)
		}
	}
	if len(matched) > 0 {
		return matched
	}
	return app
}

func declaresTarget(c model.ContainerStatus, targets map[string]bool) bool {
	for _, port := range c.Ports {
		if num, _, _ := strings.Cut(port, "/"); targets[num] {
			return true
		}
	}
	for _, named := range c.PortNames {
		if n, num, _ := strings.Cut(named, "="); targets[n] || targets[num] {
			return true
		}
	}
	return false
}
