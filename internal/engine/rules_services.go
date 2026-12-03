package engine

import (
	"fmt"
	"sort"
	"strings"

	"k8s.io/apimachinery/pkg/labels"

	"github.com/glnreddy421/klew/v2/internal/model"
)

// Two Service mistakes that leave endpoints looking healthy, so nothing in a
// pod's status shows them: traffic sent to a port no container listens on,
// and a selector that picks another app's pods.

// servicePortFindings reports a Service whose targetPort is not a port any of
// its pods declares: a number no container lists, or a port name no container
// uses (then the endpoints carry no port at all). Pods that declare no ports
// are not judged.
func servicePortFindings(b model.EvidenceBundle) []model.Finding {
	var out []model.Finding
	for _, svc := range b.Services {
		pods := selectedPods(b, svc)
		if len(pods) == 0 {
			continue
		}
		d := podPorts(pods)
		if len(d.numbers) == 0 {
			continue
		}
		for i, target := range svc.TargetPorts {
			port := target
			if i < len(svc.Ports) {
				port = svc.Ports[i]
			}
			if facts := targetPortFacts(svc.Name, port, target, d); facts != nil {
				out = append(out, model.Finding{
					Object:   model.ObjectRef{Kind: "Service", Name: svc.Name, Namespace: svc.Namespace},
					Severity: model.SeverityHigh, State: "TargetPortMismatch", Facts: facts,
				})
			}
		}
	}
	return out
}

// declaredPorts are the ports a Service's pods declare: numbers ("8080/TCP")
// and names ("web=8080").
type declaredPorts struct {
	numbers, names map[string]bool
	list, nameList []string
}

func podPorts(pods []model.PodSummary) declaredPorts {
	d := declaredPorts{numbers: map[string]bool{}, names: map[string]bool{}}
	for _, p := range pods {
		for _, c := range p.Containers {
			if c.Init {
				continue
			}
			for _, port := range c.Ports {
				if num := strings.SplitN(port, "/", 2)[0]; !d.numbers[num] {
					d.numbers[num] = true
					d.list = append(d.list, port)
				}
			}
			for _, pn := range c.PortNames {
				if name := strings.SplitN(pn, "=", 2)[0]; !d.names[name] {
					d.names[name] = true
					d.nameList = append(d.nameList, pn)
				}
			}
		}
	}
	sort.Strings(d.list)
	sort.Strings(d.nameList)
	return d
}

// targetPortFacts explains why target matches no declared port, or returns
// nil when it matches one.
func targetPortFacts(svc, port, target string, d declaredPorts) []string {
	if isNumber(target) {
		if d.numbers[target] {
			return nil
		}
		return []string{
			fmt.Sprintf("Service %s sends port %s to targetPort %s, but its pods declare only %s", svc, port, target, strings.Join(d.list, ", ")),
			"endpoints look ready, yet connections through the Service are refused",
		}
	}
	if d.names[target] {
		return nil
	}
	have := "no named ports"
	if len(d.nameList) > 0 {
		have = "only " + strings.Join(d.nameList, ", ")
	}
	facts := []string{
		fmt.Sprintf("Service %s sends port %s to the named targetPort %q, but no container of its pods has a port with that name; they declare %s", svc, port, target, have),
		"the endpoints have no port, so the Service routes no traffic even though its pods are Ready",
	}
	if c := closestOrPrefix(target, keysOf(d.names)); c != "" {
		facts = append(facts, fmt.Sprintf("closest port name: %q", c))
	}
	return facts
}

// serviceOwnerFindings reports a Service named like a workload whose selector
// picks none of that workload's pods but another workload's.
func serviceOwnerFindings(b model.EvidenceBundle) []model.Finding {
	owners := newOwnerIndex(b)
	byName := map[string]string{}
	for _, w := range b.Workloads {
		byName[w.Name] = w.Kind + "/" + w.Name
	}
	var out []model.Finding
	for _, svc := range b.Services {
		own, ok := byName[svc.Name]
		if !ok {
			continue
		}
		pods := selectedPods(b, svc)
		if len(pods) == 0 {
			continue
		}
		others := map[string]bool{}
		for _, p := range pods {
			o := owners.pod[p.Name]
			if o == own {
				others = nil
				break
			}
			others[o] = true
		}
		if len(others) == 0 {
			continue
		}
		var list []string
		for o := range others {
			list = append(list, o)
		}
		sort.Strings(list)
		out = append(out, model.Finding{
			Object:   model.ObjectRef{Kind: "Service", Name: svc.Name, Namespace: svc.Namespace},
			Severity: model.SeverityHigh, State: "SelectsOtherWorkload",
			Facts: []string{
				fmt.Sprintf("selector %s picks pods of %s, not of %s", svc.Selector, strings.Join(list, ", "), own),
				fmt.Sprintf("traffic for %s reaches the wrong app", svc.Name),
			},
		})
	}
	return out
}

func selectedPods(b model.EvidenceBundle, svc model.ServiceSummary) []model.PodSummary {
	if svc.Selector == "" {
		return nil
	}
	want, err := labels.ConvertSelectorToLabelsMap(svc.Selector)
	if err != nil {
		return nil
	}
	sel := labels.SelectorFromSet(want)
	var out []model.PodSummary
	for _, p := range b.Pods {
		if (svc.Namespace == "" || p.Namespace == "" || p.Namespace == svc.Namespace) && sel.Matches(labels.Set(p.Labels)) {
			out = append(out, p)
		}
	}
	return out
}

func isNumber(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func keysOf(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
