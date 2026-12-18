package kube

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"

	"github.com/glnreddy421/klew/v2/internal/model"
)

// helmReleaseSecret stores one Helm release revision the way Helm 3 does.
func helmReleaseSecret(t *testing.T, ns, release string, rev int, at time.Time, values map[string]interface{}) *corev1.Secret {
	t.Helper()
	var p helmReleasePayload
	p.Name, p.Namespace, p.Version, p.Config = release, ns, rev, values
	p.Info.Status, p.Info.LastDeployed = "deployed", at
	p.Chart.Metadata.Name, p.Chart.Metadata.Version = release, "1.0.0"
	raw, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	if _, err := zw.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name: fmt.Sprintf("%s%s.v%d", helmReleaseNamePrefix, release, rev), Namespace: ns,
			Labels: map[string]string{helmOwnerLabel: helmOwnerValue, helmReleaseNameLabel: release, helmReleaseVersionLabel: fmt.Sprint(rev)},
		},
		Type: helmReleaseSecretType,
		Data: map[string][]byte{helmReleaseDataKey: []byte(base64.StdEncoding.EncodeToString(gz.Bytes()))},
	}
}

// helmShop is Deployment shop-api, installed by Helm release "shop": revision
// 2 of the Deployment rolled out 20s after Helm upgrade 2 changed
// env.DATABASE_URL.
func helmShop(t *testing.T, uid string) (*appsv1.Deployment, []appsv1.ReplicaSet, []runtime.Object) {
	t.Helper()
	at := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	lbl := map[string]string{"app": "shop-api"}
	d := &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{
		Name: "shop-api", Namespace: "shop", UID: types.UID(uid), Generation: 2,
		Annotations: map[string]string{helmMetaReleaseName: "shop", helmMetaReleaseNamespace: "shop"},
	}}
	rs := func(rev int, env string, created time.Time) appsv1.ReplicaSet {
		return appsv1.ReplicaSet{
			ObjectMeta: metav1.ObjectMeta{Name: fmt.Sprintf("shop-api-v%d", rev), Namespace: "shop", Labels: lbl,
				CreationTimestamp: metav1.NewTime(created),
				OwnerReferences:   []metav1.OwnerReference{{Kind: "Deployment", Name: "shop-api", UID: types.UID(uid)}},
				Annotations:       map[string]string{"deployment.kubernetes.io/revision": fmt.Sprint(rev)}},
			Spec: appsv1.ReplicaSetSpec{Template: corev1.PodTemplateSpec{Spec: corev1.PodSpec{Containers: []corev1.Container{{
				Name: "api", Image: "shop:1", Env: []corev1.EnvVar{{Name: "DATABASE_URL", Value: env}}}}}}},
		}
	}
	rss := []appsv1.ReplicaSet{rs(1, "postgres://old", at.Add(-time.Hour)), rs(2, "postgres://new", at.Add(20*time.Second))}
	secrets := []runtime.Object{
		helmReleaseSecret(t, "shop", "shop", 1, at.Add(-time.Hour), map[string]interface{}{"env": map[string]interface{}{"DATABASE_URL": "postgres://old"}}),
		helmReleaseSecret(t, "shop", "shop", 2, at, map[string]interface{}{"env": map[string]interface{}{"DATABASE_URL": "postgres://new"}}),
	}
	return d, rss, secrets
}

func TestChangeMarkersLinkHelmUpgrade(t *testing.T) {
	d, rss, secrets := helmShop(t, "uid-helm-link")
	col := &Collector{Client: &Client{Clientset: fake.NewSimpleClientset(secrets...)}}
	w := summarizeDeployment(d)
	got := col.collectChangeMarkers(context.Background(), []model.WorkloadSummary{w}, map[string]*appsv1.Deployment{d.Name: d}, rss)
	if len(got) != 1 || got[0].Helm == nil {
		t.Fatalf("markers = %+v", got)
	}
	h := got[0].Helm
	if h.Release != "shop" || h.Revision != 2 || strings.Join(h.Values, ",") != "env.DATABASE_URL" {
		t.Fatalf("helm = %+v", h)
	}
	// The Helm link names value paths only (the rollout summary is separate).
	if b, _ := json.Marshal(h); strings.Contains(string(b), "postgres://") {
		t.Fatalf("helm link carries a value: %s", b)
	}
}

// Without access to Secrets the rollout is still reported, without the link.
func TestChangeMarkersHelmSecretsDenied(t *testing.T) {
	d, rss, secrets := helmShop(t, "uid-helm-denied")
	cs := fake.NewSimpleClientset(secrets...)
	cs.PrependReactor("list", "secrets", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, apierrors.NewForbidden(schema.GroupResource{Resource: "secrets"}, "", fmt.Errorf("denied"))
	})
	col := &Collector{Client: &Client{Clientset: cs}}
	got := col.collectChangeMarkers(context.Background(), []model.WorkloadSummary{summarizeDeployment(d)}, map[string]*appsv1.Deployment{d.Name: d}, rss)
	if len(got) != 1 || got[0].Helm != nil || got[0].Revision != 2 {
		t.Fatalf("markers = %+v", got)
	}
}

// A workload not managed by Helm never touches Secrets.
func TestChangeMarkersSkipHelmWithoutRelease(t *testing.T) {
	d, rss, secrets := helmShop(t, "uid-helm-none")
	d.Annotations = nil
	cs := fake.NewSimpleClientset(secrets...)
	listed := 0
	cs.PrependReactor("list", "secrets", func(k8stesting.Action) (bool, runtime.Object, error) {
		listed++
		return false, nil, nil
	})
	col := &Collector{Client: &Client{Clientset: cs}}
	got := col.collectChangeMarkers(context.Background(), []model.WorkloadSummary{summarizeDeployment(d)}, map[string]*appsv1.Deployment{d.Name: d}, rss)
	if len(got) != 1 || got[0].Helm != nil || listed != 0 {
		t.Fatalf("markers = %+v, secrets listed %d times", got, listed)
	}
}
