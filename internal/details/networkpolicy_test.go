package details

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"

	"github.com/glnreddy421/klew/v2/internal/kube"
	"github.com/glnreddy421/klew/v2/internal/model"
)

func TestNetworkPolicyPods(t *testing.T) {
	pod := func(ns, name, app string) *corev1.Pod {
		return &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name, Labels: map[string]string{"app": app}}}
	}
	req := &Request{
		Client: &kube.Client{Clientset: fake.NewClientset(pod("shop", "pay-1", "pay"), pod("shop", "web-1", "web"), pod("other", "pay-2", "pay"))},
		Ref:    model.ObjectRef{Kind: "NetworkPolicy", Namespace: "shop", Name: "np"},
	}
	for name, tc := range map[string]struct {
		sel  metav1.LabelSelector
		want string
	}{
		"labels":     {metav1.LabelSelector{MatchLabels: map[string]string{"app": "pay"}}, "1"},
		"everything": {metav1.LabelSelector{}, "2"},
		"expression": {metav1.LabelSelector{MatchExpressions: []metav1.LabelSelectorRequirement{{Key: "app", Operator: metav1.LabelSelectorOpNotIn, Values: []string{"pay"}}}}, "1"},
	} {
		if rows, got := networkPolicyPods(context.Background(), req, &tc.sel); got != tc.want || fmtInt(len(rows)) != tc.want {
			t.Errorf("%s: got %s pods (%d rows), want %s", name, got, len(rows), tc.want)
		}
	}
	if _, got := networkPolicyPods(context.Background(), &Request{}, &metav1.LabelSelector{}); got != "unknown" {
		t.Errorf("without a client the count is %q, want unknown", got)
	}
}
