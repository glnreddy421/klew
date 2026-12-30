package reach

import (
	"context"
	"errors"
	"fmt"
	"testing"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	discoveryv1 "k8s.io/api/discovery/v1"
	networkingv1 "k8s.io/api/networking/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/discovery"
	fakediscovery "k8s.io/client-go/discovery/fake"
	"k8s.io/client-go/kubernetes/fake"
	ktesting "k8s.io/client-go/testing"

	"github.com/glnreddy421/klew/v2/internal/kube"
)

// ingress lets only peers into the pods labelled track=<track>; egress lets
// checkout out to peers only. No peers means nothing.
func ingress(name, track string, peers ...networkingv1.NetworkPolicyPeer) *networkingv1.NetworkPolicy {
	np := policy("shop", name, "", networkingv1.NetworkPolicySpec{PolicyTypes: []networkingv1.PolicyType{networkingv1.PolicyTypeIngress}})
	np.Spec.PodSelector.MatchLabels = map[string]string{"track": track}
	if len(peers) > 0 {
		np.Spec.Ingress = []networkingv1.NetworkPolicyIngressRule{{From: peers}}
	}
	return np
}

func track(name, track, ip string) *corev1.Pod {
	p := pod("shop", name, ip, true, web)
	p.Labels["track"] = track
	return p
}

// twoTracks is shop with a stable and a canary payments pod.
func twoTracks(extra ...runtime.Object) []runtime.Object {
	return append([]runtime.Object{ns("shop"), ns("billing"), pod("shop", "checkout-1", "10.1.0.1", true),
		track("payments-1", "stable", "10.1.0.2"), track("payments-2", "canary", "10.1.0.3"),
		service("shop", "payments", 80, intstr.FromString("web")),
		slice("shop", "payments", map[string]bool{"payments-1": true, "payments-2": true})}, extra...)
}

func forbid(cs *fake.Clientset, verb, resource, namespace string) {
	cs.PrependReactor(verb, resource, func(a ktesting.Action) (bool, runtime.Object, error) {
		if namespace != "" && a.GetNamespace() != namespace {
			return false, nil, nil
		}
		return true, nil, apierrors.NewForbidden(schema.GroupResource{Resource: resource}, "", nil)
	})
}

func checkWith(t *testing.T, cs *fake.Clientset, req Request) Result {
	t.Helper()
	r, err := Check(context.Background(), &kube.Client{Clientset: cs, Context: t.Name()}, req)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestEveryBackendIsChecked(t *testing.T) {
	objs := []runtime.Object{ns("shop"), pod("shop", "checkout-1", "10.1.0.1", true), service("shop", "payments", 80, intstr.FromInt32(8080))}
	ready := map[string]bool{}
	for i := range 60 {
		name := fmt.Sprintf("payments-%02d", i)
		ready[name] = true
		tr := "stable"
		if i == 59 {
			tr = "canary"
		}
		objs = append(objs, track(name, tr, ""))
	}
	r := check(t, toPayments, append(objs, slice("shop", "payments", ready), ingress("deny", "canary"))...)
	want(t, r, Partial, "1 of 60 pods are blocked", "pod payments-59")
	if r.To.PodCount != 60 {
		t.Errorf("pod count = %d", r.To.PodCount)
	}
}

// Each side lets one pod through, but not the same one.
func TestNoPodPassesBothSides(t *testing.T) {
	stable := networkingv1.NetworkPolicyPeer{PodSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"track": "stable"}}}
	out := policy("shop", "out", "checkout", networkingv1.NetworkPolicySpec{PolicyTypes: []networkingv1.PolicyType{networkingv1.PolicyTypeEgress},
		Egress: []networkingv1.NetworkPolicyEgressRule{{To: []networkingv1.NetworkPolicyPeer{stable}}}})
	r := check(t, Request{Namespace: "shop", From: "pod/checkout-1", To: "payments"}, twoTracks(out, ingress("in", "stable"))...)
	want(t, r, Blocked, "no pod passes both sides: outgoing rules block payments-2, incoming rules block payments-1")
	r = check(t, toPayments, twoTracks(ingress("in", "canary"))...)
	want(t, r, Partial)
}

// Each side blocks one pod, and the only other one is undecided: no pod is
// known to pass, so the answer is not "yes".
func TestNoPodKnownToPass(t *testing.T) {
	k := &checker{reachable: false}
	k.step("Outgoing rules", StatusPartial, "1 of 3 pods are blocked")
	k.step("Incoming rules", StatusPartial, "1 of 3 pods are blocked. 1 more cannot be decided")
	want(t, k.finish(), Unclear, "1 of 3 pods are blocked")
}

// Rules block one pod, and something about every pod is undecided: that the
// rest work is not known either.
func TestPartlyBlockedAndUndecided(t *testing.T) {
	objs := twoTracks(ingress("deny", "canary"))
	objs[5].(*corev1.Service).Spec.ClusterIP = corev1.ClusterIPNone
	want(t, check(t, toPayments, objs...), Unclear, "headless", "1 of 2 pods are blocked")

	objs = twoTracks(ingress("deny", "canary"))
	objs[2].(*corev1.Pod).Spec.DNSPolicy = corev1.DNSNone
	want(t, check(t, toPayments, objs...), Unclear, "does not use the cluster's DNS", "1 of 2 pods are blocked")
}

// One pod is blocked and the other cannot be decided: neither "blocked" nor
// "works for some" is known.
func TestBlockedAndUndecided(t *testing.T) {
	cs := fake.NewClientset(ns("shop"), ns("web"), pod("web", "checkout-1", "10.1.0.1", true),
		track("payments-1", "stable", "10.1.0.2"), track("payments-2", "canary", "10.1.0.3"),
		service("shop", "payments", 80, intstr.FromString("web")),
		slice("shop", "payments", map[string]bool{"payments-1": true, "payments-2": true}),
		ingress("deny", "stable"), ingress("team", "canary", inNamespace(podsWith("checkout"), "team", "web")))
	forbid(cs, "get", "namespaces", "")
	r := checkWith(t, cs, Request{Namespace: "web", From: "pod/checkout-1", To: "payments.shop"})
	want(t, r, Unclear, "1 of 2 pods are blocked", "1 more cannot be decided", "labels of namespace web could not be read")
}

func TestHostNetworkBackend(t *testing.T) {
	objs := twoTracks(ingress("deny", "canary"))
	objs[4].(*corev1.Pod).Spec.HostNetwork = true
	want(t, check(t, toPayments, objs...), Unclear, "pod payments-2 uses the node's network")
}

func TestPodReachesItself(t *testing.T) {
	deny := policy("shop", "deny", "", networkingv1.NetworkPolicySpec{PolicyTypes: []networkingv1.PolicyType{networkingv1.PolicyTypeIngress, networkingv1.PolicyTypeEgress}})
	r := check(t, Request{Namespace: "shop", From: "pod/payments-1", To: "pod/payments-1"}, append(shop(), deny)...)
	want(t, r, Allowed)
}

func TestDNSPodsMayRefuse(t *testing.T) {
	dns := pod("kube-system", "coredns-1", "10.1.0.9", true)
	dns.Labels = map[string]string{"k8s-app": "kube-dns"}
	in := networkingv1.NetworkPolicySpec{PolicyTypes: []networkingv1.PolicyType{networkingv1.PolicyTypeIngress}}
	objs := append(shop(), ns("kube-system"), dns)
	r := check(t, toPayments, append(objs, policy("kube-system", "locked", "", in))...)
	want(t, r, Blocked, "incoming rules of the cluster's DNS", "do not let pod checkout-1 in")

	// Another DNS pod that answers is enough.
	second := pod("kube-system", "coredns-2", "10.1.0.10", true)
	second.Labels = map[string]string{"k8s-app": "kube-dns", "track": "open"}
	locked := policy("kube-system", "locked", "", in)
	locked.Spec.PodSelector = metav1.LabelSelector{MatchExpressions: []metav1.LabelSelectorRequirement{{Key: "track", Operator: metav1.LabelSelectorOpDoesNotExist}}}
	dnsSvc := service("kube-system", "kube-dns", 53, intstr.FromInt32(53))
	dnsSvc.Labels = map[string]string{"k8s-app": "kube-dns"}
	dnsSvc.Spec.Selector = dnsSvc.Labels
	r = check(t, toPayments, append(objs, second, locked, dnsSvc)...)
	want(t, r, Allowed, "1 of the cluster's 2 DNS pods")
	// But not one the DNS Service does not use, or may not.
	want(t, check(t, toPayments, append(objs, second, locked)...), Unclear, "which of them answer")
	dns.Labels["track2"] = "actual"
	dnsSvc.Spec.Selector = map[string]string{"track2": "actual"}
	want(t, check(t, toPayments, append(objs, second, locked, dnsSvc)...), Blocked, "incoming rules of the cluster's DNS")

	any53 := intstr.FromInt32(53)
	udp := corev1.ProtocolUDP
	in.Ingress = []networkingv1.NetworkPolicyIngressRule{{Ports: []networkingv1.NetworkPolicyPort{{Protocol: &udp, Port: &any53}}}}
	r = check(t, toPayments, append(objs, policy("kube-system", "locked", "", in))...)
	want(t, r, Allowed, "the cluster's DNS accepts it")

	cs := fake.NewClientset(objs...)
	forbid(cs, "list", "networkpolicies", "kube-system")
	want(t, checkWith(t, cs, toPayments), Allowed, "NetworkPolicies of namespace kube-system could not be read")
}

func TestOtherDNSServers(t *testing.T) {
	objs := shop()
	objs[2].(*corev1.Pod).Spec.DNSPolicy = corev1.DNSNone
	want(t, check(t, toPayments, objs...), Unclear, "does not use the cluster's DNS")
	// An address needs no DNS.
	want(t, check(t, Request{Namespace: "shop", From: "pod/checkout-1", To: "pod/payments-1"}, objs...), Allowed)
}

func TestNamedPortDiffersBetweenPods(t *testing.T) {
	name := intstr.FromString("web")
	in := ingress("named", "canary", podsWith("checkout"))
	in.Spec.Ingress[0].Ports = []networkingv1.NetworkPolicyPort{{Port: &name}}
	objs := twoTracks(in)
	objs[4].(*corev1.Pod).Spec.Containers[0].Ports[0].ContainerPort = 9090
	pods := []Pod{toPod(*objs[3].(*corev1.Pod)), toPod(*objs[4].(*corev1.Pod))}
	_, ports, label, err := podPorts(target{pods: pods}, "web", corev1.ProtocolTCP)
	if err != nil || ports[0] != 8080 || ports[1] != 9090 || label != "web/TCP" {
		t.Errorf("ports = %v, label = %q, err = %v", ports, label, err)
	}
	want(t, check(t, toPayments, objs...), Allowed)

	// The same number declared twice is one port.
	twice := target{pods: []Pod{{Ports: []corev1.ContainerPort{web, {ContainerPort: 8080}}}}}
	if _, ports, _, err := podPorts(twice, "", corev1.ProtocolTCP); err != nil || ports[0] != 8080 {
		t.Errorf("ports = %v, err = %v", ports, err)
	}
}

func TestUnreadyBackendsThatArePublished(t *testing.T) {
	objs := twoTracks(ingress("deny", "canary"))
	objs[4].(*corev1.Pod).Status.Conditions[0].Status = corev1.ConditionFalse
	objs[5].(*corev1.Service).Spec.PublishNotReadyAddresses = true
	cs := fake.NewClientset(objs...)
	forbid(cs, "list", "endpointslices", "")
	want(t, checkWith(t, cs, toPayments), Partial, "1 of 2 pods are blocked")
}

func TestHandMadeEndpoints(t *testing.T) {
	svc := service("shop", "payments", 80, intstr.IntOrString{})
	svc.Spec.Selector = nil
	http, port := "http", int32(8080)
	s := slice("shop", "payments", map[string]bool{"payments-1": true})
	s.Ports = []discoveryv1.EndpointPort{{Name: &http, Port: &port}}
	in := policy("shop", "in", "payments", networkingv1.NetworkPolicySpec{Ingress: []networkingv1.NetworkPolicyIngressRule{{Ports: np(8080)}}})
	objs := func() []runtime.Object {
		return []runtime.Object{ns("shop"), pod("shop", "checkout-1", "10.1.0.1", true), pod("shop", "payments-1", "10.1.0.2", true, web), svc, s, in}
	}
	want(t, check(t, toPayments, objs()...), Allowed)

	s.Endpoints = append(s.Endpoints, discoveryv1.Endpoint{Addresses: []string{"192.0.2.1"}})
	want(t, check(t, toPayments, objs()...), Unclear, "1 of its endpoints are not pods")

	// What blocks the pod may not block the endpoint Klew cannot read.
	in.Spec.Ingress = nil
	want(t, check(t, toPayments, objs()...), Unclear, "no rule allows traffic", "1 of its endpoints are not pods")
	// Unless that endpoint cannot answer either.
	s.Endpoints[1].Conditions.Ready = new(false)
	want(t, check(t, toPayments, objs()...), Blocked, "no rule allows traffic")

	// A headless Service's clients use its address whatever the port is called.
	other := "metrics"
	outside := slice("shop", "payments", nil)
	outside.Name, outside.Ports = "payments-outside", []discoveryv1.EndpointPort{{Name: &other, Port: &port}}
	outside.Endpoints = []discoveryv1.Endpoint{{Addresses: []string{"192.0.2.1"}}}
	want(t, check(t, toPayments, append(objs(), outside)...), Blocked, "no rule allows traffic")
	svc.Spec.ClusterIP = corev1.ClusterIPNone
	want(t, check(t, toPayments, append(objs(), outside)...), Unclear, "1 of its endpoints are not pods")
	svc.Spec.ClusterIP = ""

	in.Spec.Ingress = []networkingv1.NetworkPolicyIngressRule{{Ports: np(8080)}}
	s.Endpoints, s.Ports[0].Name = s.Endpoints[:1], &other
	want(t, check(t, toPayments, objs()...), Blocked, "do not list port 80 for pod payments-1")
}

func TestCronJobUsesItsRunningPods(t *testing.T) {
	sel := map[string]string{"job-name": "report-1"}
	cj := &batchv1.CronJob{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "report"}}
	job := &batchv1.Job{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "report-1", OwnerReferences: []metav1.OwnerReference{{Kind: "CronJob", Name: "report"}}},
		Spec: batchv1.JobSpec{Selector: &metav1.LabelSelector{MatchLabels: sel}}}
	p := pod("shop", "report-1-abc", "10.1.0.7", true, web)
	p.Labels = sel
	req := Request{Namespace: "shop", From: "pod/checkout-1", To: "cronjob/report:8080"}
	r := check(t, req, append(shop(), cj, job, p)...)
	want(t, r, Allowed)
	if len(r.To.Pods) != 1 || r.To.Pods[0] != "report-1-abc" {
		t.Errorf("pods = %v", r.To.Pods)
	}
	want(t, check(t, req, append(shop(), cj)...), Blocked, "has no pods")
	// A Job left by an earlier CronJob of the same name is not its own.
	again := cj.DeepCopy()
	again.UID = "new"
	want(t, check(t, req, append(shop(), again, job, p)...), Blocked, "has no pods")
}

// Jobs stay in the picker when the CronJob standing for them cannot be listed.
func TestChoicesKeepJobsWithoutTheirCronJob(t *testing.T) {
	owned := &batchv1.Job{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "report-1", OwnerReferences: []metav1.OwnerReference{{Kind: "CronJob", Name: "report"}}}}
	kinds := func(cs *fake.Clientset) (out string) {
		for _, ch := range ListChoices(context.Background(), &kube.Client{Clientset: cs}, "shop").Items {
			out += ch.Kind + "/" + ch.Name + " "
		}
		return out
	}
	cs := fake.NewClientset(owned, &batchv1.CronJob{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "report"}})
	if got := kinds(cs); got != "CronJob/report " {
		t.Errorf("choices = %q", got)
	}
	again := fake.NewClientset(owned, &batchv1.CronJob{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "report", UID: "new"}})
	if got := kinds(again); got != "CronJob/report Job/report-1 " {
		t.Errorf("with another CronJob of that name, choices = %q", got)
	}
	forbid(cs, "list", "cronjobs", "")
	if got := kinds(cs); got != "Job/report-1 " {
		t.Errorf("without CronJobs, choices = %q", got)
	}
}

type halfDiscovered struct {
	*fake.Clientset
	err error
}

type halfDiscovery struct {
	*fakediscovery.FakeDiscovery
	err error
}

func (h halfDiscovered) Discovery() discovery.DiscoveryInterfaces {
	return halfDiscovery{h.Clientset.Discovery().(*fakediscovery.FakeDiscovery), h.err}
}

func (h halfDiscovery) ServerPreferredResourcesWithContext(context.Context) ([]*metav1.APIResourceList, error) {
	return []*metav1.APIResourceList{{GroupVersion: "v1"}}, h.err
}

func TestPolicyAPIsThatDidNotAnswer(t *testing.T) {
	for group, v := range map[string]Verdict{"cilium.io": Unclear, "metrics.k8s.io": Allowed} {
		cs := halfDiscovered{fake.NewClientset(shop()...), &discovery.ErrGroupDiscoveryFailed{
			Groups: map[schema.GroupVersion]error{{Group: group, Version: "v2"}: errors.New("unavailable")}}}
		r, err := Check(context.Background(), &kube.Client{Clientset: cs, Context: t.Name() + group}, toPayments)
		if err != nil {
			t.Fatal(err)
		}
		want(t, r, v)
	}
}
