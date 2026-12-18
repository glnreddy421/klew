package engine

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"k8s.io/apimachinery/pkg/labels"

	"github.com/glnreddy421/klew/v2/internal/model"
)

// Finding rules. Each reports what is wrong with one object and the spec and
// status facts behind it. Container termination messages are left out: they
// can hold application log text, which callers gate separately.

// podStateFindings reports every unready pod, worst first.
func podStateFindings(b model.EvidenceBundle) []model.Finding {
	pods := make([]model.PodSummary, 0, len(b.Pods))
	for _, p := range b.Pods {
		// A deleted pod is going away, not failing: its containers exit as
		// it shuts down. The stuck-deletion rule reports one that lingers.
		if p.DeleteBy != "" {
			continue
		}
		if PodCountsAsUnready(p) {
			pods = append(pods, p)
		}
	}
	sort.SliceStable(pods, func(i, j int) bool { return pods[i].RestartCount > pods[j].RestartCount })
	out := make([]model.Finding, 0, len(pods))
	events := eventsByPod(b)
	logs := newLogIndex(b)
	for _, p := range pods {
		state, sev, facts := podProblem(p, events[p.Name], logs, b.KeyLists)
		out = append(out, model.Finding{
			Object:   model.ObjectRef{Kind: "Pod", Name: p.Name, Namespace: p.Namespace},
			Severity: sev, State: state, Facts: facts,
		})
	}
	return out
}

// podProblem names a pod's state and the facts a person would check first.
func podProblem(p model.PodSummary, events []model.EventRecord, logs logIndex, keyLists []model.KeyList) (string, model.Severity, []string) {
	var facts []string
	add := func(format string, args ...any) { facts = append(facts, fmt.Sprintf(format, args...)) }
	if p.Unschedulable != "" {
		add("%s", p.Unschedulable)
		if p.NodeSelector != "" && strings.Contains(p.Unschedulable, "selector") {
			add("the pod requires nodes labelled %s (nodeSelector)", p.NodeSelector)
		}
		for _, c := range p.Containers {
			if c.RequestsCPU != "" || c.RequestsMem != "" {
				add("container %s requests cpu %s, memory %s", c.Name, orNone(c.RequestsCPU), orNone(c.RequestsMem))
			}
		}
		return "Unschedulable", model.SeverityCritical, facts
	}
	if p.Reason == "Evicted" {
		// The memory rule explains a node-pressure eviction; any other
		// eviction message is shown as it is.
		if p.Message != "" && !evictedResourceRe.MatchString(p.Message) {
			add("%s", p.Message)
		}
		return "Evicted", model.SeverityWarning, facts
	}
	if strings.EqualFold(p.Phase, "Failed") {
		for _, c := range p.Containers {
			if c.State == "terminated" && c.ExitCode != 0 {
				add("container %s exited %d (%s)", c.Name, c.ExitCode, orNone(c.Reason))
				facts = append(facts, exitFacts(c)...)
				if line := logs.lastError(p.Name, c.Name, false); line != "" {
					facts = append(facts, model.LogExcerptPrefix+line)
				}
			}
		}
		return "Failed", model.SeverityHigh, facts
	}
	for _, c := range p.Containers {
		if c.Ready {
			continue
		}
		state, sev := containerState(c, p.Phase)
		facts = append(facts, containerFacts(events, c, state, keyLists)...)
		// The log line a container died with says why, so nobody has to
		// open the logs to confirm it. A running init container that holds
		// the pod back is usually waiting for something: its last line says
		// what.
		if c.LastReason != "" || c.State == "terminated" || (c.Init && c.State == "running") {
			if line := logs.lastError(p.Name, c.Name, c.State != "terminated" && !c.Init); line != "" {
				facts = append(facts, model.LogExcerptPrefix+line)
			}
		}
		return state, sev, facts
	}
	return orNone(p.Phase), model.SeverityWarning, facts
}

// containerFacts lists what explains a not-ready container's state.
func containerFacts(events []model.EventRecord, c model.ContainerStatus, state string, keyLists []model.KeyList) []string {
	var facts []string
	add := func(format string, args ...any) { facts = append(facts, fmt.Sprintf(format, args...)) }
	if c.LastReason != "" {
		add("container %s last exited %d (%s)", containerLabel(c), c.LastExitCode, c.LastReason)
		if msg := runtimeStartError(c.LastMessage); msg != "" {
			add("the runtime could not start it: %s", msg)
		}
		if c.LastReason == "OOMKilled" {
			if c.LimitsMem != "" {
				add("memory limit %s, request %s", c.LimitsMem, orNone(c.RequestsMem))
			}
			add("the kernel killed it at the memory limit; memory metrics are sampled every few seconds and often miss a short spike, so a graph peaking below the limit does not rule this out")
		} else if c.LastExitCode == 137 {
			add("exit 137 means it was killed with SIGKILL, not that it failed on its own; Kubernetes did not label it OOMKilled, so the kill came from a liveness probe or shutdown that outlasted its grace period, an eviction, another process (e.g. a supervisor or watchdog), or an OOM kill the runtime did not attribute")
		}
	}
	if msg := probeFailure(events, "Liveness"); msg != "" && c.LivenessProbe != "" {
		add("restarted by its liveness probe %s: %s", c.LivenessProbe, msg)
	}
	switch {
	case strings.Contains(state, "ImagePull") || strings.HasSuffix(state, "ErrImagePull") || strings.HasSuffix(state, "InvalidImageName"):
		add("image %s", c.Image)
	case state == "NotReady":
		if c.ReadinessProbe != "" {
			add("readiness probe %s", c.ReadinessProbe)
		}
		if msg := probeFailure(events, "Readiness"); msg != "" {
			add("%s", msg)
		}
		if len(c.Ports) > 0 {
			add("declared ports %s", strings.Join(c.Ports, ", "))
		}
	case state == "ContainerCreating" || state == "PodInitializing":
		if msg := newestReasonMessage(events, "FailedMount", "FailedAttachVolume"); msg != "" {
			add("%s", msg)
		}
	case strings.HasSuffix(state, "CreateContainerConfigError") && c.Message != "":
		add("%s", c.Message)
		facts = append(facts, keyListFacts(c.Message, keyLists)...)
	}
	if c.LastReason != "" {
		facts = append(facts, exitFacts(c)...)
	}
	return facts
}

var missingKeyMsg = regexp.MustCompile(`couldn't find key (\S+) in (Secret|ConfigMap) ([^/\s]+)/([^\s"]+)`)

// keyListFacts names the keys the Secret or ConfigMap does have when a
// container names one it lacks, e.g. "Secret ledger-db has keys host, passwd,
// username". Only key names are known; values are never read.
func keyListFacts(msg string, lists []model.KeyList) []string {
	m := missingKeyMsg.FindStringSubmatch(msg)
	if m == nil {
		return nil
	}
	for _, l := range lists {
		if l.Kind != m[2] || l.Namespace != m[3] || l.Name != m[4] {
			continue
		}
		if len(l.Keys) == 0 {
			return []string{fmt.Sprintf("%s %s has no keys", l.Kind, l.Name)}
		}
		f := fmt.Sprintf("%s %s has keys %s, not %s", l.Kind, l.Name, strings.Join(l.Keys, ", "), m[1])
		if near := closest(m[1], l.Keys); near != "" {
			f += fmt.Sprintf(" (closest: %s)", near)
		}
		return []string{f}
	}
	return nil
}

// execErrRe finds the useful tail of a runtime start error, e.g.
// `exec: "/app/run": stat /app/run: no such file or directory`.
var execErrRe = regexp.MustCompile(`exec: .*|executable file not found.*|permission denied.*`)

// runtimeStartError shortens a container runtime's start error to the part
// that names the cause.
func runtimeStartError(msg string) string {
	msg = strings.TrimSpace(msg)
	if msg == "" {
		return ""
	}
	if m := execErrRe.FindString(msg); m != "" {
		msg = m
	}
	return truncateRunes(msg, 240)
}

// exitFacts are the container settings that most often explain an exit: what
// is mounted, and whether the root filesystem is read-only.
func exitFacts(c model.ContainerStatus) []string {
	var facts []string
	if len(c.Mounts) > 0 {
		facts = append(facts, "mounts "+strings.Join(c.Mounts, ", "))
	} else {
		facts = append(facts, "no volume mounts")
	}
	if c.ReadOnlyRootFS {
		facts = append(facts, "root filesystem is read-only (readOnlyRootFilesystem: true)")
	}
	return facts
}

// errorWordRe matches lines that say something went wrong without a log
// level, e.g. "query-api: unknown flag: --shards".
var errorWordRe = regexp.MustCompile(`(?i)\b(unknown|invalid|cannot|can't|could not|couldn't|unable|not found|no such|denied|refused|missing|failed|failure|panic|fatal|error)\b`)

// logIndex finds a container's collected log lines.
type logIndex map[string]model.LogRecord

func newLogIndex(b model.EvidenceBundle) logIndex {
	idx := logIndex{}
	key := func(r model.LogRecord) string {
		return fmt.Sprintf("%s/%s/%t", r.PodName, r.ContainerName, r.Previous)
	}
	for _, r := range b.Logs {
		idx[key(r)] = r
	}
	for _, r := range b.PreviousLogs {
		r.Previous = true
		idx[key(r)] = r
	}
	return idx
}

// lastError returns the last error line a container logged, preferring its
// previous (crashed) run when asked, else the last line it logged at all.
func (idx logIndex) lastError(pod, container string, previous bool) string {
	order := []bool{false}
	if previous {
		order = []bool{true, false}
	}
	for _, prev := range order {
		r, ok := idx[fmt.Sprintf("%s/%s/%t", pod, container, prev)]
		if !ok {
			continue
		}
		last, wordy := "", ""
		for i := len(r.Lines) - 1; i >= 0; i-- {
			l := strings.TrimSpace(r.Lines[i])
			if l == "" {
				continue
			}
			if last == "" {
				last = l
			}
			switch ClassifyLogSeverity(l) {
			case model.SeverityHigh, model.SeverityCritical:
				return truncateRunes(l, maxLogExcerpt)
			}
			if wordy == "" && errorWordRe.MatchString(l) {
				wordy = l
			}
		}
		// A line that says what went wrong ("unknown flag", "invalid …")
		// beats whatever was printed after it, such as a usage line.
		if wordy != "" {
			return truncateRunes(wordy, maxLogExcerpt)
		}
		if last != "" {
			return truncateRunes(last, maxLogExcerpt)
		}
	}
	return ""
}

// containerState names a not-ready container's state; init containers get an
// "Init:" prefix, as kubectl shows them.
func containerState(c model.ContainerStatus, phase string) (string, model.Severity) {
	state, sev := orNone(phase), model.SeverityWarning
	switch {
	case c.State == "waiting" && c.Reason != "":
		state = c.Reason
		if isFailureReason(strings.ToLower(c.Reason)) {
			sev = model.SeverityCritical
		}
	case c.State == "terminated":
		state, sev = orNone(c.Reason), model.SeverityHigh
	case c.State == "running":
		state, sev = "NotReady", model.SeverityHigh
	}
	if c.Init {
		state = "Init:" + state
	}
	return state, sev
}

func containerLabel(c model.ContainerStatus) string {
	if c.Init {
		return c.Name + " (init)"
	}
	return c.Name
}

// currentEventWindow bounds the events rules treat as describing the present.
const currentEventWindow = time.Hour

// currentEvent reports whether e is a live event seen within the hour before
// the snapshot. Events recorded from history describe the past: a probe that
// failed yesterday, or a CronJob run that has since recovered.
func currentEvent(b model.EvidenceBundle, e model.EventRecord) bool {
	if e.Recorded {
		return false
	}
	if b.CollectedAt.IsZero() {
		return true
	}
	t := eventTime(e)
	return t.IsZero() || !t.Before(model.TimestampFrom(b.CollectedAt.Time().Add(-currentEventWindow)))
}

// eventsByPod indexes the bundle's current events by the pod they are about.
func eventsByPod(b model.EvidenceBundle) map[string][]model.EventRecord {
	out := map[string][]model.EventRecord{}
	for _, e := range b.Events {
		if !currentEvent(b, e) {
			continue
		}
		if e.InvolvedObject.Kind == "Pod" || e.InvolvedObject.Kind == "" {
			out[e.InvolvedObject.Name] = append(out[e.InvolvedObject.Name], e)
		}
	}
	return out
}

// scaledToZero names workloads the selector would match that are scaled to
// zero replicas: the Service is empty on purpose or by mistake, not broken.
func scaledToZero(b model.EvidenceBundle, sel labels.Selector) []string {
	var out []string
	for _, w := range b.Workloads {
		if w.Replicas != 0 || w.Selector == "" {
			continue
		}
		ws, err := labels.ConvertSelectorToLabelsMap(w.Selector)
		if err != nil {
			continue
		}
		if sel.Matches(ws) {
			out = append(out, fmt.Sprintf("%s/%s is scaled to 0 replicas", w.Kind, w.Name))
		}
	}
	return out
}

// newestReasonMessage returns the newest event message with one of reasons.
func newestReasonMessage(events []model.EventRecord, reasons ...string) string {
	var msg string
	var newest model.Timestamp
	for _, e := range events {
		match := false
		for _, r := range reasons {
			if e.Reason == r {
				match = true
			}
		}
		if !match {
			continue
		}
		if t := eventTime(e); msg == "" || t.After(newest) {
			msg, newest = e.Message, t
		}
	}
	return msg
}

// probeFailure returns the newest "<kind> probe failed" message among a pod's events.
func probeFailure(events []model.EventRecord, kind string) string {
	var msg string
	var newest model.Timestamp
	for _, e := range events {
		if e.Reason != "Unhealthy" || !strings.HasPrefix(e.Message, kind+" probe failed") {
			continue
		}
		if t := eventTime(e); msg == "" || t.After(newest) {
			msg, newest = e.Message, t
		}
	}
	return msg
}

func eventTime(e model.EventRecord) model.Timestamp {
	if !e.LastSeen.IsZero() {
		return e.LastSeen
	}
	return e.Timestamp
}

// livenessFindings reports pods that look Ready but whose liveness probe keeps
// restarting a container. Unready pods are covered by pod-state.
func livenessFindings(b model.EvidenceBundle) []model.Finding {
	var out []model.Finding
	events := eventsByPod(b)
	logs := newLogIndex(b)
	for _, p := range b.Pods {
		if PodCountsAsUnready(p) {
			continue
		}
		msg := probeFailure(events[p.Name], "Liveness")
		if msg == "" {
			if f, ok := restartLoopBetweenRestarts(b, p, logs); ok {
				out = append(out, f)
			} else if f, ok := probeCannotRun(p, events[p.Name]); ok {
				out = append(out, f)
			}
			continue
		}
		for _, c := range p.Containers {
			if c.Init || c.LivenessProbe == "" || c.RestartCount == 0 {
				continue
			}
			out = append(out, model.Finding{
				Object:   model.ObjectRef{Kind: "Pod", Name: p.Name, Namespace: p.Namespace},
				Severity: model.SeverityHigh, State: "LivenessRestarts",
				Facts: []string{
					fmt.Sprintf("container %s restarted %d times by its liveness probe %s", c.Name, c.RestartCount, c.LivenessProbe),
					msg,
				},
			})
			break
		}
	}
	return out
}

// A crash-looping container is Ready for a while after each restart, and the
// kubelet stops sending repeated probe events after a few dozen, so neither
// the pod's state nor current events show the loop. Its status does: many
// restarts, the last one minutes ago.
const (
	restartLoopMinRestarts = 3
	restartLoopRecent      = 15 * time.Minute
)

// restartLoopBetweenRestarts reports a Ready pod caught between restarts of a
// loop, with what the last run exited with and why.
func restartLoopBetweenRestarts(b model.EvidenceBundle, p model.PodSummary, logs logIndex) (model.Finding, bool) {
	if b.CollectedAt.IsZero() {
		return model.Finding{}, false
	}
	now := b.CollectedAt.Time()
	for _, c := range p.Containers {
		if c.Init || c.RestartCount < restartLoopMinRestarts || c.LastFinishedAt == nil {
			continue
		}
		ago := now.Sub(c.LastFinishedAt.Time())
		if ago < 0 || ago > restartLoopRecent {
			continue
		}
		facts := []string{fmt.Sprintf("container %s is up between restarts: it has restarted %d times, the last %s ago",
			c.Name, c.RestartCount, ago.Round(time.Second))}
		if c.LastReason != "" {
			facts = append(facts, fmt.Sprintf("its last run exited %d (%s)", c.LastExitCode, c.LastReason))
		}
		if c.LivenessProbe != "" {
			if msg, when := newestProbeFailure(b, p.Name, "Liveness"); msg != "" {
				facts = append(facts, fmt.Sprintf("liveness probe %s: %s (last reported %s ago; Kubernetes stops repeating the event)",
					c.LivenessProbe, msg, now.Sub(when.Time()).Round(time.Minute)))
			} else {
				facts = append(facts, "liveness probe "+c.LivenessProbe)
			}
		}
		if line := logs.lastError(p.Name, c.Name, true); line != "" {
			facts = append(facts, model.LogExcerptPrefix+line)
		}
		return model.Finding{
			Object:   model.ObjectRef{Kind: "Pod", Name: p.Name, Namespace: p.Namespace},
			Severity: model.SeverityHigh, State: "RestartLoop", Facts: facts,
		}, true
	}
	return model.Finding{}, false
}

// probeErrorDetailRe picks the useful tail of an exec probe error, e.g.
// `exec: "/bin/healthcheck": stat /bin/healthcheck: no such file or directory`.
var probeErrorDetailRe = regexp.MustCompile(`exec: .*$|stat .*$|executable file not found.*$`)

// probeCannotRun reports a Ready pod whose liveness or readiness probe cannot
// run at all (for example its exec command is missing from the image). The
// kubelet records the result as unknown, so the pod never restarts or goes
// unready, and the probe silently protects nothing.
func probeCannotRun(p model.PodSummary, events []model.EventRecord) (model.Finding, bool) {
	for _, kind := range []string{"Liveness", "Readiness", "Startup"} {
		var msg string
		var newest model.Timestamp
		for _, e := range events {
			if e.Reason != "Unhealthy" || !strings.Contains(e.Message, kind+" probe errored") {
				continue
			}
			if t := eventTime(e); msg == "" || t.After(newest) {
				msg, newest = e.Message, t
			}
		}
		if msg == "" {
			continue
		}
		detail := msg
		if m := probeErrorDetailRe.FindString(msg); m != "" {
			detail = m
		}
		facts := []string{fmt.Sprintf("its %s probe cannot run, so Kubernetes records the result as unknown: the pod never restarts or goes unready, and the probe checks nothing", strings.ToLower(kind))}
		for _, c := range p.Containers {
			probe := c.LivenessProbe
			if kind == "Readiness" {
				probe = c.ReadinessProbe
			}
			if !c.Init && probe != "" {
				facts[0] = fmt.Sprintf("container %s %s probe %s cannot run, so Kubernetes records the result as unknown: the pod never restarts or goes unready, and the probe checks nothing",
					c.Name, strings.ToLower(kind), probe)
				break
			}
		}
		facts = append(facts, detail)
		return model.Finding{
			Object:   model.ObjectRef{Kind: "Pod", Name: p.Name, Namespace: p.Namespace},
			Severity: model.SeverityWarning, State: "ProbeCannotRun", Facts: facts,
		}, true
	}
	return model.Finding{}, false
}

// newestProbeFailure finds the newest "<kind> probe failed" event for a pod at
// any age, with its time.
func newestProbeFailure(b model.EvidenceBundle, pod, kind string) (string, model.Timestamp) {
	var msg string
	var newest model.Timestamp
	for _, e := range b.Events {
		if e.InvolvedObject.Name != pod || e.Reason != "Unhealthy" || !strings.HasPrefix(e.Message, kind+" probe failed") {
			continue
		}
		if t := eventTime(e); msg == "" || t.After(newest) {
			msg, newest = e.Message, t
		}
	}
	return msg, newest
}

// podCreationFindings reports ReplicaSets whose pods the API rejects, e.g. by
// a LimitRange, ResourceQuota or admission webhook. No pod exists to show it.
func podCreationFindings(b model.EvidenceBundle) []model.Finding {
	var out []model.Finding
	for _, rs := range b.ReplicaSets {
		if rs.CreateFailure == "" {
			continue
		}
		out = append(out, model.Finding{
			Object:   model.ObjectRef{Kind: "ReplicaSet", Name: rs.Name, Namespace: rs.Namespace},
			Severity: model.SeverityCritical, State: "PodCreationRejected", Facts: []string{rs.CreateFailure},
		})
	}
	return out
}

// jobFindings reports Jobs that have failed for good.
func jobFindings(b model.EvidenceBundle) []model.Finding {
	var out []model.Finding
	refused := jobCreateFailures(b)
	for _, j := range b.Jobs {
		if j.FailedReason == "" {
			// A Job whose pods the API refuses (a quota, a webhook) never
			// fails by itself: it waits with no pod at all.
			if msg, ok := refused[j.Name]; ok && j.Active == 0 && j.Succeeded == 0 {
				out = append(out, model.Finding{
					Object:   model.ObjectRef{Kind: "Job", Name: j.Name, Namespace: j.Namespace},
					Severity: model.SeverityHigh, State: "PodCreationRejected",
					Facts: []string{msg, "the Job has no pod, so it cannot run"},
				})
			}
			continue
		}
		facts := []string{fmt.Sprintf("%d failed pods, %d succeeded", j.Failed, j.Succeeded)}
		if j.FailedMessage != "" {
			facts = append([]string{j.FailedMessage}, facts...)
		}
		out = append(out, model.Finding{
			Object:   model.ObjectRef{Kind: "Job", Name: j.Name, Namespace: j.Namespace},
			Severity: model.SeverityHigh, State: j.FailedReason, Facts: facts,
		})
	}
	return out
}

// jobCreateFailures maps each Job to its newest current FailedCreate event.
func jobCreateFailures(b model.EvidenceBundle) map[string]string {
	out := map[string]string{}
	newest := map[string]model.Timestamp{}
	for _, e := range b.Events {
		if e.InvolvedObject.Kind != "Job" || e.Reason != "FailedCreate" || !currentEvent(b, e) {
			continue
		}
		if t := eventTime(e); out[e.InvolvedObject.Name] == "" || t.After(newest[e.InvolvedObject.Name]) {
			out[e.InvolvedObject.Name], newest[e.InvolvedObject.Name] = e.Message, t
		}
	}
	return out
}

// deploymentConditionFindings reports False Deployment conditions such as
// ProgressDeadlineExceeded. They add context to the pods' own findings.
func deploymentConditionFindings(b model.EvidenceBundle) []model.Finding {
	var out []model.Finding
	for _, w := range b.Workloads {
		for _, c := range w.FailedConditions {
			state := "ConditionFalse"
			if parts := strings.SplitN(c, ": ", 3); len(parts) >= 2 && parts[1] != "" {
				state = parts[1]
			}
			out = append(out, model.Finding{
				Object:   model.ObjectRef{Kind: w.Kind, Name: w.Name, Namespace: w.Namespace},
				Severity: model.SeverityWarning, State: state, Facts: []string{c},
			})
		}
	}
	return out
}

// serviceSelectorFindings reports Services with a selector but no endpoints at
// all, and names the pods that come closest to matching it.
func serviceSelectorFindings(b model.EvidenceBundle) []model.Finding {
	if !allowedCheck(b.Permissions, "endpointslices", "list") {
		return nil
	}
	var out []model.Finding
	for _, svc := range b.Services {
		if svc.Selector == "" || svc.TotalEndpoints > 0 {
			continue
		}
		want, err := labels.ConvertSelectorToLabelsMap(svc.Selector)
		if err != nil {
			continue
		}
		f := model.Finding{
			Object:   model.ObjectRef{Kind: "Service", Name: svc.Name, Namespace: svc.Namespace},
			Severity: model.SeverityHigh, State: "SelectorMatchesNoPods",
		}
		sel := labels.SelectorFromSet(want)
		matching := 0
		for _, p := range b.Pods {
			if sel.Matches(labels.Set(p.Labels)) {
				matching++
			}
		}
		if matching > 0 {
			f.State = "NoEndpoints"
			f.Facts = []string{fmt.Sprintf("selector %s matches %d pods, none with an address yet", svc.Selector, matching)}
		} else {
			f.Facts = append([]string{fmt.Sprintf("selector %s matches no pods", svc.Selector)}, nearestPodMismatch(b.Pods, want)...)
			f.Facts = append(f.Facts, scaledToZero(b, sel)...)
		}
		out = append(out, f)
	}
	return out
}

// nearestPodMismatch describes how the pod sharing the most selector labels
// differs from the selector, e.g. "pod gateway-abc has tier=edge, not tier=frontend".
func nearestPodMismatch(pods []model.PodSummary, want labels.Set) []string {
	var best *model.PodSummary
	bestShared := 0
	for i, p := range pods {
		shared := 0
		for k, v := range want {
			if p.Labels[k] == v {
				shared++
			}
		}
		if shared > bestShared {
			best, bestShared = &pods[i], shared
		}
	}
	if best == nil {
		return nil
	}
	keys := make([]string, 0, len(want))
	for k := range want {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var diffs []string
	for _, k := range keys {
		got, ok := best.Labels[k]
		switch {
		case !ok:
			diffs = append(diffs, fmt.Sprintf("no %s label (selector wants %s)", k, want[k]))
		case got != want[k]:
			diffs = append(diffs, fmt.Sprintf("%s=%s, not %s=%s", k, got, k, want[k]))
		}
	}
	return []string{fmt.Sprintf("closest pod %s has %s", best.Name, strings.Join(diffs, "; "))}
}

// serviceUnreadyFindings reports Services whose endpoints exist but none are ready.
func serviceUnreadyFindings(b model.EvidenceBundle) []model.Finding {
	var out []model.Finding
	for _, svc := range b.Services {
		if svc.TotalEndpoints > 0 && svc.ReadyEndpoints == 0 {
			out = append(out, model.Finding{
				Object:   model.ObjectRef{Kind: "Service", Name: svc.Name, Namespace: svc.Namespace},
				Severity: model.SeverityHigh, State: "NoReadyEndpoints",
				Facts: []string{fmt.Sprintf("0/%d endpoints ready", svc.TotalEndpoints)},
			})
		}
	}
	return out
}

func allowedCheck(perms []model.PermissionCheck, resource, verb string) bool {
	for _, p := range perms {
		if p.Resource == resource && p.Verb == verb {
			return p.Allowed
		}
	}
	return false
}

func orNone(s string) string {
	if s == "" {
		return "none"
	}
	return s
}
