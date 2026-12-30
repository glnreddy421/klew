package upgrade

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	policyv1 "k8s.io/api/policy/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/version"
	"k8s.io/client-go/discovery"
	fakediscovery "k8s.io/client-go/discovery/fake"
	"k8s.io/client-go/kubernetes/fake"

	"github.com/glnreddy421/klew/v2/internal/kube"
)

func run(t *testing.T, server, target, metrics string, objs ...runtime.Object) (Report, *fake.Clientset, error) {
	t.Helper()
	cs := fake.NewClientset(objs...)
	cs.Discovery().(*fakediscovery.FakeDiscovery).FakedServerVersion = &version.Info{GitVersion: server}
	k := &checker{c: &kube.Client{Clientset: cs, Context: t.Name()}, metrics: func(context.Context) (io.ReadCloser, error) {
		if metrics == "" {
			return nil, errors.New("forbidden")
		}
		return io.NopCloser(strings.NewReader(metrics)), nil
	}}
	r, err := k.run(context.Background(), target)
	return r, cs, err
}

func item(r Report, check string) Item {
	for _, it := range r.Items {
		if it.Check == check {
			return it
		}
	}
	return Item{}
}

func TestDeprecatedCalls(t *testing.T) {
	const m = `# HELP apiserver_requested_deprecated_apis ...
apiserver_requested_deprecated_apis{group="",removed_release="",resource="endpoints",subresource="",version="v1"} 1
apiserver_requested_deprecated_apis{group="resource.k8s.io",removed_release="1.38",resource="resourceclaims",subresource="",version="v1beta1"} 1
apiserver_requested_deprecated_apis{group="resource.k8s.io",removed_release="1.38",resource="resourceclaims",subresource="status",version="v1beta1"} 1
apiserver_requested_deprecated_apis{group="certificates.k8s.io",removed_release="1.40",resource="podcertificaterequests",subresource="",version="v1beta1"} 1
`
	r, _, err := run(t, "v1.37.0", "", m)
	if err != nil {
		t.Fatal(err)
	}
	if r.Target != "1.38" || len(r.Items) != 2 || r.Worst() != Blocker {
		t.Fatalf("report = %+v", r)
	}
	if a, b := r.Items[0], r.Items[1]; a.Level != Blocker || !strings.Contains(a.Title, "resourceclaims in resource.k8s.io/v1beta1") || b.Level != Warning || !strings.Contains(b.Detail, "1.40 does not") {
		t.Errorf("items = %+v", r.Items)
	}
}

func TestKubeletSkew(t *testing.T) {
	node := func(name, v string) *corev1.Node {
		return &corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: name}, Status: corev1.NodeStatus{NodeInfo: corev1.NodeSystemInfo{KubeletVersion: v}}}
	}
	r, _, err := run(t, "v1.37.2-gke.100", "1.38", "x 1\n", node("a", "v1.37.0"), node("b", "v1.35.4"), node("c", "v1.34.9-eks-1"))
	if err != nil {
		t.Fatal(err)
	}
	it := item(r, "kubelet-version")
	if it.Total != 1 || it.Level != Blocker || it.Objects[0] != "Node/c (v1.34.9-eks-1)" {
		t.Errorf("item = %+v", it)
	}
}

func TestBudgets(t *testing.T) {
	pdb := func(name string, expected, healthy, desired, allowed int32) *policyv1.PodDisruptionBudget {
		return &policyv1.PodDisruptionBudget{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: name},
			Status: policyv1.PodDisruptionBudgetStatus{ExpectedPods: expected, CurrentHealthy: healthy, DesiredHealthy: desired, DisruptionsAllowed: allowed}}
	}
	r, cs, err := run(t, "v1.37.0", "", "x 1\n", pdb("single", 1, 1, 1, 0), pdb("fine", 3, 3, 2, 1), pdb("degraded", 3, 2, 2, 0), pdb("empty", 0, 0, 0, 0))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Items) != 2 || r.Worst() != Warning || !strings.Contains(r.Items[0].Objects[0], "shop/single") || !strings.Contains(r.Items[1].Objects[0], "shop/degraded") {
		t.Errorf("items = %+v", r.Items)
	}
	for _, a := range cs.Actions() {
		if v := a.GetVerb(); v != "get" && v != "list" {
			t.Errorf("not a read: %s %s", v, a.GetResource().Resource)
		}
	}
}

func TestUnreadableIsReported(t *testing.T) {
	r, _, err := run(t, "v1.37.0", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.NotChecked) == 0 || !strings.Contains(r.NotChecked[0], "/metrics") {
		t.Errorf("not checked = %q", r.NotChecked)
	}
}

func TestTargetVersion(t *testing.T) {
	for _, target := range []string{"1.37", "1.30", "2.0", "latest"} {
		if _, _, err := run(t, "v1.37.0", target, "x 1\n"); err == nil {
			t.Errorf("target %s accepted", target)
		}
	}
	r, _, err := run(t, "v1.37.0", "v1.39.1", "x 1\n")
	if err != nil || r.Target != "1.39" || !strings.Contains(strings.Join(r.Notes, " "), "2 upgrades") {
		t.Errorf("report = %+v, err %v", r, err)
	}
}

func TestRemovalsComeFromTheLibrary(t *testing.T) {
	var found bool
	for _, rm := range removals(24, 25) {
		if rm.old.GroupVersion().String() == "policy/v1beta1" && rm.old.Kind == "PodDisruptionBudget" {
			found = rm.minor == 25 && rm.replacement.GroupVersion().String() == "policy/v1"
		}
		if rm.minor != 25 {
			t.Errorf("out of range: %+v", rm)
		}
	}
	if !found {
		t.Error("PodDisruptionBudget policy/v1beta1 is not listed as removed in 1.25")
	}
}

func TestWriter(t *testing.T) {
	o := unstructured.Unstructured{Object: map[string]any{"kind": "PodDisruptionBudget", "metadata": map[string]any{"name": "web", "namespace": "shop",
		"managedFields": []any{map[string]any{"manager": "helm", "operation": "Update", "apiVersion": "policy/v1beta1"}}}}}
	if got := writer(o, "policy/v1beta1"); got != "helm" {
		t.Errorf("writer = %q", got)
	}
	if got := writer(o, "policy/v1"); got != "" {
		t.Errorf("writer = %q", got)
	}
	o.SetAnnotations(map[string]string{lastApplied: `{"apiVersion":"policy/v1beta1","kind":"PodDisruptionBudget"}`})
	if got := writer(o, "policy/v1beta1"); got != "kubectl apply" {
		t.Errorf("writer = %q", got)
	}
}

type halfDiscovered struct{ *fake.Clientset }

type halfDiscovery struct{ *fakediscovery.FakeDiscovery }

func (h halfDiscovered) Discovery() discovery.DiscoveryInterfaces {
	return halfDiscovery{h.Clientset.Discovery().(*fakediscovery.FakeDiscovery)}
}

func (h halfDiscovery) ServerPreferredResourcesWithContext(context.Context) ([]*metav1.APIResourceList, error) {
	return []*metav1.APIResourceList{{GroupVersion: "v1"}}, &discovery.ErrGroupDiscoveryFailed{
		Groups: map[schema.GroupVersion]error{{Group: "policy", Version: "v1"}: errors.New("unavailable")}}
}

// A group the cluster listed but did not describe is reported, not taken for
// having no objects.
func TestGroupsThatDidNotAnswer(t *testing.T) {
	cs := halfDiscovered{fake.NewClientset()}
	cs.Clientset.Discovery().(*fakediscovery.FakeDiscovery).FakedServerVersion = &version.Info{GitVersion: "v1.24.0"}
	k := &checker{c: &kube.Client{Clientset: cs, Context: t.Name()}, metrics: func(context.Context) (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader("")), nil
	}}
	r, err := k.run(context.Background(), "1.25")
	if err != nil {
		t.Fatal(err)
	}
	all := strings.Join(r.NotChecked, "\n")
	if !strings.Contains(all, "PodDisruptionBudget in policy/v1beta1") || strings.Contains(all, "CronJob in") {
		t.Errorf("not checked = %q", all)
	}
}
