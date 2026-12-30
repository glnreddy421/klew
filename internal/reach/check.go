package reach

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	discoveryv1 "k8s.io/api/discovery/v1"
	networkingv1 "k8s.io/api/networking/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"

	"github.com/glnreddy421/klew/v2/internal/kube"
)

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
	// reachable: at least one destination pod passes both sides' policies.
	reachable bool
	// otherEndpoints: the Service has endpoints that are not pods Klew can
	// read, so what blocks its pods may not block the Service.
	otherEndpoints bool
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
	pods, ports, label, err := podPorts(to, port, proto)
	if err != nil {
		return Result{}, err
	}
	k.res.Port = label
	if to.planned {
		k.step("Destination", StatusBlock, fmt.Sprintf("%s has no pods, so nothing answers", to.Endpoint))
	} else if !anyReady(to.pods) {
		k.step("Destination", Note, fmt.Sprintf("none of the pods of %s is ready; they may not answer", to.Endpoint))
	}
	if n := len(to.pods) - len(pods); n > 0 {
		k.step("Container port", Note, fmt.Sprintf("%d of %d pods have no %s port named %q, so they are left out", n, len(to.pods), proto, port))
	}
	k.policies(src, pods, ports, proto, false)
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

	backends, notPods := k.backends(svc, sp, proto, to.pods)
	headless := svc.Spec.ClusterIP == corev1.ClusterIPNone
	detail := fmt.Sprintf("port %d goes to port %s on the pods", sp.Port, targetText)
	if headless {
		detail = "it is headless: its name resolves to the pods' own addresses, so ports are not translated"
	}
	switch {
	case len(svc.Spec.Selector) == 0 && len(backends) == 0:
		k.step("Service", Unknown, "it has no selector, so its endpoints are managed by hand or by a controller; Klew cannot tell which pods they are", obj)
		return k.finish(), nil
	case notPods > 0:
		k.otherEndpoints = true
		k.step("Service", Unknown, fmt.Sprintf("it has no selector, and %d of its endpoints are not pods Klew can read, so they are not checked", notPods), obj)
	case len(to.pods) == 0 && len(backends) == 0:
		k.step("Service", StatusBlock, fmt.Sprintf("its selector %s matches no pods, so nothing answers", labelText(svc.Spec.Selector)), obj)
		return k.finish(), nil
	}
	ready := make([]backend, 0, len(backends))
	for _, p := range backends {
		if p.Ready {
			ready = append(ready, p)
		}
	}
	switch {
	case len(ready) == 0 && !svc.Spec.PublishNotReadyAddresses:
		k.step("Service", StatusBlock, fmt.Sprintf("%s, but it has no ready endpoints: none of its %d pods is ready", detail, max(len(backends), len(to.pods))), obj)
		if len(backends) == 0 {
			backends = asBackends(to.pods)
		}
	default:
		if !svc.Spec.PublishNotReadyAddresses {
			backends = ready
		}
		k.step("Service", OK, fmt.Sprintf("%s; %d ready", detail, len(ready)), obj)
	}

	pods, ports := k.servedPorts(svc, sp, proto, targetText, backends)
	if headless && len(pods) > 0 {
		if n, ok := targetPort(pods[0], sp, proto); ok && n != sp.Port {
			// The pods may listen on both; a declared port says they do.
			s := Unknown
			if !undeclared(pods[0], sp.Port, proto) {
				s = Note
			}
			k.step("Service port", s, fmt.Sprintf("the Service is headless, so port %d is used on the pods as it is, not its targetPort %d; if nothing listens on %d, connect to %d instead", sp.Port, n, sp.Port, n), obj)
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

// servedPorts are the pods that serve the Service port, and the port it leads
// to on each.
func (k *checker) servedPorts(svc *corev1.Service, sp corev1.ServicePort, proto corev1.Protocol, targetText string, backends []backend) (pods []Pod, ports []int32) {
	var unserved []Pod
	for _, b := range backends {
		n, ok := b.port, b.port != 0
		if !ok && !b.unserved {
			n, ok = targetPort(b.Pod, sp, proto)
		}
		if svc.Spec.ClusterIP == corev1.ClusterIPNone {
			n, ok = sp.Port, true
		}
		if !ok {
			unserved = append(unserved, b.Pod)
			continue
		}
		pods, ports = append(pods, b.Pod), append(ports, n)
	}
	if len(unserved) > 0 {
		// Without that port a pod gets no traffic from the Service; the rest do.
		s, p := StatusBlock, unserved[0]
		if len(pods) > 0 {
			s = Note
		}
		detail := fmt.Sprintf("targetPort %q is not the name of any %s port on pod %s", targetText, proto, p.Name)
		if len(svc.Spec.Selector) == 0 {
			detail = fmt.Sprintf("its endpoints do not list port %d for pod %s", sp.Port, p.Name)
		}
		k.step("Service port", s, detail, object("Service", svc.Namespace, svc.Name), object("Pod", p.Namespace, p.Name))
	}
	return pods, ports
}

// policies checks egress from src and ingress to each of pods, each on the
// port of the same index. A pod counts as reachable only when both sides let
// the connection through, so the two are combined pod by pod.
func (k *checker) policies(src Pod, pods []Pod, ports []int32, proto corev1.Protocol, byName bool) {
	k.res.To.Pods = nil
	for _, p := range pods {
		k.res.To.Pods = append(k.res.To.Pods, p.Name)
	}
	k.res.To.PodCount = len(pods)
	dstNS := pods[0].Namespace
	srcPolicies, srcErr := k.networkPolicies(src.Namespace)
	dstPolicies, dstErr := srcPolicies, srcErr
	if dstNS != src.Namespace {
		dstPolicies, dstErr = k.networkPolicies(dstNS)
	}
	srcNS, dstNSInfo := k.namespace(src.Namespace), k.namespace(dstNS)

	var out, in []Status
	switch {
	case src.HostNetwork:
		k.step("Outgoing rules", Unknown, onNodeNetwork(src), object("Pod", src.Namespace, src.Name))
		out = undecided(len(pods))
	case srcErr != nil:
		k.step("Outgoing rules", Unknown, srcErr.Error())
		out = undecided(len(pods))
	default:
		out = k.direction("Outgoing rules", networkingv1.PolicyTypeEgress, src, pods, ports, proto, srcPolicies, dstNSInfo)
		if byName {
			k.dns(src, srcPolicies, srcNS)
		}
	}
	if dstErr != nil {
		k.step("Incoming rules", Unknown, dstErr.Error())
		in = undecided(len(pods))
	} else {
		in = k.direction("Incoming rules", networkingv1.PolicyTypeIngress, src, pods, ports, proto, dstPolicies, srcNS)
	}
	k.bothWays(pods, out, in)
	k.otherPolicies(src.Namespace, dstNS)
}

func onNodeNetwork(p Pod) string {
	return fmt.Sprintf("pod %s uses the node's network, where NetworkPolicies generally do not apply", p.Name)
}

func undecided(n int) []Status {
	out := make([]Status, n)
	for i := range out {
		out[i] = Unknown
	}
	return out
}

// bothWays records whether any pod passes both sides, and says so when each
// side lets some pods through but never the same ones.
func (k *checker) bothWays(pods []Pod, out, in []Status) {
	var outBlocked, inBlocked []string
	stopped := 0
	for i, p := range pods {
		if out[i] == StatusBlock {
			outBlocked = append(outBlocked, p.Name)
		}
		if in[i] == StatusBlock {
			inBlocked = append(inBlocked, p.Name)
		}
		switch {
		case out[i] == StatusBlock || in[i] == StatusBlock:
			stopped++
		case out[i] == OK && in[i] == OK:
			k.reachable = true
		}
	}
	if stopped == len(pods) && len(outBlocked) < len(pods) && len(inBlocked) < len(pods) {
		k.step("Both rules", StatusBlock, fmt.Sprintf("no pod passes both sides: outgoing rules block %s, incoming rules block %s", list(outBlocked, 4), list(inBlocked, 4)))
	}
}

// direction adds the step for one side, egress from src or ingress to pods,
// and returns the outcome for each pod.
func (k *checker) direction(name string, dir networkingv1.PolicyType, src Pod, pods []Pod, ports []int32, proto corev1.Protocol, policies []networkingv1.NetworkPolicy, peerNS Namespace) []Status {
	egress := dir == networkingv1.PolicyTypeEgress
	outcomes := make([]Status, len(pods))
	var blocked, passed, unsure []Pod
	var last, firstBlocked policySide
	blockedPort := int32(0)
	why := ""
	for i, dst := range pods {
		subject, peer := dst, src
		if egress {
			subject, peer = src, dst
		}
		var side policySide
		if !egress && dst.HostNetwork {
			side = policySide{allow: Unknown, unsure: onNodeNetwork(dst)}
		} else {
			side = evalPolicies(policies, dir, subject, peer, dst, peerNS, ports[i], proto)
		}
		outcomes[i] = side.allow
		switch side.allow {
		case StatusBlock:
			if len(blocked) == 0 {
				firstBlocked, blockedPort = side, ports[i]
			}
			blocked = append(blocked, dst)
		case Unknown:
			unsure, why = append(unsure, dst), side.unsure
		default:
			passed = append(passed, dst)
			// A policy that allows it says more than there being none.
			if len(passed) == 1 || len(side.selecting) > 0 {
				last = side
			}
		}
		if side.viaIP && side.allow == OK {
			k.caveat("NetworkPolicy %s allows this only through an ipBlock; some network plugins, such as Cilium, do not apply ipBlock to pods", side.allowing)
		}
	}
	if len(blocked) == 0 {
		subject := src
		if !egress {
			subject = pods[0]
		}
		switch {
		case len(unsure) > 0:
			var objs []string
			if !egress && unsure[0].HostNetwork {
				objs = []string{object("Pod", unsure[0].Namespace, unsure[0].Name)}
			}
			k.step(name, Unknown, why, objs...)
		case len(last.selecting) == 0:
			k.step(name, OK, fmt.Sprintf("no NetworkPolicy restricts it in namespace %s", subject.Namespace))
		default:
			k.step(name, OK, fmt.Sprintf("NetworkPolicy %s allows it", last.allowing), object("NetworkPolicy", subject.Namespace, last.allowing))
		}
		return outcomes
	}

	subject, peer, verb, direction := blocked[0], src, "from", "incoming"
	if egress {
		subject, peer, verb, direction = src, blocked[0], "to", "outgoing"
	}
	names := make([]string, 0, len(firstBlocked.selecting))
	objs := make([]string, 0, len(firstBlocked.selecting))
	for _, np := range firstBlocked.selecting {
		names = append(names, np.Name)
		objs = append(objs, object("NetworkPolicy", np.Namespace, np.Name))
	}
	detail := fmt.Sprintf("%s %s traffic of pod %s, and no rule allows traffic %s pod %s (%s, namespace %s) on port %d/%s. Allowed: %s",
		restricts(names), direction, subject.Name, verb, peer.Name, labelText(peer.Labels), peer.Namespace, blockedPort, proto, describePeers(firstBlocked.selecting, dir))
	status := StatusBlock
	if len(blocked) < len(pods) {
		detail = fmt.Sprintf("%d of %d pods are blocked. %s", len(blocked), len(pods), detail)
		if len(unsure) > 0 {
			detail += fmt.Sprintf(". %d more cannot be decided: %s", len(unsure), why)
		}
		// With no pod known to pass, the undecided ones may all work or not.
		status = StatusPartial
		if len(passed) == 0 {
			status = Unknown
		}
	}
	k.step(name, status, detail, objs...)
	return outcomes
}

func restricts(names []string) string {
	if len(names) == 1 {
		return "NetworkPolicy " + names[0] + " restricts"
	}
	return "NetworkPolicies " + strings.Join(names, ", ") + " restrict"
}

const (
	dnsNS    = "kube-system"
	dnsLabel = "k8s-app=kube-dns"
)

// openness ranks a path by both of its sides: 0 blocked, 1 undecided, 2 open.
func openness(out, in policySide) int {
	switch {
	case out.allow == StatusBlock || in.allow == StatusBlock:
		return 0
	case out.allow == Unknown || in.allow == Unknown:
		return 1
	}
	return 2
}

// dnsSides evaluates both sides of src asking the DNS pod dst, over UDP or
// TCP, whichever gets further.
func dnsSides(src, dst Pod, policies, dnsPolicies []networkingv1.NetworkPolicy, srcNS, dstNS Namespace) (out, in policySide) {
	best := -1
	for _, proto := range []corev1.Protocol{corev1.ProtocolUDP, corev1.ProtocolTCP} {
		port, ok := namedPort(dst, map[corev1.Protocol]string{corev1.ProtocolUDP: "dns", corev1.ProtocolTCP: "dns-tcp"}[proto], proto)
		if !ok {
			port = 53
		}
		o := evalPolicies(policies, networkingv1.PolicyTypeEgress, src, dst, dst, dstNS, port, proto)
		i := evalPolicies(dnsPolicies, networkingv1.PolicyTypeIngress, dst, src, dst, srcNS, port, proto)
		if dst.HostNetwork {
			i = policySide{allow: OK}
		}
		if open := openness(o, i); open > best {
			best, out, in = open, o, i
		}
	}
	return out, in
}

// dnsBackends keeps those of pods, labelled as the cluster's DNS, that its
// Service sends lookups to. ok is false when that could not be told.
func (k *checker) dnsBackends(pods []Pod) (out []Pod, ok bool) {
	l, err := k.c.Clientset.CoreV1().Services(dnsNS).List(k.ctx, metav1.ListOptions{LabelSelector: dnsLabel})
	if err != nil {
		return pods, false
	}
	for _, p := range pods {
		if slices.ContainsFunc(l.Items, func(s corev1.Service) bool {
			return len(s.Spec.Selector) > 0 && labels.SelectorFromSet(s.Spec.Selector).Matches(labels.Set(p.Labels))
		}) {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return pods, false
	}
	return out, true
}

// dns checks that src may ask the cluster's DNS, without which the Service's
// name does not resolve and the connection never starts: src's outgoing rules
// and the DNS pods' incoming ones.
func (k *checker) dns(src Pod, policies []networkingv1.NetworkPolicy, srcNS Namespace) {
	if src.OtherDNS {
		k.step("DNS", Unknown, fmt.Sprintf("pod %s does not use the cluster's DNS (its dnsPolicy names other servers), so whether the Service's name resolves is not known", src.Name), object("Pod", src.Namespace, src.Name))
		return
	}
	restricted := false
	for _, np := range policies {
		restricted = restricted || hasType(np, networkingv1.PolicyTypeEgress) && selects(&np.Spec.PodSelector, src.Labels)
	}
	pods, err := k.listPods(dnsNS, dnsLabel)
	if err != nil || len(pods) == 0 {
		if restricted {
			k.step("DNS", Unknown, "outgoing traffic is restricted, and the cluster's DNS pods could not be found to check that names still resolve")
		} else if err != nil {
			k.caveat("namespace %s could not be read, so rules that keep pods from the cluster's DNS are not ruled out", dnsNS)
		}
		return
	}
	pods, members := k.dnsBackends(pods)
	dnsPolicies, err := k.networkPolicies(dnsNS)
	if err != nil {
		k.caveat("the NetworkPolicies of namespace %s could not be read, so rules that keep pods from the cluster's DNS are not ruled out", dnsNS)
	}
	ready := slices.DeleteFunc(slices.Clone(pods), func(p Pod) bool { return !p.Ready })
	if len(ready) > 0 {
		pods = ready
	}
	// One DNS pod that answers is enough: a lookup that is dropped is retried.
	var out, in policySide
	best, blocked := -1, 0
	dstNS := k.namespace(dnsNS)
	for _, dst := range pods {
		o, i := dnsSides(src, dst, policies, dnsPolicies, srcNS, dstNS)
		open := openness(o, i)
		if open == 0 {
			blocked++
		}
		if open > best {
			best, out, in = open, o, i
		}
	}
	if best == 2 && blocked > 0 && !members {
		k.step("DNS", Unknown, fmt.Sprintf("rules keep pod %s from %d of the %d pods labelled as the cluster's DNS, and the DNS Service could not be read to tell which of them answer", src.Name, blocked, len(pods)))
		return
	}
	if best > 0 && blocked > 0 {
		k.caveat("rules keep pod %s from %d of the cluster's %d DNS pods, so some lookups may be slow or fail", src.Name, blocked, len(pods))
	}
	objs := func(sides ...policySide) []string {
		var out []string
		for _, s := range sides {
			for _, np := range s.selecting {
				out = append(out, object("NetworkPolicy", np.Namespace, np.Name))
			}
		}
		return out
	}
	const where = "the cluster's DNS (pods " + dnsLabel + " in " + dnsNS + ", port 53)"
	switch {
	case out.allow == StatusBlock:
		k.step("DNS", StatusBlock, fmt.Sprintf("outgoing rules do not let pod %s reach %s, so the Service's name does not resolve", src.Name, where), objs(out)...)
	case in.allow == StatusBlock:
		k.step("DNS", StatusBlock, fmt.Sprintf("incoming rules of %s do not let pod %s in, so the Service's name does not resolve", where, src.Name), objs(in)...)
	case out.allow == Unknown:
		k.step("DNS", Unknown, out.unsure)
	case in.allow == Unknown:
		k.step("DNS", Unknown, in.unsure)
	case restricted:
		k.step("DNS", OK, "outgoing rules allow the cluster's DNS", objs(out, in)...)
	case len(in.selecting) > 0:
		k.step("DNS", OK, "the cluster's DNS accepts it", objs(in)...)
	}
}

func (k *checker) finish() Result {
	r := &k.res
	var blocked, partial, unknown, policy *Step
	certain := k.reachable
	for i := range r.Steps {
		s := &r.Steps[i]
		if s.Status == StatusBlock && k.otherEndpoints && s.Name != "DNS" {
			s.Status, certain = StatusPartial, false
		}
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
			// These hold for every pod, so none is known to be reachable.
			if s.Name == "Service port" || s.Name == "DNS" || s.Name == "Other policies" {
				certain = false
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
	case partial != nil && certain:
		r.Verdict, r.Summary = Partial, what+" works only for some pods: "+partial.Detail
	case unknown != nil:
		r.Verdict, r.Summary = Unclear, what+" cannot be decided: "+unknown.Detail
	case partial != nil:
		// Some pods are blocked, and none of the rest is known to be reachable.
		r.Verdict, r.Summary = Unclear, what+" cannot be decided: "+partial.Detail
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
	resources, failed, err := kube.DiscoverResources(k.ctx, k.c)
	if err != nil {
		k.step("Other policies", Unknown, "the cluster's API types could not be listed, so policies other than NetworkPolicy are not ruled out")
		return
	}
	var missing []string
	for _, gv := range failed {
		if group, _, _ := strings.Cut(gv, "/"); otherPolicyGroups[group] != nil {
			missing = append(missing, gv)
		}
	}
	if len(missing) > 0 {
		k.step("Other policies", Unknown, fmt.Sprintf("the cluster did not answer for %s, so policies of that kind may also apply", strings.Join(missing, ", ")))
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

// backend is a pod behind a Service. port is the one its EndpointSlice gives
// for the Service port, or 0 when that must come from the targetPort.
type backend struct {
	Pod
	port int32
	// unserved: a hand-made EndpointSlice lists the pod without that port.
	unserved bool
}

func asBackends(pods []Pod) []backend {
	out := make([]backend, len(pods))
	for i, p := range pods {
		out[i].Pod = p
	}
	return out
}

// backends are the Service's pods according to its EndpointSlices; when those
// cannot be read, the pods its selector matches. notPods counts endpoints of
// a Service without a selector that serve the port but are not pods, or could
// not be read.
func (k *checker) backends(svc *corev1.Service, sp corev1.ServicePort, proto corev1.Protocol, selected []Pod) (out []backend, notPods int) {
	l, err := k.c.Clientset.DiscoveryV1().EndpointSlices(svc.Namespace).List(k.ctx, metav1.ListOptions{
		LabelSelector: discoveryv1.LabelServiceName + "=" + svc.Name,
	})
	if err != nil {
		k.caveat("the Service's EndpointSlices could not be read, so its selector and the pods' readiness were used")
		return asBackends(selected), 0
	}
	byName := map[string]Pod{}
	for _, p := range selected {
		byName[p.Name] = p
	}
	manual := len(svc.Spec.Selector) == 0
	headless := svc.Spec.ClusterIP == corev1.ClusterIPNone // ports are not looked up
	index := map[string]int{}
	for _, s := range l.Items {
		port := slicePort(s, sp.Name, proto)
		unserved := manual && port == 0 && len(s.Ports) > 0
		for _, ep := range s.Endpoints {
			ready := ep.Conditions.Ready == nil || *ep.Conditions.Ready
			usable := (headless || !unserved) && (ready || svc.Spec.PublishNotReadyAddresses)
			if ep.TargetRef == nil || ep.TargetRef.Kind != "Pod" {
				notPods += count(manual && usable)
				continue
			}
			// A pod can be in several slices, one per set of ports.
			if i, seen := index[ep.TargetRef.Name]; seen {
				if out[i].port == 0 && port != 0 {
					out[i].port, out[i].unserved = port, false
				}
				continue
			}
			p, ok := byName[ep.TargetRef.Name]
			if !ok {
				if !manual {
					continue // being deleted
				}
				obj, err := k.c.Clientset.CoreV1().Pods(svc.Namespace).Get(k.ctx, ep.TargetRef.Name, metav1.GetOptions{})
				if err != nil {
					notPods += count(usable)
					continue
				}
				p = toPod(*obj)
			}
			p.Ready = ready
			index[p.Name] = len(out)
			out = append(out, backend{Pod: p, port: port, unserved: unserved})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, notPods
}

func count(b bool) int {
	if b {
		return 1
	}
	return 0
}

// slicePort is the pod port s gives for the Service port called name, or 0.
func slicePort(s discoveryv1.EndpointSlice, name string, proto corev1.Protocol) int32 {
	for _, p := range s.Ports {
		pname, pproto := "", corev1.ProtocolTCP
		if p.Name != nil {
			pname = *p.Name
		}
		if p.Protocol != nil {
			pproto = *p.Protocol
		}
		if pname == name && pproto == proto && p.Port != nil {
			return *p.Port
		}
	}
	return 0
}

func toPod(p corev1.Pod) Pod {
	out := Pod{Name: p.Name, Namespace: p.Namespace, Labels: p.Labels, HostNetwork: p.Spec.HostNetwork, OtherDNS: otherDNS(p.Spec)}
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

// otherDNS reports whether pods of s ask servers other than the cluster's DNS.
func otherDNS(s corev1.PodSpec) bool {
	return s.DNSPolicy == corev1.DNSNone || s.DNSPolicy == corev1.DNSDefault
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

// cronJobPods are the pods of the Jobs o started that have not finished.
func (k *checker) cronJobPods(o *batchv1.CronJob) ([]Pod, error) {
	l, err := k.c.Clientset.BatchV1().Jobs(o.Namespace).List(k.ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	var out []Pod
	for _, j := range l.Items {
		if uid, ok := cronJobOf(j); !ok || uid != o.UID || j.Status.CompletionTime != nil || j.Spec.Selector == nil {
			continue
		}
		s, err := metav1.LabelSelectorAsSelector(j.Spec.Selector)
		if err != nil {
			return nil, err
		}
		pods, err := k.listPods(o.Namespace, s.String())
		if err != nil {
			return nil, err
		}
		out = append(out, pods...)
	}
	return out, nil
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
		if t.pods, err = k.cronJobPods(o); err != nil {
			k.caveat("the Jobs of CronJob %s could not be read, so its pod template was used", name)
		}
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
		t.pods = []Pod{{Name: name + " (template)", Namespace: ns, Labels: tmpl.Labels, HostNetwork: tmpl.Spec.HostNetwork, OtherDNS: otherDNS(tmpl.Spec), Ports: specPorts(tmpl.Spec)}}
	}
	return t, nil
}
