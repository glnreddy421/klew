package reach

import (
	"context"
	"strings"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	discoveryv1 "k8s.io/api/discovery/v1"
	networkingv1 "k8s.io/api/networking/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/kubernetes/fake"
	ktesting "k8s.io/client-go/testing"

	"github.com/glnreddy421/klew/v2/internal/kube"
)

func pod(ns, name, ip string, ready bool, ports ...corev1.ContainerPort) *corev1.Pod {
	status := corev1.ConditionFalse
	if ready {
		status = corev1.ConditionTrue
	}
	app, _, _ := strings.Cut(name, "-")
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name, Labels: map[string]string{"app": app}},
		Spec:       corev1.PodSpec{Containers: []corev1.Container{{Name: "app", Ports: ports}}},
		Status: corev1.PodStatus{Phase: corev1.PodRunning, PodIP: ip,
			Conditions: []corev1.PodCondition{{Type: corev1.PodReady, Status: status}}},
	}
}

func service(ns, name string, port int32, target intstr.IntOrString) *corev1.Service {
	return &corev1.Service{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name},
		Spec: corev1.ServiceSpec{ClusterIP: "10.0.0.1", Selector: map[string]string{"app": name},
			Ports: []corev1.ServicePort{{Name: "http", Port: port, TargetPort: target}}}}
}

func slice(ns, svc string, pods map[string]bool) *discoveryv1.EndpointSlice {
	s := &discoveryv1.EndpointSlice{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: svc + "-abc", Labels: map[string]string{discoveryv1.LabelServiceName: svc}}}
	for name, ready := range pods {
		s.Endpoints = append(s.Endpoints, discoveryv1.Endpoint{Conditions: discoveryv1.EndpointConditions{Ready: &ready},
			TargetRef: &corev1.ObjectReference{Kind: "Pod", Name: name}})
	}
	return s
}

func policy(ns, name, app string, spec networkingv1.NetworkPolicySpec) *networkingv1.NetworkPolicy {
	if app != "" {
		spec.PodSelector.MatchLabels = map[string]string{"app": app}
	}
	return &networkingv1.NetworkPolicy{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name}, Spec: spec}
}

func podsWith(app string) networkingv1.NetworkPolicyPeer {
	return networkingv1.NetworkPolicyPeer{PodSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": app}}}
}

func inNamespace(p networkingv1.NetworkPolicyPeer, key, value string) networkingv1.NetworkPolicyPeer {
	p.NamespaceSelector = &metav1.LabelSelector{MatchLabels: map[string]string{key: value}}
	return p
}

func ns(name string, extra ...string) *corev1.Namespace {
	l := map[string]string{}
	for i := 0; i+1 < len(extra); i += 2 {
		l[extra[i]] = extra[i+1]
	}
	return &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: name, Labels: l}}
}

func np(n int32) []networkingv1.NetworkPolicyPort {
	p := intstr.FromInt32(n)
	return []networkingv1.NetworkPolicyPort{{Port: &p}}
}

var web = corev1.ContainerPort{Name: "web", ContainerPort: 8080}

// shop is checkout calling payments:80 → web (8080), with nothing in the way.
func shop() []runtime.Object {
	return []runtime.Object{
		ns("shop"), ns("billing", "team", "pay"),
		pod("shop", "checkout-1", "10.1.0.1", true),
		pod("shop", "payments-1", "10.1.0.2", true, web),
		service("shop", "payments", 80, intstr.FromString("web")),
		slice("shop", "payments", map[string]bool{"payments-1": true}),
	}
}

func check(t *testing.T, req Request, objs ...runtime.Object) Result {
	t.Helper()
	r, err := Check(context.Background(), &kube.Client{Clientset: fake.NewClientset(objs...), Context: t.Name()}, req)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func want(t *testing.T, r Result, v Verdict, texts ...string) {
	t.Helper()
	if r.Verdict != v {
		t.Errorf("verdict = %s, want %s\n%+v", r.Verdict, v, r)
	}
	all := r.Summary
	for _, s := range r.Steps {
		all += "\n" + s.Name + ": " + s.Detail
	}
	all += "\n" + strings.Join(r.Caveats, "\n")
	for _, s := range texts {
		if !strings.Contains(all, s) {
			t.Errorf("missing %q in\n%s", s, all)
		}
	}
}

var toPayments = Request{Namespace: "shop", From: "pod/checkout-1", To: "payments"}

func TestAllowedWithoutPolicies(t *testing.T) {
	r := check(t, toPayments, shop()...)
	want(t, r, Allowed, "port 80 goes to port web", "no NetworkPolicy restricts it", "no traffic was sent")
	if r.Port != "80/TCP" || r.To.Pods[0] != "payments-1" {
		t.Errorf("result = %+v", r)
	}
}

func TestIngressPolicy(t *testing.T) {
	allow := func(peer networkingv1.NetworkPolicyPeer, port int32) networkingv1.NetworkPolicySpec {
		return networkingv1.NetworkPolicySpec{PolicyTypes: []networkingv1.PolicyType{networkingv1.PolicyTypeIngress},
			Ingress: []networkingv1.NetworkPolicyIngressRule{{From: []networkingv1.NetworkPolicyPeer{peer}, Ports: np(port)}}}
	}
	r := check(t, toPayments, append(shop(), policy("shop", "from-orders", "payments", allow(podsWith("orders"), 8080)))...)
	want(t, r, Blocked, "NetworkPolicy from-orders restricts incoming traffic of pod payments-1", "app=checkout", "pods with app=orders in the same namespace on 8080/TCP", "enforces it")

	// The policy must name the pod's port, not the Service's.
	r = check(t, toPayments, append(shop(), policy("shop", "svc-port", "payments", allow(podsWith("checkout"), 80)))...)
	want(t, r, Blocked, "on port 8080/TCP")

	// Policies add up: one that allows is enough.
	r = check(t, toPayments, append(shop(), policy("shop", "deny", "", networkingv1.NetworkPolicySpec{PolicyTypes: []networkingv1.PolicyType{networkingv1.PolicyTypeIngress}}),
		policy("shop", "from-checkout", "payments", allow(podsWith("checkout"), 8080)))...)
	want(t, r, Allowed, "NetworkPolicy from-checkout allows it")
}

func TestEgressPolicyAndDNS(t *testing.T) {
	udp := corev1.ProtocolUDP
	dns := pod("kube-system", "coredns-1", "10.1.0.9", true, corev1.ContainerPort{Name: "dns", ContainerPort: 53, Protocol: udp})
	dns.Labels = map[string]string{"k8s-app": "kube-dns"}
	objs := append(shop(), ns("kube-system"), dns)
	spec := networkingv1.NetworkPolicySpec{PolicyTypes: []networkingv1.PolicyType{networkingv1.PolicyTypeEgress},
		Egress: []networkingv1.NetworkPolicyEgressRule{{To: []networkingv1.NetworkPolicyPeer{podsWith("payments")}}}}
	r := check(t, toPayments, append(objs, policy("shop", "egress", "checkout", spec))...)
	want(t, r, Blocked, "do not let pod checkout-1 reach the cluster's DNS", "NetworkPolicy egress allows it")

	p53 := intstr.FromInt32(53)
	spec.Egress = append(spec.Egress, networkingv1.NetworkPolicyEgressRule{Ports: []networkingv1.NetworkPolicyPort{{Protocol: &udp, Port: &p53}}})
	r = check(t, toPayments, append(objs, policy("shop", "egress", "checkout", spec))...)
	want(t, r, Allowed, "outgoing rules allow the cluster's DNS")

	spec.Egress = nil
	r = check(t, toPayments, append(objs, policy("shop", "no-egress", "", spec))...)
	want(t, r, Blocked, "restricts outgoing traffic", "Allowed: nothing")
}

func TestOtherNamespace(t *testing.T) {
	objs := []runtime.Object{ns("shop", "team", "web"), ns("billing"),
		pod("shop", "checkout-1", "10.1.0.1", true), pod("billing", "payments-1", "10.1.0.2", true, web),
		service("billing", "payments", 80, intstr.FromInt32(8080)), slice("billing", "payments", map[string]bool{"payments-1": true})}
	spec := func(p networkingv1.NetworkPolicyPeer) networkingv1.NetworkPolicySpec {
		return networkingv1.NetworkPolicySpec{Ingress: []networkingv1.NetworkPolicyIngressRule{{From: []networkingv1.NetworkPolicyPeer{p}}}}
	}
	req := Request{Namespace: "shop", From: "pod/checkout-1", To: "payments.billing.svc.cluster.local:80"}
	r := check(t, req, append(objs, policy("billing", "same-ns", "payments", spec(podsWith("checkout"))))...)
	want(t, r, Blocked, "in the same namespace")
	r = check(t, req, append(objs, policy("billing", "team", "payments", spec(inNamespace(podsWith("checkout"), "team", "web"))))...)
	want(t, r, Allowed, "NetworkPolicy team allows it")
	r = check(t, req, append(objs, policy("billing", "name", "payments", spec(inNamespace(podsWith("checkout"), nameLabel, "shop"))))...)
	want(t, r, Allowed)

	// Without permission to read the namespace, a rule on its labels is undecided.
	cs := fake.NewClientset(append(objs, policy("billing", "team", "payments", spec(inNamespace(podsWith("checkout"), "team", "web"))))...)
	cs.PrependReactor("get", "namespaces", func(ktesting.Action) (bool, runtime.Object, error) {
		return true, nil, apierrors.NewForbidden(schema.GroupResource{Resource: "namespaces"}, "", nil)
	})
	r, err := Check(context.Background(), &kube.Client{Clientset: cs, Context: t.Name()}, req)
	if err != nil {
		t.Fatal(err)
	}
	want(t, r, Unclear, "labels of namespace shop could not be read")
}

func TestServiceProblems(t *testing.T) {
	r := check(t, Request{Namespace: "shop", From: "pod/checkout-1", To: "payments:8080"}, shop()...)
	want(t, r, Blocked, "does not serve port 8080/TCP; it has 80/TCP (http)")

	objs := shop()
	objs[5] = slice("shop", "payments", map[string]bool{"payments-1": false})
	want(t, check(t, toPayments, objs...), Blocked, "no ready endpoints: none of its 1 pods is ready")

	objs = shop()
	objs[4] = service("shop", "payments", 80, intstr.FromString("http"))
	want(t, check(t, toPayments, objs...), Blocked, `targetPort "http" is not the name of any TCP port on pod payments-1`)

	want(t, check(t, toPayments, append(shop()[:3:3], service("shop", "payments", 80, intstr.FromInt32(8080)))...), Blocked, "matches no pods")

	svc := service("shop", "payments", 80, intstr.FromInt32(8080))
	svc.Spec.ClusterIP = corev1.ClusterIPNone
	objs = shop()
	objs[4] = svc
	want(t, check(t, toPayments, objs...), Unclear, "headless", "connect to 8080 instead")
	// A pod that declares the Service's port too is known to listen on it.
	objs[3] = pod("shop", "payments-1", "10.1.0.2", true, web, corev1.ContainerPort{ContainerPort: 80})
	want(t, check(t, toPayments, objs...), Allowed, "headless")

	svc = service("shop", "payments", 80, intstr.FromInt32(8080))
	svc.Spec.Type, svc.Spec.ExternalName = corev1.ServiceTypeExternalName, "api.example.com"
	objs = shop()
	objs[4] = svc
	want(t, check(t, toPayments, objs...), Unclear, "api.example.com")
}

func TestSomePodsBlocked(t *testing.T) {
	v2 := pod("shop", "payments-2", "10.1.0.3", true, web)
	v2.Labels["track"] = "canary"
	objs := shop()[:5]
	objs = append(objs, v2, slice("shop", "payments", map[string]bool{"payments-1": true, "payments-2": true}),
		&networkingv1.NetworkPolicy{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "canary"},
			Spec: networkingv1.NetworkPolicySpec{PodSelector: metav1.LabelSelector{MatchLabels: map[string]string{"track": "canary"}}}})
	want(t, check(t, toPayments, objs...), Partial, "1 of 2 pods are blocked", "pod payments-2")
}

func TestIPBlockAndPortRange(t *testing.T) {
	end := int32(9000)
	from := intstr.FromInt32(8000)
	spec := networkingv1.NetworkPolicySpec{Ingress: []networkingv1.NetworkPolicyIngressRule{{
		From:  []networkingv1.NetworkPolicyPeer{{IPBlock: &networkingv1.IPBlock{CIDR: "10.1.0.0/16"}}},
		Ports: []networkingv1.NetworkPolicyPort{{Port: &from, EndPort: &end}}}}}
	want(t, check(t, toPayments, append(shop(), policy("shop", "cidr", "payments", spec))...), Allowed, "only through an ipBlock")
	spec.Ingress[0].From[0].IPBlock.Except = []string{"10.1.0.1/32"}
	want(t, check(t, toPayments, append(shop(), policy("shop", "cidr", "payments", spec))...), Blocked)
}

func TestWorkloadWithoutPodsUsesTemplate(t *testing.T) {
	d := &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "batch"},
		Spec: appsv1.DeploymentSpec{Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": "batch"}},
			Template: corev1.PodTemplateSpec{ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"app": "batch"}}}}}
	r := check(t, Request{Namespace: "shop", From: "batch", To: "deploy/batch:80"}, append(shop(), d)...)
	want(t, r, Blocked, "has no pods, so nothing answers")
	r = check(t, Request{Namespace: "shop", From: "batch", To: "payments"}, append(shop(), d)...)
	want(t, r, Allowed, "its pod template is used")
}

func TestBadRequests(t *testing.T) {
	for _, req := range []Request{
		{Namespace: "shop", From: "nope", To: "payments"},
		{Namespace: "shop", From: "svc/payments", To: "payments"},
		{Namespace: "shop", From: "pod/checkout-1", To: "payments:80", Port: "81"},
		{Namespace: "shop", From: "pod/checkout-1", To: "payments.billing", ToNamespace: "shop"},
		{Namespace: "shop", From: "pod/checkout-1", To: "pod/checkout-1"},
		{Namespace: "shop", From: "pod/checkout-1", To: "payments", Protocol: "ICMP"},
	} {
		if r, err := Check(context.Background(), &kube.Client{Clientset: fake.NewClientset(shop()...)}, req); err == nil {
			t.Errorf("%+v: no error, got %+v", req, r)
		}
	}
}

// Check must never do more than read.
func TestCheckOnlyReads(t *testing.T) {
	cs := fake.NewClientset(shop()...)
	if _, err := Check(context.Background(), &kube.Client{Clientset: cs, Context: t.Name()}, toPayments); err != nil {
		t.Fatal(err)
	}
	for _, a := range cs.Actions() {
		if v := a.GetVerb(); v != "get" && v != "list" {
			t.Errorf("%s %s", v, a.GetResource().Resource)
		}
	}
}

func TestListChoices(t *testing.T) {
	cs := fake.NewClientset(shop()...)
	cs.PrependReactor("list", "cronjobs", func(ktesting.Action) (bool, runtime.Object, error) {
		return true, nil, apierrors.NewForbidden(schema.GroupResource{Resource: "cronjobs"}, "", nil)
	})
	got := ListChoices(context.Background(), &kube.Client{Clientset: cs}, "shop")
	if len(got.Items) != 3 || got.Items[0].Kind != "Service" || got.Items[0].Ports[0].Port != 80 || got.Items[2].Name != "payments-1" || got.Items[2].Ports[0].Name != "web" {
		t.Errorf("items = %+v", got.Items)
	}
	if len(got.Unlisted) != 1 || got.Unlisted[0] != "CronJob" {
		t.Errorf("unlisted = %v", got.Unlisted)
	}
}
