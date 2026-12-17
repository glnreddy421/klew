package engine

import (
	"fmt"
	"strings"
	"time"

	"k8s.io/apimachinery/pkg/api/resource"

	"github.com/glnreddy421/klew/v2/internal/model"
)

// cpuThrottleRatio is the share of its CPU limit a container must average
// before Klew calls it throttled. metrics-server averages over a window
// (often 15s), and the kernel enforces the limit per 100ms period, so an
// average this close to the limit means the quota runs out in most periods.
const cpuThrottleRatio = 0.9

// cpuThrottlingFindings reports containers whose CPU use sits at their limit.
// The kernel then throttles them: requests slow down and probes time out,
// with no restart and no error to show for it.
func cpuThrottlingFindings(b model.EvidenceBundle) []model.Finding {
	if !b.Metrics.Available || len(b.Metrics.Containers) == 0 {
		return nil
	}
	usage := map[string]model.ContainerUsage{}
	for _, u := range b.Metrics.Containers {
		usage[u.Pod+"/"+u.Container] = u
	}
	events := eventsByPod(b)
	var out []model.Finding
	for _, p := range b.Pods {
		if p.DeleteBy != "" {
			continue
		}
		timeouts := probeTimeouts(events[p.Name])
		for _, c := range p.Containers {
			if c.Init || c.LimitsCPU == "" {
				continue
			}
			u, ok := usage[p.Name+"/"+c.Name]
			limit := cpuMilli(c.LimitsCPU)
			if !ok || limit <= 0 || float64(u.CPUUsageM) < cpuThrottleRatio*float64(limit) {
				continue
			}
			window := ""
			if d, err := time.ParseDuration(u.Window); err == nil && d >= time.Second {
				window = " over " + d.Round(time.Second).String()
			}
			f := model.Finding{
				Object:   model.ObjectRef{Kind: "Pod", Name: p.Name, Namespace: p.Namespace},
				Severity: model.SeverityWarning, State: "CPUThrottled",
				Facts: []string{fmt.Sprintf("container %s averages %dm CPU%s against its %s limit (%d%%), so the kernel throttles it whenever a 100ms quota runs out: requests slow down and probes can time out without a restart",
					c.Name, u.CPUUsageM, window, c.LimitsCPU, u.CPUUsageM*100/limit)},
			}
			if c.RequestsCPU != "" && c.RequestsCPU != c.LimitsCPU {
				f.Facts = append(f.Facts, fmt.Sprintf("it requests %s; raise or remove the CPU limit (requests still share CPU fairly), or give it more replicas", c.RequestsCPU))
			} else {
				f.Facts = append(f.Facts, "raise or remove the CPU limit (requests still share CPU fairly), or give it more replicas")
			}
			if timeouts != "" {
				f.Severity = model.SeverityHigh
				f.Facts = append(f.Facts, "its probes are timing out, a typical effect of throttling: "+timeouts)
			}
			out = append(out, f)
		}
	}
	return out
}

// probeTimeouts returns the newest probe failure that timed out, if any.
func probeTimeouts(events []model.EventRecord) string {
	var msg string
	var newest model.Timestamp
	for _, e := range events {
		if e.Reason != "Unhealthy" {
			continue
		}
		m := strings.ToLower(e.Message)
		if !strings.Contains(m, "timeout") && !strings.Contains(m, "deadline exceeded") && !strings.Contains(m, "timed out") {
			continue
		}
		if t := eventTime(e); msg == "" || t.After(newest) {
			msg, newest = e.Message, t
		}
	}
	return msg
}

func cpuMilli(s string) int64 {
	q, err := resource.ParseQuantity(s)
	if err != nil {
		return 0
	}
	return q.MilliValue()
}
