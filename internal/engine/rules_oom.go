package engine

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/glnreddy421/klew/v2/internal/model"
)

// A kernel OOM kill of a process inside a container does not always end the
// container: on cgroup v1, or with the kubelet's singleProcessOOMKill, only the
// largest process dies, and a supervisor (gunicorn, nginx, php-fpm) starts a
// new one. The pod shows no restart and no OOMKilled; only the node records
// the kill, as an OOMKilling event from node-problem-detector or SystemOOM
// from the kubelet.

// oomVictimRe takes the killed process from either event's message:
// "Killed process 12263 (gunicorn) total-vm:..." or
// "System OOM encountered, victim process: gunicorn, pid: 12263".
var oomVictimRe = regexp.MustCompile(`Killed process (\d+) \(([^)]+)\)|victim process: ([^,\s]+), pid: (\d+)`)

func oomVictim(msg string) (process, pid string) {
	m := oomVictimRe.FindStringSubmatch(msg)
	switch {
	case m == nil:
		return "", ""
	case m[2] != "":
		return m[2], m[1]
	default:
		return m[3], m[4]
	}
}

// nodeOOMFindings reports pods whose process the node's kernel OOM-killed while
// the container kept running. A kill is tied to a pod only when the killed
// process is named in one of its containers' command, args or image, on the
// same node, so an unrelated process is never pinned on a pod.
func nodeOOMFindings(b model.EvidenceBundle) []model.Finding {
	type hit struct {
		pod   model.PodSummary
		facts []string
	}
	hits := map[string]*hit{}
	var order []string
	for _, e := range b.NodeOOMEvents {
		process, pid := oomVictim(e.Message)
		if process == "" {
			continue
		}
		for _, p := range b.Pods {
			if p.Node != e.InvolvedObject.Name || containerOOMKilledBefore(p) {
				continue
			}
			c, ok := containerRunning(p, process)
			if !ok {
				continue
			}
			h := hits[p.Name]
			if h == nil {
				h = &hit{pod: p}
				hits[p.Name] = h
				order = append(order, p.Name)
			}
			when := ""
			if t := eventTime(e); !t.IsZero() {
				when = " at " + t.Time().UTC().Format("15:04:05")
			}
			count := ""
			if e.Count > 1 {
				count = fmt.Sprintf(" (%d times)", e.Count)
			}
			h.facts = append(h.facts, fmt.Sprintf("node %s's kernel OOM-killed process %s (pid %s)%s%s; container %s runs %s and kept running, so the pod shows no restart or OOMKilled",
				e.InvolvedObject.Name, process, pid, when, count, c.Name, process))
		}
	}
	var out []model.Finding
	for _, name := range order {
		h := hits[name]
		facts := h.facts
		for _, c := range h.pod.Containers {
			if !c.Init && c.LimitsMem != "" {
				facts = append(facts, fmt.Sprintf("container %s memory limit %s, request %s", c.Name, c.LimitsMem, orNone(c.RequestsMem)))
			}
		}
		facts = append(facts, "a child process (a worker) was killed and replaced: requests it was serving fail, while memory metrics, sampled every few seconds, may never show the spike")
		out = append(out, model.Finding{
			Object:   model.ObjectRef{Kind: "Pod", Name: h.pod.Name, Namespace: h.pod.Namespace},
			Severity: model.SeverityHigh, State: "ProcessOOMKilled", Facts: facts,
		})
	}
	return out
}

// containerRunning finds the container whose command, args or image names the
// process.
func containerRunning(p model.PodSummary, process string) (model.ContainerStatus, bool) {
	needle := strings.ToLower(process)
	for _, c := range p.Containers {
		if c.Init {
			continue
		}
		hay := strings.ToLower(strings.Join(append(append([]string{c.Image}, c.Command...), c.Args...), " "))
		if strings.Contains(hay, needle) {
			return c, true
		}
	}
	return model.ContainerStatus{}, false
}

// containerOOMKilledBefore is true when Kubernetes already reports an OOM kill
// for one of the pod's containers, now or on its last run.
func containerOOMKilledBefore(p model.PodSummary) bool {
	for _, c := range p.Containers {
		if c.LastReason == "OOMKilled" || c.Reason == "OOMKilled" {
			return true
		}
	}
	return podWasOOMKilled(p)
}
