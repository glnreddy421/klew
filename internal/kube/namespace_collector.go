package kube

import (
	"context"
	"fmt"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/glnreddy421/klew/v2/internal/model"
)

// NamespaceObject keys the investigated Namespace object in
// EvidenceBundle.Resources, as a one-item list, for rules such as the
// stuck-deletion check. It is absent when the namespace could not be read.
const NamespaceObject = "namespace"

// collectNamespace reads the investigated Namespace itself: its phase,
// deletionTimestamp, finalizers and deletion conditions.
func collectNamespace(ctx context.Context, env *CollectEnv, b *model.EvidenceBundle) {
	if env.Namespace == "" || env.Client == nil || env.Client.Clientset == nil {
		return
	}
	ns, err := env.Client.Clientset.CoreV1().Namespaces().Get(ctx, env.Namespace, metav1.GetOptions{})
	switch {
	case apierrors.IsNotFound(err):
		return
	case apierrors.IsForbidden(err):
		env.record(NamespaceObject, StatusNoPermission, "get namespaces was refused")
		return
	case err != nil:
		b.Warnings = append(b.Warnings, fmt.Sprintf("collector %s failed: %v", NamespaceObject, err))
		return
	}
	obj, err := runtime.DefaultUnstructuredConverter.ToUnstructured(ns)
	if err != nil {
		b.Warnings = append(b.Warnings, fmt.Sprintf("collector %s failed: %v", NamespaceObject, err))
		return
	}
	obj["apiVersion"], obj["kind"] = "v1", "Namespace"
	trimObject(obj)
	if b.Resources == nil {
		b.Resources = map[string][]map[string]any{}
	}
	b.Resources[NamespaceObject] = []map[string]any{obj}
}
