package kube

import (
	"context"
	"fmt"
	"path"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	autoscalingv2 "k8s.io/api/autoscaling/v2"
	corev1 "k8s.io/api/core/v1"
	discoveryv1 "k8s.io/api/discovery/v1"
	networkingv1 "k8s.io/api/networking/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"

	"github.com/glnreddy421/klew/v2/internal/model"
)

const maxLogLines = 200

// maxConcurrentLogFetches bounds parallel log requests during a snapshot.
const maxConcurrentLogFetches = 8

// CollectOptions tunes evidence gathering.
type CollectOptions struct {
	Namespace string
	Query     string
	LogLines  int
	// CheckAdmissionPerimeter lists webhook configs when workloads expect pods but none exist (opt-in).
	CheckAdmissionPerimeter bool
	// Collectors run in order after the scope is resolved; nil runs DefaultCollectors.
	Collectors []EvidenceCollector
}

// Collector gathers read-only evidence from a cluster.
type Collector struct {
	Client *Client
}

// Collect resolves the investigation scope, then runs each collector in order
// on one EvidenceBundle.
func (col *Collector) Collect(ctx context.Context, opts CollectOptions) (model.EvidenceBundle, error) {
	ns := opts.Namespace
	if ns == "" {
		ns = col.Client.Namespace
	}
	bundle := model.EvidenceBundle{
		CollectedAt: model.TimestampFrom(time.Now().UTC()),
		Namespace:   ns,
		Query:       opts.Query,
		KubeContext: model.KubeContext{
			Context:   col.Client.Context,
			Cluster:   col.Client.Cluster,
			User:      col.Client.User,
			Namespace: ns,
		},
	}
	collectors := opts.Collectors
	if collectors == nil {
		collectors = DefaultCollectors()
	}
	env := col.resolveScope(ctx, ns, opts, collectors, &bundle)
	for _, c := range collectors {
		if ctx.Err() != nil {
			return bundle, ctx.Err()
		}
		if p, ok := c.(parallelCollector); ok {
			p.Collect(ctx, env, &bundle)
			continue
		}
		env.runGated(ctx, c, &bundle)
	}
	narrowResourcesToTarget(ctx, env, &bundle)
	bundle.Coverage = env.coverageList()
	bundle.Warnings = append(bundle.Warnings, coverageWarning(bundle.Coverage)...)
	bundle.Warnings = append(bundle.Warnings, targetWarnings(env, collectors, bundle.Target, ns)...)
	return bundle, nil
}

// targetWarnings says which targets were not investigated and why: no
// collector reads their kind, or they do not exist in ns.
func targetWarnings(env *CollectEnv, collectors []EvidenceCollector, t *model.ScopeTarget, ns string) []string {
	if t == nil {
		return nil
	}
	missing := t.Missing
	if len(missing) == 0 && !t.Found {
		missing = []string{t.Ref.Kind + "/" + t.Ref.Name}
	}
	if len(missing) == 0 {
		return nil
	}
	kinds, known := collectedKinds(env, collectors)
	var notFound, unsupported []string
	var unsupportedKinds []string
	for _, key := range missing {
		kind, _, _ := strings.Cut(key, "/")
		if known && !kinds[kind] {
			unsupported = append(unsupported, key)
			unsupportedKinds = appendUnique(unsupportedKinds, kind)
			continue
		}
		notFound = append(notFound, key)
	}
	var out []string
	if len(unsupported) > 0 {
		out = append(out, fmt.Sprintf("Not investigated: %s. Klew has no collector for %s; add a Collector extension to read it",
			strings.Join(unsupported, ", "), strings.Join(unsupportedKinds, ", ")))
	}
	switch {
	case len(notFound) == 1 && len(t.Missing) == 0:
		out = append(out, fmt.Sprintf("%s was not found in %s", notFound[0], ns))
	case len(notFound) > 0:
		out = append(out, fmt.Sprintf("Not found in %s: %s", ns, strings.Join(notFound, ", ")))
	}
	return out
}

// safeCollect runs one collector, turning a panic into a warning so a faulty
// collector cannot stop the investigation.
func safeCollect(ctx context.Context, c EvidenceCollector, env *CollectEnv, b *model.EvidenceBundle) {
	defer func() {
		if p := recover(); p != nil {
			b.Warnings = append(b.Warnings, fmt.Sprintf("collector %s failed and was skipped: %v", c.Name(), p))
		}
	}()
	c.Collect(ctx, env, b)
}

// resolveScope checks permissions and finds the Deployments the query names.
func (col *Collector) resolveScope(ctx context.Context, ns string, opts CollectOptions, collectors []EvidenceCollector, bundle *model.EvidenceBundle) *CollectEnv {
	// Review every permission the scope and the collectors need, up front.
	access := checkAccess(ctx, col.Client, ns, declaredAccess(collectors))
	perms := make([]model.PermissionCheck, 0, len(access))
	for _, p := range access {
		perms = append(perms, p)
		if p.Error != "" {
			bundle.Warnings = appendUnique(bundle.Warnings, "Could not check permissions ("+p.Error+"); collectors were tried anyway")
		}
	}
	sortPermissions(perms)
	bundle.Permissions = perms
	for _, a := range scopeAccess {
		if p := access[a.key(ns)]; a.Verb == "watch" && !p.Allowed && p.Error == "" {
			bundle.Warnings = append(bundle.Warnings, fmt.Sprintf("No live updates for %s: needs %s", a.Resource, a))
		}
	}

	matches, err := DiscoverMatches(ctx, col.Client, model.NamespaceScope{Primary: ns, Namespaces: []string{ns}}, opts.Query)
	if err != nil {
		bundle.Warnings = append(bundle.Warnings, err.Error())
	} else {
		bundle.MatchedObjects = matches
	}

	var deployNames []string
	for _, m := range matches {
		if m.Ref.Kind == "Deployment" {
			deployNames = append(deployNames, m.Ref.Name)
		}
	}
	if len(deployNames) == 0 && opts.Query != "" {
		_, name, free := ParseQuery(opts.Query)
		if name != "" {
			deployNames = append(deployNames, name)
		} else if free != "" {
			deployNames = append(deployNames, free)
		}
	}

	// Without a query every Deployment matches, but they must not narrow the
	// investigation: that would drop DaemonSet, StatefulSet, Job and static pods
	// and anything else no Deployment owns.
	var scopeNames []string
	if opts.Query != "" {
		scopeNames = deployNames
	}
	env := &CollectEnv{
		Collector: col, Client: col.Client, Options: opts, Namespace: ns,
		Permissions: perms, DeployNames: deployNames, ScopeNames: scopeNames, access: access,
	}
	col.scopeToTarget(ctx, env, matches, bundle)
	return env
}

// scopeToTarget narrows the investigation to exactly one object when the
// query names one. Free text that names no object keeps name matching.
func (col *Collector) scopeToTarget(ctx context.Context, env *CollectEnv, matches []model.MatchedObject, bundle *model.EvidenceBundle) {
	if parts := splitTargets(env.Options.Query); len(parts) > 1 {
		col.scopeToTargets(ctx, env, parts, bundle)
		return
	}
	ref, ok := targetRef(env.Options.Query, matches)
	if !ok {
		return
	}
	lists, ok := col.listScope(ctx, env)
	if !ok {
		bundle.Warnings = append(bundle.Warnings, "Cannot list pods, so the investigation falls back to matching names")
		return
	}
	ref.Namespace = env.Namespace
	matched := false
	for _, m := range matches {
		if m.Ref.Kind == ref.Kind && m.Ref.Name == ref.Name {
			matched = true
		}
	}
	t := lists.resolveTarget(ref, matched)
	// A bare name covers every object with exactly that name: "gateway" is
	// the Deployment and the Service called gateway.
	if _, name, _ := ParseQuery(env.Options.Query); name == "" {
		for _, m := range matches {
			if m.Ref.Name == ref.Name && m.Ref.Kind != ref.Kind && knownTargetKinds[m.Ref.Kind] {
				t = mergeTargets(t, lists.resolveTarget(model.ObjectRef{Kind: m.Ref.Kind, Name: m.Ref.Name, Namespace: env.Namespace}, true))
			}
		}
	}
	bundle.Target = t
	env.target = newTargetSets(t)
	env.DeployNames, env.ScopeNames = nil, nil
	for _, o := range t.Objects {
		if name, ok := strings.CutPrefix(o, "Deployment/"); ok {
			env.DeployNames = append(env.DeployNames, name)
		}
	}
	env.ScopeNames = env.DeployNames
	var kept []model.MatchedObject
	for _, m := range matches {
		if env.target.hasObject(m.Ref.Kind, m.Ref.Name) || (m.Ref.Kind == "Pod" && env.target.hasPod(m.Ref.Name)) {
			kept = append(kept, m)
		}
	}
	if !matched && t.Found {
		kept = append([]model.MatchedObject{{Ref: ref, MatchBy: "name", Score: 1}}, kept...)
	}
	bundle.MatchedObjects = kept
}

// collectLogs fetches current and previous logs for every container in the
// bundle, at most maxConcurrentLogFetches at a time. Results keep pod and
// container order regardless of which request finishes first.
func (col *Collector) collectLogs(ctx context.Context, ns string, tailLines int, bundle *model.EvidenceBundle) {
	type logFetch struct {
		pod, container string
		previous       bool
		rec            model.LogRecord
		err            error
	}
	var fetches []*logFetch
	for _, pod := range bundle.Pods {
		for _, c := range pod.Containers {
			fetches = append(fetches, &logFetch{pod: pod.Name, container: c.Name})
			if c.RestartCount > 0 || c.LastReason != "" {
				fetches = append(fetches, &logFetch{pod: pod.Name, container: c.Name, previous: true})
			}
		}
	}

	var wg sync.WaitGroup
	sem := make(chan struct{}, maxConcurrentLogFetches)
	for _, f := range fetches {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			f.rec, f.err = col.fetchLogs(ctx, ns, f.pod, f.container, f.previous, tailLines)
		}()
	}
	wg.Wait()

	for _, f := range fetches {
		switch {
		case f.err == nil && f.previous:
			bundle.PreviousLogs = append(bundle.PreviousLogs, f.rec)
		case f.err == nil:
			bundle.Logs = append(bundle.Logs, f.rec)
		case !f.previous:
			bundle.Warnings = append(bundle.Warnings, fmt.Sprintf("logs %s/%s: %v", f.pod, f.container, f.err))
		}
	}
}

// getDeploymentsUpTo is how many Deployments are read one at a time. More
// than that are read with one List, which costs one request however many
// Deployments the namespace has.
const getDeploymentsUpTo = 3

// readDeployments returns the named Deployments by name, with a warning for
// each one that could not be read.
func (col *Collector) readDeployments(ctx context.Context, ns string, names []string) (map[string]*appsv1.Deployment, []string) {
	out := make(map[string]*appsv1.Deployment, len(names))
	var warnings []string
	if len(names) <= getDeploymentsUpTo {
		for _, name := range names {
			d, err := col.Client.Clientset.AppsV1().Deployments(ns).Get(ctx, name, metav1.GetOptions{})
			if err != nil {
				warnings = append(warnings, fmt.Sprintf("get deployment %s: %v", name, err))
				continue
			}
			out[name] = d
		}
		return out, warnings
	}
	list, err := col.Client.Clientset.AppsV1().Deployments(ns).List(ctx, metav1.ListOptions{})
	if err != nil {
		return out, []string{fmt.Sprintf("list deployments: %v", err)}
	}
	for i := range list.Items {
		out[list.Items[i].Name] = &list.Items[i]
	}
	for _, name := range names {
		if out[name] == nil {
			warnings = append(warnings, fmt.Sprintf("get deployment %s: %v", name, apierrors.NewNotFound(appsv1.Resource("deployments"), name)))
		}
	}
	return out, warnings
}

func summarizeDeployment(d *appsv1.Deployment) model.WorkloadSummary {
	sel, _ := metav1.LabelSelectorAsSelector(d.Spec.Selector)
	w := model.WorkloadSummary{
		Kind:        "Deployment",
		Name:        d.Name,
		Namespace:   d.Namespace,
		UID:         string(d.UID),
		Replicas:    deref32(d.Spec.Replicas),
		Ready:       d.Status.ReadyReplicas,
		Available:   d.Status.AvailableReplicas,
		Updated:     d.Status.UpdatedReplicas,
		Generation:  d.Generation,
		ObservedGen: d.Status.ObservedGeneration,
		Selector:    sel.String(),
		Labels:      d.Labels,
		Annotations: d.Annotations,
		Strategy:    string(d.Spec.Strategy.Type),
	}
	if ru := d.Spec.Strategy.RollingUpdate; ru != nil && d.Spec.Strategy.Type == appsv1.RollingUpdateDeploymentStrategyType {
		if ru.MaxSurge != nil {
			w.Strategy += " maxSurge=" + ru.MaxSurge.String()
		}
		if ru.MaxUnavailable != nil {
			w.Strategy += " maxUnavailable=" + ru.MaxUnavailable.String()
		}
	}
	for _, c := range d.Status.Conditions {
		w.Conditions = append(w.Conditions, fmt.Sprintf("%s=%s", c.Type, c.Status))
		if c.Status == corev1.ConditionFalse {
			w.FailedConditions = append(w.FailedConditions, fmt.Sprintf("%s: %s: %s", c.Type, c.Reason, c.Message))
		}
	}
	return w
}

func summarizeRS(rs appsv1.ReplicaSet) model.ReplicaSetSummary {
	owner := ""
	for _, o := range rs.OwnerReferences {
		if o.Kind == "Deployment" {
			owner = o.Name
		}
	}
	out := model.ReplicaSetSummary{
		Name:            rs.Name,
		Namespace:       rs.Namespace,
		Replicas:        deref32(rs.Spec.Replicas),
		Ready:           rs.Status.ReadyReplicas,
		DeploymentOwner: owner,
		CreatedAt:       model.TimestampFrom(rs.CreationTimestamp.Time),
	}
	for _, c := range rs.Status.Conditions {
		if c.Type == appsv1.ReplicaSetReplicaFailure && c.Status == corev1.ConditionTrue {
			out.CreateFailure = c.Message
		}
	}
	return out
}

func summarizePod(pod corev1.Pod) model.PodSummary {
	ps := model.PodSummary{
		Name:        pod.Name,
		Namespace:   pod.Namespace,
		UID:         string(pod.UID),
		Node:        pod.Spec.NodeName,
		Phase:       string(pod.Status.Phase),
		Labels:      pod.Labels,
		Annotations: pod.Annotations,
		CreatedAt:   model.TimestampFrom(pod.CreationTimestamp.Time),

		ServiceAccount: pod.Spec.ServiceAccountName,
		Finalizers:     pod.Finalizers,
		Reason:         pod.Status.Reason,
		Message:        pod.Status.Message,
	}
	if g := pod.Spec.TerminationGracePeriodSeconds; g != nil {
		ps.GracePeriodSeconds = *g
	}
	if pod.DeletionTimestamp != nil {
		ps.DeleteBy = model.TimestampFrom(pod.DeletionTimestamp.Time)
	}
	for _, o := range pod.OwnerReferences {
		ps.OwnerRefs = append(ps.OwnerRefs, model.ObjectRef{Kind: o.Kind, Name: o.Name, UID: string(o.UID)})
	}
	statuses := map[string]corev1.ContainerStatus{}
	for _, cs := range pod.Status.ContainerStatuses {
		statuses[cs.Name] = cs
	}
	// A pod with no container statuses (not yet scheduled or started) is not
	// ready. Spec containers without a status are still listed so their
	// requests and probes are visible.
	ready := len(pod.Spec.Containers) > 0
	var restarts int32
	initStatuses := map[string]corev1.ContainerStatus{}
	for _, cs := range pod.Status.InitContainerStatuses {
		initStatuses[cs.Name] = cs
	}
	for _, c := range pod.Spec.InitContainers {
		cs, ok := initStatuses[c.Name]
		if !ok {
			continue
		}
		restarts += cs.RestartCount
		ic := containerFromSpec(pod.Name, cs, c)
		ic.Init = true
		// A completed init container did its job; only one that has not
		// finished can hold the pod back.
		ic.Ready = cs.Ready || (cs.State.Terminated != nil && cs.State.Terminated.ExitCode == 0)
		ps.Containers = append(ps.Containers, ic)
	}
	for _, c := range pod.Spec.Containers {
		cs, ok := statuses[c.Name]
		if !ok {
			cs = corev1.ContainerStatus{Name: c.Name, Image: c.Image}
		}
		if !cs.Ready {
			ready = false
		}
		restarts += cs.RestartCount
		mc := containerFromSpec(pod.Name, cs, c)
		mc.MemoryVolumes = memoryVolumeMounts(pod, c)
		ps.Containers = append(ps.Containers, mc)
	}
	for _, cond := range pod.Status.Conditions {
		if cond.Type == corev1.PodScheduled && cond.Status == corev1.ConditionFalse {
			ps.Unschedulable = strings.TrimSpace(cond.Reason + ": " + cond.Message)
			if len(pod.Spec.NodeSelector) > 0 {
				ps.NodeSelector = labels.Set(pod.Spec.NodeSelector).String()
			}
		}
	}
	ps.Ready = ready
	ps.RestartCount = restarts
	ps.ConfigMapRefs = podConfigMapNames(pod)
	ps.SecretRefs = podSecretNames(pod)
	ps.SecretUses = podSecretUses(pod)
	ps.PVCRefs = podPVCNames(pod)
	return ps
}

func podConfigMapNames(pod corev1.Pod) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, ref := range podConfigRefs(pod) {
		if _, ok := seen[ref.Name]; ok {
			continue
		}
		seen[ref.Name] = struct{}{}
		out = append(out, ref.Name)
	}
	return out
}

// podSecretUses lists where the pod uses each Secret: volumes (including
// projected ones), env, envFrom and image pull secrets.
func podSecretUses(pod corev1.Pod) []model.SecretUse {
	var out []model.SecretUse
	opt := func(b *bool) bool { return b != nil && *b }
	for _, v := range pod.Spec.Volumes {
		if v.Secret != nil {
			out = append(out, model.SecretUse{Secret: v.Secret.SecretName, Use: "volume " + v.Name, Optional: opt(v.Secret.Optional)})
		}
		if v.Projected != nil {
			for _, src := range v.Projected.Sources {
				if src.Secret != nil {
					out = append(out, model.SecretUse{Secret: src.Secret.Name, Use: "projected volume " + v.Name, Optional: opt(src.Secret.Optional)})
				}
			}
		}
	}
	containers := func(kind string, cs []corev1.Container) {
		for _, c := range cs {
			who := kind + " " + c.Name
			for _, e := range c.Env {
				if e.ValueFrom != nil && e.ValueFrom.SecretKeyRef != nil {
					r := e.ValueFrom.SecretKeyRef
					out = append(out, model.SecretUse{Secret: r.Name, Use: fmt.Sprintf("%s env %s (key %s)", who, e.Name, r.Key), Optional: opt(r.Optional)})
				}
			}
			for _, ef := range c.EnvFrom {
				if ef.SecretRef != nil {
					out = append(out, model.SecretUse{Secret: ef.SecretRef.Name, Use: who + " envFrom", Optional: opt(ef.SecretRef.Optional)})
				}
			}
		}
	}
	containers("init container", pod.Spec.InitContainers)
	containers("container", pod.Spec.Containers)
	for _, s := range pod.Spec.ImagePullSecrets {
		out = append(out, model.SecretUse{Secret: s.Name, Use: "image pull secret"})
	}
	return out
}

func podSecretNames(pod corev1.Pod) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, ref := range podSecretRefs(pod) {
		if _, ok := seen[ref.Name]; ok {
			continue
		}
		seen[ref.Name] = struct{}{}
		out = append(out, ref.Name)
	}
	return out
}

func podPVCNames(pod corev1.Pod) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, ref := range podPVCRefs(pod) {
		if _, ok := seen[ref.Name]; ok {
			continue
		}
		seen[ref.Name] = struct{}{}
		out = append(out, ref.Name)
	}
	return out
}

// containerFromSpec combines a container's status with its spec: resources,
// command, ports, probes and mounts.
func containerFromSpec(podName string, cs corev1.ContainerStatus, c corev1.Container) model.ContainerStatus {
	out := model.ContainerStatus{
		PodName:      podName,
		Name:         cs.Name,
		Image:        cs.Image,
		Ready:        cs.Ready,
		RestartCount: cs.RestartCount,
	}
	if c.Resources.Requests != nil {
		out.RequestsCPU = c.Resources.Requests.Cpu().String()
		out.RequestsMem = c.Resources.Requests.Memory().String()
	}
	if c.Resources.Limits != nil {
		out.LimitsCPU = c.Resources.Limits.Cpu().String()
		out.LimitsMem = c.Resources.Limits.Memory().String()
	}
	if len(c.Command) > 0 {
		out.Command = append([]string(nil), c.Command...)
	}
	if len(c.Args) > 0 {
		out.Args = append([]string(nil), c.Args...)
	}
	for _, p := range c.Ports {
		out.Ports = append(out.Ports, fmt.Sprintf("%d/%s", p.ContainerPort, p.Protocol))
		if p.Name != "" {
			out.PortNames = append(out.PortNames, fmt.Sprintf("%s=%d", p.Name, p.ContainerPort))
		}
	}
	out.HeapSetting, out.HeapMi, out.HeapPercent = heapSetting(c)
	out.ReadinessProbe = describeProbe(c.ReadinessProbe)
	out.LivenessProbe = describeProbe(c.LivenessProbe)
	if c.Lifecycle != nil {
		out.PreStop, out.PreStopSleepSeconds = describePreStop(c.Lifecycle.PreStop)
	}
	if sc := c.SecurityContext; sc != nil && sc.ReadOnlyRootFilesystem != nil {
		out.ReadOnlyRootFS = *sc.ReadOnlyRootFilesystem
	}
	for _, m := range c.VolumeMounts {
		if strings.HasPrefix(m.Name, "kube-api-access-") {
			continue
		}
		out.Mounts = append(out.Mounts, fmt.Sprintf("%s (%s)", m.MountPath, m.Name))
	}
	switch {
	case cs.State.Running != nil:
		out.State = "running"
		out.StartedAt = model.TimestampPtrFrom(&cs.State.Running.StartedAt.Time)
	case cs.State.Waiting != nil:
		out.State = "waiting"
		out.Reason = cs.State.Waiting.Reason
		out.Message = cs.State.Waiting.Message
	case cs.State.Terminated != nil:
		out.State = "terminated"
		out.Reason = cs.State.Terminated.Reason
		out.Message = cs.State.Terminated.Message
		out.ExitCode = cs.State.Terminated.ExitCode
		out.FinishedAt = model.TimestampPtrFrom(&cs.State.Terminated.FinishedAt.Time)
	}
	if cs.LastTerminationState.Terminated != nil {
		out.LastState = "terminated"
		out.LastReason = cs.LastTerminationState.Terminated.Reason
		out.LastExitCode = cs.LastTerminationState.Terminated.ExitCode
		if r := out.LastReason; r == "StartError" || r == "ContainerCannotRun" {
			out.LastMessage = cs.LastTerminationState.Terminated.Message
		}
		if t := cs.LastTerminationState.Terminated.FinishedAt; !t.IsZero() {
			out.LastFinishedAt = model.TimestampPtrFrom(&t.Time)
		}
	} else if cs.LastTerminationState.Waiting != nil {
		out.LastState = "waiting"
		out.LastReason = cs.LastTerminationState.Waiting.Reason
	}
	return out
}

// describeProbe renders a probe's action compactly, e.g. "http-get :8080/healthz".
func describeProbe(p *corev1.Probe) string {
	if p == nil {
		return ""
	}
	switch h := p.ProbeHandler; {
	case h.HTTPGet != nil:
		return fmt.Sprintf("http-get :%s%s", h.HTTPGet.Port.String(), h.HTTPGet.Path)
	case h.TCPSocket != nil:
		return "tcp :" + h.TCPSocket.Port.String()
	case h.GRPC != nil:
		return fmt.Sprintf("grpc :%d", h.GRPC.Port)
	case h.Exec != nil:
		return "exec " + strings.Join(h.Exec.Command, " ")
	}
	return ""
}

// describePreStop describes a preStop hook and, when it only sleeps, for how
// long: a sleep action, or an exec of sleep N (directly or via sh -c).
func describePreStop(h *corev1.LifecycleHandler) (string, int64) {
	if h == nil {
		return "", 0
	}
	switch {
	case h.Sleep != nil:
		return fmt.Sprintf("sleep %ds", h.Sleep.Seconds), h.Sleep.Seconds
	case h.HTTPGet != nil:
		return fmt.Sprintf("http-get :%s%s", h.HTTPGet.Port.String(), h.HTTPGet.Path), 0
	case h.TCPSocket != nil:
		return "tcp :" + h.TCPSocket.Port.String(), 0
	case h.Exec != nil:
		cmd := strings.Join(h.Exec.Command, " ")
		return "exec " + cmd, sleepSeconds(h.Exec.Command)
	}
	return "", 0
}

// sleepSeconds returns N for a command that only runs sleep N, e.g.
// ["sleep","15"], ["/bin/sleep","15"] or ["sh","-c","sleep 15"].
func sleepSeconds(cmd []string) int64 {
	if len(cmd) == 3 && (path.Base(cmd[0]) == "sh" || path.Base(cmd[0]) == "bash") && cmd[1] == "-c" {
		cmd = strings.Fields(cmd[2])
	}
	if len(cmd) != 2 || path.Base(cmd[0]) != "sleep" {
		return 0
	}
	n, err := strconv.ParseInt(strings.TrimSuffix(cmd[1], "s"), 10, 64)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func (col *Collector) collectServices(ctx context.Context, ns string, selectors []labels.Selector, deployNames []string, perms []model.PermissionCheck) []model.ServiceSummary {
	var out []model.ServiceSummary
	svcs, err := col.Client.Clientset.CoreV1().Services(ns).List(ctx, metav1.ListOptions{})
	if err != nil {
		return out
	}
	for _, svc := range svcs.Items {
		if len(deployNames) > 0 && !stringSliceContains(deployNames, svc.Name) && !selectorMatchesAny(selectors, labels.Set(svc.Spec.Selector)) {
			// still include if name fuzzy matches deploy
			match := false
			for _, d := range deployNames {
				if strings.Contains(svc.Name, d) {
					match = true
					break
				}
			}
			if !match {
				continue
			}
		}
		sum := model.ServiceSummary{
			Name:      svc.Name,
			Namespace: svc.Namespace,
			Type:      string(svc.Spec.Type),
			ClusterIP: svc.Spec.ClusterIP,
			Selector:  labels.Set(svc.Spec.Selector).String(),
		}
		for _, p := range svc.Spec.Ports {
			sum.Ports = append(sum.Ports, fmt.Sprintf("%d/%s", p.Port, p.Protocol))
			target := p.TargetPort.String()
			if target == "0" || target == "" {
				target = fmt.Sprint(p.Port)
			}
			sum.TargetPorts = append(sum.TargetPorts, target)
		}
		out = append(out, sum)
	}
	if allowed(perms, "endpointslices", "list") {
		col.fillEndpointCounts(ctx, ns, out)
	}
	return out
}

// listEndpointSlicesOver is how many Services make one namespace-wide
// EndpointSlice list cheaper than one list per Service.
const listEndpointSlicesOver = 2

// fillEndpointCounts sets each Service's ready and total endpoint counts.
func (col *Collector) fillEndpointCounts(ctx context.Context, ns string, svcs []model.ServiceSummary) {
	if len(svcs) <= listEndpointSlicesOver {
		for i := range svcs {
			svcs[i].ReadyEndpoints, svcs[i].TotalEndpoints = col.serviceEndpointCounts(ctx, ns, svcs[i].Name, len(svcs[i].Ports) > 0)
		}
		return
	}
	slices, err := col.Client.Clientset.DiscoveryV1().EndpointSlices(ns).List(ctx, metav1.ListOptions{})
	if err != nil {
		return
	}
	byService := map[string][]discoveryv1.EndpointSlice{}
	for _, sl := range slices.Items {
		if name := sl.Labels[discoveryv1.LabelServiceName]; name != "" {
			byService[name] = append(byService[name], sl)
		}
	}
	for i := range svcs {
		svcs[i].ReadyEndpoints, svcs[i].TotalEndpoints = countReadyEndpointSliceAddresses(byService[svcs[i].Name], len(svcs[i].Ports) > 0)
	}
}

func (col *Collector) serviceEndpointCounts(ctx context.Context, ns, svcName string, wantPorts bool) (ready, total int) {
	slices, err := col.Client.Clientset.DiscoveryV1().EndpointSlices(ns).List(ctx, metav1.ListOptions{
		LabelSelector: discoveryv1.LabelServiceName + "=" + svcName,
	})
	if err != nil {
		return 0, 0
	}
	return countReadyEndpointSliceAddresses(slices.Items, wantPorts)
}

// countReadyEndpointSliceAddresses counts every endpoint address in total and
// the ready ones (nil Ready is treated as ready) in ready, so a Service whose
// pods all fail readiness reads 0/N rather than 0/0. When the Service has
// ports (wantPorts), a slice with none means its targetPort resolved on no
// pod: those addresses receive no traffic, so none of them count as ready.
func countReadyEndpointSliceAddresses(slices []discoveryv1.EndpointSlice, wantPorts bool) (ready, total int) {
	for _, sl := range slices {
		noPort := wantPorts && len(sl.Ports) == 0
		for _, ep := range sl.Endpoints {
			n := len(ep.Addresses)
			total += n
			if !noPort && (ep.Conditions.Ready == nil || *ep.Conditions.Ready) {
				ready += n
			}
		}
	}
	return ready, total
}

func summarizeIngress(ing networkingv1.Ingress) model.IngressSummary {
	s := model.IngressSummary{Name: ing.Name, Namespace: ing.Namespace}
	if ing.Spec.IngressClassName != nil {
		s.ClassName = *ing.Spec.IngressClassName
	}
	if d := ing.Spec.DefaultBackend; d != nil && d.Service != nil {
		s.Backends = append(s.Backends, d.Service.Name)
	}
	for _, r := range ing.Spec.Rules {
		if r.Host != "" {
			s.Hosts = append(s.Hosts, r.Host)
		}
		if r.HTTP != nil {
			for _, p := range r.HTTP.Paths {
				if p.Backend.Service != nil {
					s.Backends = append(s.Backends, p.Backend.Service.Name)
				}
			}
		}
	}
	return s
}

func summarizeHPA(h autoscalingv2.HorizontalPodAutoscaler) model.HPASummary {
	sum := model.HPASummary{
		Name:            h.Name,
		Namespace:       h.Namespace,
		MinReplicas:     deref32(h.Spec.MinReplicas),
		MaxReplicas:     h.Spec.MaxReplicas,
		CurrentReplicas: h.Status.CurrentReplicas,
		DesiredReplicas: h.Status.DesiredReplicas,
	}
	if h.Spec.ScaleTargetRef.Kind != "" {
		sum.TargetKind = h.Spec.ScaleTargetRef.Kind
		sum.TargetName = h.Spec.ScaleTargetRef.Name
	}
	sum.AtMax = sum.CurrentReplicas >= sum.MaxReplicas && sum.MaxReplicas > 0
	return sum
}

// maxConcurrentNodeReads bounds parallel node requests during a snapshot.
const maxConcurrentNodeReads = 8

func (col *Collector) collectNodes(ctx context.Context, pods []model.PodSummary) []model.NodeSummary {
	nodeNames := map[string]bool{}
	for _, p := range pods {
		if p.Node != "" {
			nodeNames[p.Node] = true
		}
	}
	names := make([]string, 0, len(nodeNames))
	for name := range nodeNames {
		names = append(names, name)
	}
	sort.Strings(names)
	results := make([]*model.NodeSummary, len(names))
	forEachLimited(len(names), maxConcurrentNodeReads, func(i int) {
		n, err := col.Client.Clientset.CoreV1().Nodes().Get(ctx, names[i], metav1.GetOptions{})
		if err != nil {
			return
		}
		results[i] = summarizeNode(n)
	})
	var out []model.NodeSummary
	for _, r := range results {
		if r != nil {
			out = append(out, *r)
		}
	}
	return out
}

func summarizeNode(n *corev1.Node) *model.NodeSummary {
	sum := model.NodeSummary{Name: n.Name, KubeletVersion: n.Status.NodeInfo.KubeletVersion}
	if cpu := n.Status.Allocatable.Cpu(); cpu != nil {
		sum.AllocatableCPUM = cpu.MilliValue()
	}
	if mem := n.Status.Allocatable.Memory(); mem != nil {
		sum.AllocatableMemMi = mem.Value() / (1024 * 1024)
	}
	if cpu := n.Status.Capacity.Cpu(); cpu != nil {
		sum.CapacityCPUM = cpu.MilliValue()
	}
	if mem := n.Status.Capacity.Memory(); mem != nil {
		sum.CapacityMemMi = mem.Value() / (1024 * 1024)
	}
	for _, c := range n.Status.Conditions {
		switch c.Type {
		case corev1.NodeReady:
			sum.Ready = c.Status == corev1.ConditionTrue
		case corev1.NodeMemoryPressure:
			sum.MemoryPressure = c.Status == corev1.ConditionTrue
		case corev1.NodeDiskPressure:
			sum.DiskPressure = c.Status == corev1.ConditionTrue
		case corev1.NodePIDPressure:
			sum.PIDPressure = c.Status == corev1.ConditionTrue
		}
		sum.Conditions = append(sum.Conditions, fmt.Sprintf("%s=%s", c.Type, c.Status))
	}
	sum.Unschedulable = n.Spec.Unschedulable
	return &sum
}

// forEachLimited calls fn for 0..n-1 with at most limit calls running at once.
func forEachLimited(n, limit int, fn func(i int)) {
	var wg sync.WaitGroup
	sem := make(chan struct{}, limit)
	for i := 0; i < n; i++ {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			fn(i)
		}()
	}
	wg.Wait()
}

func (col *Collector) collectPodsOnNodes(ctx context.Context, nodes []model.NodeSummary, scoped []model.PodSummary) []model.PodSummary {
	scopedKeys := map[string]bool{}
	for _, p := range scoped {
		scopedKeys[p.Namespace+"/"+p.Name] = true
	}
	lists := make([][]corev1.Pod, len(nodes))
	forEachLimited(len(nodes), maxConcurrentNodeReads, func(i int) {
		list, err := col.Client.Clientset.CoreV1().Pods(metav1.NamespaceAll).List(ctx, metav1.ListOptions{
			FieldSelector: "spec.nodeName=" + nodes[i].Name,
		})
		if err == nil {
			lists[i] = list.Items
		}
	})
	var out []model.PodSummary
	seen := map[string]bool{}
	for _, items := range lists {
		for _, pod := range items {
			if pod.Status.Phase == corev1.PodSucceeded || pod.Status.Phase == corev1.PodFailed {
				continue
			}
			key := pod.Namespace + "/" + pod.Name
			if scopedKeys[key] || seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, summarizePod(pod))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Node != out[j].Node {
			return out[i].Node < out[j].Node
		}
		return out[i].Namespace+"/"+out[i].Name < out[j].Namespace+"/"+out[j].Name
	})
	return out
}

func podConfigRefs(pod corev1.Pod) []model.ResourceRef {
	var refs []model.ResourceRef
	for _, v := range pod.Spec.Volumes {
		if v.ConfigMap != nil {
			refs = append(refs, model.ResourceRef{Kind: "ConfigMap", Name: v.ConfigMap.Name, Namespace: pod.Namespace, UsedBy: pod.Name})
		}
	}
	for _, c := range append(pod.Spec.InitContainers, pod.Spec.Containers...) {
		for _, e := range c.Env {
			if e.ValueFrom != nil && e.ValueFrom.ConfigMapKeyRef != nil {
				name := e.ValueFrom.ConfigMapKeyRef.Name
				refs = append(refs, model.ResourceRef{Kind: "ConfigMap", Name: name, Namespace: pod.Namespace, UsedBy: pod.Name})
			}
		}
		for _, ef := range c.EnvFrom {
			if ef.ConfigMapRef != nil {
				refs = append(refs, model.ResourceRef{Kind: "ConfigMap", Name: ef.ConfigMapRef.Name, Namespace: pod.Namespace, UsedBy: pod.Name})
			}
		}
	}
	return refs
}

func podSecretRefs(pod corev1.Pod) []model.ResourceRef {
	var refs []model.ResourceRef
	for _, v := range pod.Spec.Volumes {
		if v.Secret != nil {
			refs = append(refs, model.ResourceRef{Kind: "Secret", Name: v.Secret.SecretName, Namespace: pod.Namespace, UsedBy: pod.Name})
		}
	}
	for _, c := range append(pod.Spec.InitContainers, pod.Spec.Containers...) {
		for _, e := range c.Env {
			if e.ValueFrom != nil && e.ValueFrom.SecretKeyRef != nil {
				name := e.ValueFrom.SecretKeyRef.Name
				refs = append(refs, model.ResourceRef{Kind: "Secret", Name: name, Namespace: pod.Namespace, UsedBy: pod.Name})
			}
		}
		for _, ef := range c.EnvFrom {
			if ef.SecretRef != nil {
				refs = append(refs, model.ResourceRef{Kind: "Secret", Name: ef.SecretRef.Name, Namespace: pod.Namespace, UsedBy: pod.Name})
			}
		}
	}
	return refs
}

func podPVCRefs(pod corev1.Pod) []model.ResourceRef {
	var refs []model.ResourceRef
	for _, v := range pod.Spec.Volumes {
		if v.PersistentVolumeClaim != nil {
			refs = append(refs, model.ResourceRef{Kind: "PVC", Name: v.PersistentVolumeClaim.ClaimName, Namespace: pod.Namespace, UsedBy: pod.Name})
		}
	}
	return refs
}

func matchesWorkload(deployNames []string, rsName string, owners []metav1.OwnerReference) bool {
	if len(deployNames) == 0 {
		return true
	}
	for _, o := range owners {
		if o.Kind == "Deployment" && stringSliceContains(deployNames, o.Name) {
			return true
		}
	}
	for _, d := range deployNames {
		if strings.Contains(rsName, d) {
			return true
		}
	}
	return false
}

func podMatchesQuery(pod corev1.Pod, deployNames []string, selectors []labels.Selector) bool {
	if len(deployNames) == 0 && len(selectors) == 0 {
		return true
	}
	for _, o := range pod.OwnerReferences {
		if o.Kind == "ReplicaSet" || o.Kind == "Deployment" {
			for _, d := range deployNames {
				if strings.Contains(o.Name, d) || strings.Contains(pod.Name, d) {
					return true
				}
			}
		}
	}
	for _, s := range selectors {
		if s.Matches(labels.Set(pod.Labels)) {
			return true
		}
	}
	for _, d := range deployNames {
		if strings.Contains(pod.Name, d) {
			return true
		}
	}
	return false
}

func ingressMatches(ing networkingv1.Ingress, deployNames []string) bool {
	if len(deployNames) == 0 {
		return true
	}
	for _, b := range summarizeIngress(ing).Backends {
		for _, d := range deployNames {
			if strings.Contains(b, d) {
				return true
			}
		}
	}
	return false
}

func hpaMatches(h autoscalingv2.HorizontalPodAutoscaler, deployNames []string) bool {
	if len(deployNames) == 0 {
		return true
	}
	return stringSliceContains(deployNames, h.Spec.ScaleTargetRef.Name)
}

func selectorMatchesAny(selectors []labels.Selector, set labels.Set) bool {
	for _, s := range selectors {
		if s.Matches(set) {
			return true
		}
	}
	return false
}

func stringSliceContains(ss []string, v string) bool {
	for _, s := range ss {
		if s == v {
			return true
		}
	}
	return false
}

func deref32(p *int32) int32 {
	if p == nil {
		return 0
	}
	return *p
}
