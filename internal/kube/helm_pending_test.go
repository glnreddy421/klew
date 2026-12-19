package kube

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"

	"github.com/glnreddy421/klew/v2/internal/model"
)

func helmRevSecret(t *testing.T, release string, rev int, status string, at time.Time) *corev1.Secret {
	t.Helper()
	s := helmReleaseSecret(t, "shop", release, rev, at, map[string]interface{}{"replicas": float64(rev)})
	s.Labels[helmStatusLabel] = status
	return s
}

func helmEnv(cs *fake.Clientset, query string, workloads ...string) (*CollectEnv, *model.EvidenceBundle) {
	b := &model.EvidenceBundle{}
	for _, w := range workloads {
		name, release, _ := strings.Cut(w, "=")
		b.Workloads = append(b.Workloads, model.WorkloadSummary{Kind: "Deployment", Name: name, Namespace: "shop",
			Annotations: map[string]string{helmMetaReleaseName: release}})
	}
	return &CollectEnv{Client: &Client{Clientset: cs}, Namespace: "shop", Options: CollectOptions{Query: query}}, b
}

func TestHelmPendingFindsLatestPendingRevision(t *testing.T) {
	at := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	cs := fake.NewSimpleClientset(
		helmRevSecret(t, "orders", 1, "superseded", at.Add(-2*time.Hour)),
		helmRevSecret(t, "orders", 2, "deployed", at.Add(-time.Hour)),
		helmRevSecret(t, "orders", 3, "pending-upgrade", at),
		// Old pending revision with a newer one after it: not blocking.
		helmRevSecret(t, "cart", 1, "pending-install", at.Add(-3*time.Hour)),
		helmRevSecret(t, "cart", 2, "deployed", at.Add(-2*time.Hour)),
		helmRevSecret(t, "web", 4, "deployed", at),
	)
	env, b := helmEnv(cs, "")
	collectHelmPending(context.Background(), env, b)
	if len(b.HelmPending) != 1 {
		t.Fatalf("pending = %+v", b.HelmPending)
	}
	got := b.HelmPending[0]
	if got.Name != "orders" || got.Revision != 3 || got.Status != "pending-upgrade" || got.LastDeployed != 2 || got.Since.Time() != at {
		t.Fatalf("pending = %+v", got)
	}
}

// Without Secret access, the Helm releases named by in-scope workloads are
// reported as not checked rather than silently passed over.
func TestHelmPendingSecretsDeniedNamesUncheckedReleases(t *testing.T) {
	cs := fake.NewSimpleClientset()
	cs.PrependReactor("list", "secrets", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, apierrors.NewForbidden(schema.GroupResource{Resource: "secrets"}, "", fmt.Errorf("denied"))
	})
	env, b := helmEnv(cs, "", "orders-api=orders", "cart-api=cart")
	collectHelmPending(context.Background(), env, b)
	cov := env.coverageList()
	if len(cov) != 1 || cov[0].Status != StatusNoPermission || !strings.Contains(cov[0].Detail, "Helm releases cart, orders not checked") {
		t.Fatalf("coverage = %+v", cov)
	}
	if w := coverageWarning(cov); len(w) != 1 || !strings.Contains(w[0], "needs list secrets") {
		t.Fatalf("warning = %v", w)
	}
}

// Without Secret access and no sign of Helm, nothing is reported as missing.
func TestHelmPendingSecretsDeniedWithoutHelmIsQuiet(t *testing.T) {
	cs := fake.NewSimpleClientset()
	cs.PrependReactor("list", "secrets", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, apierrors.NewForbidden(schema.GroupResource{Resource: "secrets"}, "", fmt.Errorf("denied"))
	})
	env, b := helmEnv(cs, "")
	collectHelmPending(context.Background(), env, b)
	if w := coverageWarning(env.coverageList()); len(w) != 0 {
		t.Fatalf("warning without Helm workloads: %v", w)
	}
}

// Investigating one workload keeps only its own release, and a workload not
// installed by Helm never lists Secrets.
func TestHelmPendingScopedToWorkloadRelease(t *testing.T) {
	at := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	cs := fake.NewSimpleClientset(
		helmRevSecret(t, "orders", 3, "pending-upgrade", at),
		helmRevSecret(t, "cart", 5, "pending-rollback", at),
	)
	env, b := helmEnv(cs, "orders-api", "orders-api=orders")
	collectHelmPending(context.Background(), env, b)
	if len(b.HelmPending) != 1 || b.HelmPending[0].Name != "orders" {
		t.Fatalf("pending = %+v", b.HelmPending)
	}

	listed := 0
	cs.PrependReactor("list", "secrets", func(k8stesting.Action) (bool, runtime.Object, error) {
		listed++
		return false, nil, nil
	})
	env, b = helmEnv(cs, "plain-api")
	collectHelmPending(context.Background(), env, b)
	if listed != 0 || len(b.HelmPending) != 0 {
		t.Fatalf("listed=%d pending=%+v", listed, b.HelmPending)
	}
}
