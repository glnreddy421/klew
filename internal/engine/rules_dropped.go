package engine

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/glnreddy421/klew/v2/internal/model"
)

// requestErrorRe matches a client's report of a failed request: an HTTP 5xx
// from a proxy, a connection the server refused or dropped, or a timeout.
var requestErrorRe = regexp.MustCompile(`(?i)\b(502|503|504)\b|bad gateway|service unavailable|connection refused|connection reset|broken pipe|upstream connect error|no healthy upstream|unexpected eof|server closed|timed out|timeout`)

// stopLead is how long before a pod's Killing event its endpoint can already
// be gone; clocks and event timestamps are a little apart.
const stopLead = 2 * time.Second

// droppedRequestFindings links request errors to the drain risk: other pods
// in the namespace log failed requests to a drain-risk Service within the
// seconds after one of its pods stopped (rollout, scale-in, node drain).
func droppedRequestFindings(b model.EvidenceBundle) []model.Finding {
	var out []model.Finding
	for _, r := range drainRisks(b) {
		stops := podStopTimes(b, r)
		if len(stops) == 0 {
			continue
		}
		hits := requestErrorsAfterStops(b, r, stops)
		if hits.count == 0 {
			continue
		}
		pods := make([]string, 0, len(hits.pods))
		for p := range hits.pods {
			pods = append(pods, p)
		}
		sort.Strings(pods)
		f := model.Finding{
			Object:   model.ObjectRef{Kind: r.kind, Name: r.name, Namespace: b.Namespace},
			Severity: model.SeverityHigh, State: "RolloutDroppedRequests",
			Facts: []string{
				fmt.Sprintf("%d failed request(s) to Service %s in the logs of %s, within %ds after %s pods stopped (%d stop(s), last at %s)",
					hits.count, strings.Join(r.services, ", "), listNames(pods, 3), r.grace+5, r.name, len(stops), stops[len(stops)-1].UTC().Format("15:04:05")),
				"the stopping pod was still routed to: add a preStop sleep so it keeps serving while endpoints and proxies catch up",
			},
		}
		if hits.example != "" {
			f.Facts = append(f.Facts, model.LogExcerptPrefix+hits.example)
		}
		out = append(out, f)
	}
	return out
}

// podStopTimes returns when the workload's pods were told to stop: the
// kubelet's Killing events, oldest first.
func podStopTimes(b model.EvidenceBundle, r drainRisk) []time.Time {
	var out []time.Time
	for _, e := range b.Events {
		if e.Reason != "Killing" || e.InvolvedObject.Kind != "Pod" || !ownedPodName(r.kind, r.name, e.InvolvedObject.Name) {
			continue
		}
		if t := eventTime(e).Time(); !t.IsZero() {
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Before(out[j]) })
	return out
}

type requestErrors struct {
	count   int
	pods    map[string]bool
	example string
}

// requestErrorsAfterStops counts log lines of other pods that report a failed
// request naming one of the risk's Services, timed within a stop window.
func requestErrorsAfterStops(b model.EvidenceBundle, r drainRisk, stops []time.Time) requestErrors {
	mentions := serviceMentions(b, r.services)
	if mentions == nil {
		return requestErrors{}
	}
	window := time.Duration(r.grace+5) * time.Second
	hits := requestErrors{pods: map[string]bool{}}
	for _, lr := range append(append([]model.LogRecord{}, b.Logs...), b.PreviousLogs...) {
		if ownedPodName(r.kind, r.name, lr.PodName) {
			continue // the stopping pods' own shutdown lines say nothing about callers
		}
		for i, line := range lr.Lines {
			if i >= len(lr.Times) || lr.Times[i].IsZero() || !requestErrorRe.MatchString(line) || !mentions.MatchString(line) {
				continue
			}
			if !withinStop(lr.Times[i].Time(), stops, window) {
				continue
			}
			hits.count++
			hits.pods[lr.PodName] = true
			if hits.example == "" {
				hits.example = line
			}
		}
	}
	return hits
}

func withinStop(t time.Time, stops []time.Time, window time.Duration) bool {
	for _, s := range stops {
		if !t.Before(s.Add(-stopLead)) && !t.After(s.Add(window)) {
			return true
		}
	}
	return false
}

// serviceMentions matches a log line that names one of the Services as a
// host: name:port, a URL host, the namespace-qualified name or its ClusterIP.
// It is nil when none of the Services is in the bundle.
func serviceMentions(b model.EvidenceBundle, services []string) *regexp.Regexp {
	var alts []string
	for _, svc := range b.Services {
		if !containsString(services, svc.Name) {
			continue
		}
		n := regexp.QuoteMeta(svc.Name)
		alts = append(alts, `\b`+n+`(\.[a-z0-9.-]+)?:\d+`, `//`+n+`\b`, `\b`+n+`\.`+regexp.QuoteMeta(b.Namespace)+`\b`)
		if ip := svc.ClusterIP; ip != "" && ip != "None" {
			alts = append(alts, `\b`+regexp.QuoteMeta(ip)+`\b`)
		}
	}
	if len(alts) == 0 {
		return nil
	}
	return regexp.MustCompile(`(?i)` + strings.Join(alts, "|"))
}

// ownedPodName tells whether a pod name belongs to the workload, from the
// names its controller gives pods: <deployment>-<hash>-<suffix>,
// <statefulset>-<ordinal>, <daemonset>-<suffix>. Deleted pods are no longer in
// the bundle, so their name is all there is to go by.
func ownedPodName(kind, workload, pod string) bool {
	rest, ok := strings.CutPrefix(pod, workload+"-")
	if !ok || rest == "" {
		return false
	}
	parts := strings.Split(rest, "-")
	switch kind {
	case "Deployment":
		return len(parts) == 2 && parts[0] != "" && len(parts[1]) == 5
	case "StatefulSet":
		return len(parts) == 1 && strings.Trim(parts[0], "0123456789") == ""
	case "DaemonSet":
		return len(parts) == 1 && len(parts[0]) == 5
	}
	return false
}
