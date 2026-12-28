package reach

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	corev1 "k8s.io/api/core/v1"
	discoveryv1 "k8s.io/api/discovery/v1"
	networkingv1 "k8s.io/api/networking/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"

	"github.com/glnreddy421/klew/v2/internal/kube"
)

// maxPods caps the destination pods checked; a Service's pods nearly always
// share their labels, so more adds nothing.
const maxPods = 50

// Request asks whether From can connect to To.
type Request struct {
	Namespace string
	// From is a workload or pod, e.g. "deploy/checkout" or "checkout".
	From string
	// To is a Service, workload or pod: "payments", "svc/payments",
	// "payments:8080" or, for another namespace, "payments.billing".
	To string
	// ToNamespace is To's namespace; empty means Namespace.
	ToNamespace string
	// Port is a number or name; empty uses the only port To has.
	Port string
	// Protocol is TCP (the default), UDP or SCTP.
	Protocol string
}

// target is a resolved side: its pods and, for a Service, the Service.
type target struct {
	Endpoint
	pods []Pod
	svc  *corev1.Service
	// planned means the workload has no pods, so its template stands in.
	planned bool
}

// Check reads what it needs from the cluster and answers req.
func Check(ctx context.Context, c *kube.Client, req Request) (Result, error) {
	ck := &checker{ctx: ctx, c: c}
	return ck.run(req)
}

type checker struct {
	ctx context.Context
	c   *kube.Client
	res Result
}

func (k *checker) step(name string, s Status, detail string, objects ...string) {
	k.res.Steps = append(k.res.Steps, Step{Name: name, Status: s, Detail: detail, Objects: objects})
}

func (k *checker) caveat(format string, args ...any) {
	s := fmt.Sprintf(format, args...)
	for _, have := range k.res.Caveats {
		if have == s {
			return
		}
	}
	k.res.Caveats = append(k.res.Caveats, s)
}

func (k *checker) run(req Request) (Result, error) {
	proto, err := parseProtocol(req.Protocol)
	if err != nil {
		return Result{}, err
	}
	toName, toNS, port, err := parseDestination(req)
	if err != nil {
		return Result{}, err
	}
	from, err := k.resolve(req.Namespace, req.From, false)
	if err != nil {
		return Result{}, err
	}
	to, err := k.resolve(toNS, toName, true)
	if err != nil {
		return Result{}, err
	}
	k.res.Protocol = string(proto)

	src := from.pods[0]
	from.Pods = []string{src.Name}
	k.res.From, k.res.To = from.Endpoint, to.Endpoint
	if from.planned {
		k.step("Source", Note, fmt.Sprintf("%s has no pods now, so its pod template is used", from.Endpoint))
	}

	if to.svc != nil {
		return k.toService(src, to, port, proto)
	}
	n, label, err := podPort(to, port, proto)
	if err != nil {
		return Result{}, err
	}
	k.res.Port = label
	if to.planned {
		k.step("Destination", StatusBlock, fmt.Sprintf("%s has no pods, so nothing answers", to.Endpoint))
	} else if !anyReady(to.pods) {
		k.step("Destination", Note, fmt.Sprintf("none of the pods of %s is ready; they may not answer", to.Endpoint))
	}
	ports := make([]int32, len(to.pods))
	for i := range ports {
		ports[i] = n
	}
	k.policies(src, to.pods, ports, proto, false)
	return k.finish(), nil
}

// toService follows the Service to its pods, then checks the policies there.
func (k *checker) toService(src Pod, to target, port string, proto corev1.Protocol) (Result, error) {
	svc := to.svc
	obj := object("Service", svc.Namespace, svc.Name)
	if svc.Spec.Type == corev1.ServiceTypeExternalName {
		k.res.Port = port
		k.step("Service", Unknown, fmt.Sprintf("it points outside the cluster, to %s; Klew only checks connections between pods", svc.Spec.ExternalName), obj)
		return k.finish(), nil
	}
	sp, err := servicePort(svc, port, proto)
	if err != nil {
		var noPort errNoPort
		if !errors.As(err, &noPort) {
			return Result{}, err
		}
		k.res.Port = port + "/" + string(proto)
		k.step("Service port", StatusBlock, err.Error(), obj)
		return k.finish(), nil
	}
	k.res.Port = fmt.Sprintf("%d/%s", sp.Port, proto)
	targetText := sp.TargetPort.String()
	if targetText == "0" || targetText == "" {
		targetText = strconv.Itoa(int(sp.Port))
	}

	backends := k.backends(svc, to.pods)
	headless := svc.Spec.ClusterIP == corev1.ClusterIPNone
	detail := fmt.Sprintf("port %d goes to port %s on the pods", sp.Port, targetText)
	if headless {
		detail = "it is headless: its name resolves to the pods' own addresses, so ports are not translated"
	}
	switch {
	case len(svc.Spec.Selector) == 0 && len(backends) == 0:
		k.step("Service", Unknown, "it has no selector, so its endpoints are managed by hand or by a controller; Klew cannot tell which pods they are", obj)
		return k.finish(), nil
	case len(to.pods) == 0 && len(backends) == 0:
		k.step("Service", StatusBlock, fmt.Sprintf("its selector %s matches no pods, so nothing answers", labelText(svc.Spec.Selector)), obj)
		return k.finish(), nil
	}
	ready := make([]Pod, 0, len(backends))
	for _, p := range backends {
		if p.Ready {
			ready = append(ready, p)
		}
	}
	switch {
	case len(ready) == 0 && !svc.Spec.PublishNotReadyAddresses:
		k.step("Service", StatusBlock, fmt.Sprintf("%s, but it has no ready endpoints: none of its %d pods is ready", detail, max(len(backends), len(to.pods))), obj)
		if len(backends) == 0 {
			backends = to.pods
		}
	default:
		if len(ready) > 0 {
			backends = ready
		}
		k.step("Service", OK, fmt.Sprintf("%s; %d ready", detail, len(ready)), obj)
	}

	var pods []Pod
	var ports []int32
	for _, p := range backends[:min(len(backends), maxPods)] {
		n, ok := targetPort(p, sp, proto)
		if headless {
			n, ok = sp.Port, true
		}
		if !ok {
			k.step("Service port", StatusBlock, fmt.Sprintf("targetPort %q is not the name of any %s port on pod %s", targetText, proto, p.Name), obj, object("Pod", p.Namespace, p.Name))
			continue
		}
		pods, ports = append(pods, p), append(ports, n)
	}
	if headless && len(pods) > 0 {
		if n, ok := targetPort(pods[0], sp, proto); ok && n != sp.Port {
			k.step("Service port", StatusBlock, fmt.Sprintf("the Service is headless, so port %d is used on the pods as it is, but its targetPort is %d; connect to %d instead", sp.Port, n, n), obj)
		}
	}
	if len(pods) > 0 {
		if undeclared(pods[0], ports[0], proto) {
			k.step("Container port", Note, fmt.Sprintf("no container of pod %s declares port %d; declaring it is optional, but check the app listens there", pods[0].Name, ports[0]), object("Pod", pods[0].Namespace, pods[0].Name))
		}
		k.policies(src, pods, ports, proto, true)
	}
	return k.finish(), nil
}

// policies checks egress from src and ingress to each of pods, each on the
// port of the same index.
func (k *checker) policies(src Pod, pods []Pod, ports []int32, proto corev1.Protocol, byName bool) {
	k.res.To.Pods = nil
	for _, p := range pods {
		k.res.To.Pods = append(k.res.To.Pods, p.Name)
	}
	dstNS := pods[0].Namespace
	srcPolicies, srcErr := k.networkPolicies(src.Namespace)
	dstPolicies, dstErr := srcPolicies, srcErr
	if dstNS != src.Namespace {
		dstPolicies, dstErr = k.networkPolicies(dstNS)
	}
	srcNS, dstNSInfo := k.namespace(src.Namespace), k.namespace(dstNS)

	switch {
	case src.HostNetwork:
		k.step("Outgoing rules", Unknown, fmt.Sprintf("pod %s uses the node's network, where NetworkPolicies generally do not apply", src.Name), object("Pod", src.Namespace, src.Name))
	case srcErr != nil:
		k.step("Outgoing rules", Unknown, srcErr.Error())
	default:
		k.direction("Outgoing rules", networkingv1.PolicyTypeEgress, src, pods, ports, proto, srcPolicies, dstNSInfo)
		if byName {
			k.dns(src, srcPolicies)
		}
	}
	switch {
	case pods[0].HostNetwork:
		k.step("Incoming rules", Unknown, fmt.Sprintf("pod %s uses the node's network, where NetworkPolicies generally do not apply", pods[0].Name), object("Pod", dstNS, pods[0].Name))
	case dstErr != nil:
		k.step("Incoming rules", Unknown, dstErr.Error())
	default:
		k.direction("Incoming rules", networkingv1.PolicyTypeIngress, src, pods, ports, proto, dstPolicies, srcNS)
	}
	k.otherPolicies(src.Namespace, dstNS)
}

// direction adds the step for one side: egress from src, or ingress to pods.
func (k *checker) direction(name string, dir networkingv1.PolicyType, src Pod, pods []Pod, ports []int32, proto corev1.Protocol, policies []networkingv1.NetworkPolicy, peerNS Namespace) {
	var blocked, passed []Pod
	var last, firstBlocked policySide
	blockedPort := int32(0)
	unsure := ""
	for i, dst := range pods {
		subject, peer := dst, src
		if dir == networkingv1.PolicyTypeEgress {
			subject, peer = src, dst
		}
		side := evalPolicies(policies, dir, subject, peer, dst, peerNS, ports[i], proto)
		switch side.allow {
		case StatusBlock:
			if len(blocked) == 0 {
				firstBlocked, blockedPort = side, ports[i]
			}
			blocked = append(blocked, dst)
		case Unknown:
			unsure = side.unsure
		default:
			passed = append(passed, dst)
			last = side
		}
		if side.viaIP && side.allow == OK {
			k.caveat("NetworkPolicy %s allows this only through an ipBlock; some network plugins, such as Cilium, do not apply ipBlock to pods", side.allowing)
		}
	}
	subject := src
	if dir == networkingv1.PolicyTypeIngress {
		subject = pods[0]
		if len(blocked) > 0 {
			subject = blocked[0]
		}
	}
	objs := func(nps []networkingv1.NetworkPolicy) []string {
		var out []string
		for _, np := range nps {
			out = append(out, object("NetworkPolicy", np.Namespace, np.Name))
		}
		return out
	}
	switch {
	case len(blocked) > 0:
		peer, verb := src, "from"
		if dir == networkingv1.PolicyTypeEgress {
			peer, verb = blocked[0], "to"
		}
		direction := "incoming"
		if dir == networkingv1.PolicyTypeEgress {
			direction = "outgoing"
		}
		names := make([]string, 0, len(firstBlocked.selecting))
		for _, np := range firstBlocked.selecting {
			names = append(names, np.Name)
		}
		detail := fmt.Sprintf("%s %s traffic of pod %s, and no rule allows traffic %s pod %s (%s, namespace %s) on port %d/%s. Allowed: %s",
			restricts(names), direction, subject.Name, verb, peer.Name, labelText(peer.Labels), peer.Namespace, blockedPort, proto, describePeers(firstBlocked.selecting, dir))
		s := StatusBlock
		if len(passed) > 0 {
			s = StatusPartial
			detail = fmt.Sprintf("%d of %d pods are blocked. %s", len(blocked), len(pods), detail)
		}
		k.step(name, s, detail, objs(firstBlocked.selecting)...)
	case unsure != "":
		k.step(name, Unknown, unsure+", so a policy that depends on them cannot be decided")
	case len(last.selecting) == 0:
		k.step(name, OK, fmt.Sprintf("no NetworkPolicy restricts it in namespace %s", subject.Namespace))
	default:
		k.step(name, OK, fmt.Sprintf("NetworkPolicy %s allows it", last.allowing), object("NetworkPolicy", subject.Namespace, last.allowing))
	}
}

func restricts(names []string) string {
	if len(names) == 1 {
		return "NetworkPolicy " + names[0] + " restricts"
	}
	return "NetworkPolicies " + strings.Join(names, ", ") + " restrict"
}

// dns checks that src may ask the cluster's DNS, without which the Service's
// name does not resolve and the connection never starts.
func (k *checker) dns(src Pod, policies []networkingv1.NetworkPolicy) {
	restricted := false
	for _, np := range policies {
		restricted = restricted || hasType(np, networkingv1.PolicyTypeEgress) && selects(&np.Spec.PodSelector, src.Labels)
	}
	if !restricted {
		return
	}
	const dnsNS = "kube-system"
	pods, err := k.listPods(dnsNS, "k8s-app=kube-dns")
	if err != nil || len(pods) == 0 {
		k.step("DNS", Unknown, "outgoing traffic is restricted, and the cluster's DNS pods could not be found to check that names still resolve")
		return
	}
	var side policySide
	for _, proto := range []corev1.Protocol{corev1.ProtocolUDP, corev1.ProtocolTCP} {
		port, ok := namedPort(pods[0], map[corev1.Protocol]string{corev1.ProtocolUDP: "dns", corev1.ProtocolTCP: "dns-tcp"}[proto], proto)
		if !ok {
			port = 53
		}
		side = evalPolicies(policies, networkingv1.PolicyTypeEgress, src, pods[0], pods[0], k.namespace(dnsNS), port, proto)
		if side.allow != StatusBlock {
			break
		}
	}
	var objs []string
	for _, np := range side.selecting {
		objs = append(objs, object("NetworkPolicy", np.Namespace, np.Name))
	}
	switch side.allow {
	case StatusBlock:
		k.step("DNS", StatusBlock, fmt.Sprintf("outgoing rules do not let pod %s reach the cluster's DNS (pods k8s-app=kube-dns in %s, port 53), so the Service's name does not resolve", src.Name, dnsNS), objs...)
	case Unknown:
		k.step("DNS", Unknown, side.unsure)
	default:
		k.step("DNS", OK, "outgoing rules allow the cluster's DNS", objs...)
	}
}

func (k *checker) finish() Result {
	r := &k.res
	var blocked, partial, unknown, policy *Step
	for i := range r.Steps {
		s := &r.Steps[i]
		switch s.Status {
		case StatusBlock:
			if blocked == nil {
				blocked = s
			}
		case StatusPartial:
			partial = s
		case Unknown:
			if unknown == nil {
				unknown = s
			}
		}
		if (s.Status == StatusBlock || s.Status == StatusPartial) && (strings.HasSuffix(s.Name, "rules") || s.Name == "DNS") {
			policy = s
		}
	}
	what := fmt.Sprintf("%s → %s", r.From, r.To)
	if r.Port != "" {
		what += " on " + r.Port
	}
	switch {
	case blocked != nil:
		r.Verdict, r.Summary = Blocked, what+" is blocked: "+blocked.Detail
	case partial != nil:
		r.Verdict, r.Summary = Partial, what+" works only for some pods: "+partial.Detail
	case unknown != nil:
		r.Verdict, r.Summary = Unclear, what+" cannot be decided: "+unknown.Detail
	default:
		r.Verdict, r.Summary = Allowed, what+": nothing Klew checked blocks it"
	}
	if policy != nil {
		k.caveat("a NetworkPolicy only takes effect if the cluster's network plugin enforces it")
	}
	k.caveat("this reads the cluster's objects; no traffic was sent, so an app that is not listening, a node firewall or a service mesh can still stop the connection")
	return *r
}

// ---- reading the cluster

func (k *checker) namespace(name string) Namespace {
	ns, err := k.c.Clientset.CoreV1().Namespaces().Get(k.ctx, name, metav1.GetOptions{})
	if err != nil {
		return Namespace{Name: name, Labels: map[string]string{nameLabel: name}, Partial: true}
	}
	out := Namespace{Name: name, Labels: map[string]string{nameLabel: name}}
	for key, v := range ns.Labels {
		out.Labels[key] = v
	}
	return out
}

func (k *checker) networkPolicies(ns string) ([]networkingv1.NetworkPolicy, error) {
	l, err := k.c.Clientset.NetworkingV1().NetworkPolicies(ns).List(k.ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("the NetworkPolicies of namespace %s could not be read: %w", ns, err)
	}
	sort.Slice(l.Items, func(i, j int) bool { return l.Items[i].Name < l.Items[j].Name })
	return l.Items, nil
}

// otherPolicyGroups are policy APIs Klew does not evaluate. When a cluster
// has objects of them, an answer of "allowed" would be a guess.
var otherPolicyGroups = map[string]map[string]bool{
	"cilium.io":                {"ciliumnetworkpolicies": true, "ciliumclusterwidenetworkpolicies": true},
	"crd.projectcalico.org":    {"networkpolicies": true, "globalnetworkpolicies": true},
	"projectcalico.org":        {"networkpolicies": true, "globalnetworkpolicies": true},
	"policy.networking.k8s.io": {"adminnetworkpolicies": true, "baselineadminnetworkpolicies": true, "clusternetworkpolicies": true},
	"crd.antrea.io":            {"networkpolicies": true, "clusternetworkpolicies": true},
	"security.istio.io":        {"authorizationpolicies": true},
	"networking.k8s.aws":       {"applicationnetworkpolicies": true, "clusternetworkpolicies": true, "clusterpolicyendpoints": true},
}

func (k *checker) otherPolicies(namespaces ...string) {
	resources, err := kube.DiscoverResources(k.c)
	if err != nil {
		k.caveat("the cluster's API types could not be listed, so policies other than NetworkPolicy are not ruled out")
		return
	}
	seen := map[string]bool{}
	var found, unread []string
	for _, r := range resources {
		if !otherPolicyGroups[r.Group][r.Resource] || seen[r.Group+"/"+r.Resource] {
			continue
		}
		seen[r.Group+"/"+r.Resource] = true
		scopes := []string{""}
		if r.Namespaced {
			scopes = []string{namespaces[0]}
			if namespaces[1] != namespaces[0] {
				scopes = append(scopes, namespaces[1])
			}
		}
		for _, ns := range scopes {
			l, err := kube.ListResources(k.ctx, k.c, r, kube.ResourceListOptions{Namespace: ns, Limit: 1})
			if err != nil {
				if !apierrors.IsNotFound(err) {
					unread = append(unread, r.Kind)
				}
				break
			}
			if len(l.Objects) > 0 {
				found = append(found, r.Kind)
				break
			}
		}
	}
	sort.Strings(found)
	if len(found) > 0 {
		k.step("Other policies", Unknown, fmt.Sprintf("this cluster also has %s objects that may apply here, which Klew does not evaluate", strings.Join(found, ", ")))
	}
	sort.Strings(unread)
	if len(unread) > 0 {
		k.step("Other policies", Unknown, fmt.Sprintf("%s objects could not be read, so they may also apply", strings.Join(unread, ", ")))
	}
}

func (k *checker) listPods(ns, selector string) ([]Pod, error) {
	l, err := k.c.Clientset.CoreV1().Pods(ns).List(k.ctx, metav1.ListOptions{LabelSelector: selector})
	if err != nil {
		return nil, fmt.Errorf("list pods in %s: %w", ns, err)
	}
	var out []Pod
	for _, p := range l.Items {
		if p.DeletionTimestamp != nil || p.Status.Phase == corev1.PodSucceeded || p.Status.Phase == corev1.PodFailed {
			continue
		}
		out = append(out, toPod(p))
	}
	// Ready pods first, so the pod that stands for the rest is a working one.
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Ready != out[j].Ready {
			return out[i].Ready
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// backends are the Service's pods according to its EndpointSlices; when those
// cannot be read, the pods its selector matches.
func (k *checker) backends(svc *corev1.Service, selected []Pod) []Pod {
	l, err := k.c.Clientset.DiscoveryV1().EndpointSlices(svc.Namespace).List(k.ctx, metav1.ListOptions{
		LabelSelector: discoveryv1.LabelServiceName + "=" + svc.Name,
	})
	if err != nil {
		k.caveat("the Service's EndpointSlices could not be read, so its selector and the pods' readiness were used")
		return selected
	}
	byName := map[string]Pod{}
	for _, p := range selected {
		byName[p.Name] = p
	}
	var out []Pod
	seen := map[string]bool{}
	for _, s := range l.Items {
		for _, ep := range s.Endpoints {
			if ep.TargetRef == nil || ep.TargetRef.Kind != "Pod" || seen[ep.TargetRef.Name] {
				continue
			}
			p, ok := byName[ep.TargetRef.Name]
			if !ok {
				if len(svc.Spec.Selector) > 0 {
					continue // being deleted
				}
				obj, err := k.c.Clientset.CoreV1().Pods(svc.Namespace).Get(k.ctx, ep.TargetRef.Name, metav1.GetOptions{})
				if err != nil {
					continue
				}
				p = toPod(*obj)
			}
			seen[p.Name] = true
			p.Ready = ep.Conditions.Ready == nil || *ep.Conditions.Ready
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func toPod(p corev1.Pod) Pod {
	out := Pod{Name: p.Name, Namespace: p.Namespace, Labels: p.Labels, HostNetwork: p.Spec.HostNetwork}
	for _, ip := range p.Status.PodIPs {
		out.IPs = append(out.IPs, ip.IP)
	}
	if len(out.IPs) == 0 && p.Status.PodIP != "" {
		out.IPs = []string{p.Status.PodIP}
	}
	for _, c := range p.Status.Conditions {
		if c.Type == corev1.PodReady {
			out.Ready = c.Status == corev1.ConditionTrue
		}
	}
	out.Ports = specPorts(p.Spec)
	return out
}

func specPorts(s corev1.PodSpec) []corev1.ContainerPort {
	var out []corev1.ContainerPort
	for _, c := range s.Containers {
		out = append(out, c.Ports...)
	}
	for _, c := range s.InitContainers { // sidecars
		if c.RestartPolicy != nil && *c.RestartPolicy == corev1.ContainerRestartPolicyAlways {
			out = append(out, c.Ports...)
		}
	}
	return out
}

// resolve finds the object ref names. A bare name is tried as a Service
// first for a destination, and as a workload before a pod.
func (k *checker) resolve(ns, ref string, destination bool) (target, error) {
	kind, name, free := kube.ParseQuery(ref)
	if free != "" {
		name = free
	}
	if name == "" {
		return target{}, fmt.Errorf("name a workload, pod or Service on both sides")
	}
	kinds := []string{kind}
	if kind == "" {
		kinds = []string{"Deployment", "StatefulSet", "DaemonSet", "Job", "Pod"}
		if destination {
			kinds = append([]string{"Service"}, kinds...)
		}
	}
	for _, kd := range kinds {
		t, err := k.get(kd, ns, name, destination)
		if apierrors.IsNotFound(err) {
			continue
		}
		if err != nil {
			return target{}, err
		}
		return t, nil
	}
	if kind != "" {
		return target{}, fmt.Errorf("%s %q not found in namespace %q", kind, name, ns)
	}
	return target{}, fmt.Errorf("no workload, pod or Service named %q in namespace %q", name, ns)
}

func (k *checker) get(kind, ns, name string, destination bool) (target, error) {
	cs := k.c.Clientset
	t := target{Endpoint: Endpoint{Kind: kind, Name: name, Namespace: ns}}
	var sel *metav1.LabelSelector
	var tmpl corev1.PodTemplateSpec
	switch kind {
	case "Service":
		if !destination {
			return t, fmt.Errorf("a Service does not open connections; name the workload or pod that does")
		}
		svc, err := cs.CoreV1().Services(ns).Get(k.ctx, name, metav1.GetOptions{})
		if err != nil {
			return t, err
		}
		t.svc = svc
		if len(svc.Spec.Selector) == 0 {
			return t, nil
		}
		t.pods, err = k.listPods(ns, labels.SelectorFromSet(svc.Spec.Selector).String())
		return t, err
	case "Pod":
		p, err := cs.CoreV1().Pods(ns).Get(k.ctx, name, metav1.GetOptions{})
		if err != nil {
			return t, err
		}
		t.pods = []Pod{toPod(*p)}
		return t, nil
	case "Deployment":
		o, err := cs.AppsV1().Deployments(ns).Get(k.ctx, name, metav1.GetOptions{})
		if err != nil {
			return t, err
		}
		sel, tmpl = o.Spec.Selector, o.Spec.Template
	case "StatefulSet":
		o, err := cs.AppsV1().StatefulSets(ns).Get(k.ctx, name, metav1.GetOptions{})
		if err != nil {
			return t, err
		}
		sel, tmpl = o.Spec.Selector, o.Spec.Template
	case "DaemonSet":
		o, err := cs.AppsV1().DaemonSets(ns).Get(k.ctx, name, metav1.GetOptions{})
		if err != nil {
			return t, err
		}
		sel, tmpl = o.Spec.Selector, o.Spec.Template
	case "Job":
		o, err := cs.BatchV1().Jobs(ns).Get(k.ctx, name, metav1.GetOptions{})
		if err != nil {
			return t, err
		}
		sel, tmpl = o.Spec.Selector, o.Spec.Template
	case "CronJob":
		o, err := cs.BatchV1().CronJobs(ns).Get(k.ctx, name, metav1.GetOptions{})
		if err != nil {
			return t, err
		}
		tmpl = o.Spec.JobTemplate.Spec.Template
	default:
		return t, fmt.Errorf("%s is not supported; use a Service, Deployment, StatefulSet, DaemonSet, Job, CronJob or Pod", kind)
	}
	if sel != nil {
		s, err := metav1.LabelSelectorAsSelector(sel)
		if err != nil {
			return t, err
		}
		if t.pods, err = k.listPods(ns, s.String()); err != nil {
			return t, err
		}
	}
	if len(t.pods) == 0 {
		t.planned = true
		t.pods = []Pod{{Name: name + " (template)", Namespace: ns, Labels: tmpl.Labels, HostNetwork: tmpl.Spec.HostNetwork, Ports: specPorts(tmpl.Spec)}}
	}
	return t, nil
}
