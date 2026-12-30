package upgrade

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/kubernetes/scheme"

	"github.com/glnreddy421/klew/v2/internal/kube"
)

// listLimit caps the objects read per kind.
const listLimit = 500

const lastApplied = "kubectl.kubernetes.io/last-applied-configuration"

// removal is an API version a coming release stops serving.
type removal struct {
	old         schema.GroupVersionKind
	minor       int
	replacement schema.GroupVersionKind
}

// removals lists the built-in API versions removed after minor from, up to
// and including to. The versions come from the Kubernetes API library, which
// records for every beta type when it is removed and what replaces it.
func removals(from, to int) []removal {
	var out []removal
	for gvk, typ := range scheme.Scheme.AllKnownTypes() {
		if strings.HasSuffix(gvk.Kind, "List") || gvk.Version == "__internal" {
			continue
		}
		obj := reflect.New(typ).Interface()
		r, ok := obj.(interface{ APILifecycleRemoved() (int, int) })
		if !ok {
			continue
		}
		major, minor := r.APILifecycleRemoved()
		if major != 1 || minor <= from || minor > to {
			continue
		}
		rm := removal{old: gvk, minor: minor}
		if rep, ok := obj.(interface {
			APILifecycleReplacement() schema.GroupVersionKind
		}); ok {
			rm.replacement = rep.APILifecycleReplacement()
		}
		out = append(out, rm)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].old.String() < out[j].old.String() })
	return out
}

// writtenAPIs finds live objects last written through an API version that the
// target no longer serves: whoever wrote them (a manifest, Helm, a
// controller) will fail to write them again.
func (k *checker) writtenAPIs(ctx context.Context) {
	rms := removals(k.from, k.to)
	if len(rms) == 0 {
		return
	}
	const what = "objects written with removed API versions"
	served, failed, err := kube.DiscoverResources(ctx, k.c)
	if err != nil {
		k.notChecked(what, err)
		return
	}
	missing := map[string]bool{}
	for _, gv := range failed {
		group, _, versioned := strings.Cut(gv, "/")
		if !versioned {
			group = "" // the core group's "v1"
		}
		missing[group] = true
	}
	for _, rm := range rms {
		res, ok := listAs(served, rm)
		if !ok {
			// Not served, unless the cluster failed to say so.
			for _, g := range []string{rm.old.Group, rm.replacement.Group} {
				if missing[g] {
					k.rep.NotChecked = append(k.rep.NotChecked, fmt.Sprintf("%s (%s in %s): the cluster did not answer for that API group", what, rm.old.Kind, rm.old.GroupVersion()))
					break
				}
			}
			continue
		}
		l, err := kube.ListResources(ctx, k.c, res, kube.ResourceListOptions{Limit: listLimit})
		if err != nil {
			if !apierrors.IsNotFound(err) {
				k.notChecked(what+" ("+res.Resource+")", err)
			}
			continue
		}
		var found []string
		for _, o := range l.Objects {
			if by := writer(o, rm.old.GroupVersion().String()); by != "" {
				found = append(found, fmt.Sprintf("%s (written by %s)", objectText(o), by))
			}
		}
		if l.More {
			k.rep.NotChecked = append(k.rep.NotChecked, fmt.Sprintf("%s: only the first %d %s were read", what, listLimit, res.Resource))
		}
		if len(found) == 0 {
			continue
		}
		detail := fmt.Sprintf("1.%d stops serving %s, so applying them that way again fails.", rm.minor, rm.old.GroupVersion())
		if !rm.replacement.Empty() {
			detail += fmt.Sprintf(" Change apiVersion to %s where they are defined.", rm.replacement.GroupVersion())
		}
		detail += " The objects themselves are kept."
		k.add(Item{Check: "removed-api-version", Level: Blocker,
			Title: fmt.Sprintf("%s last written as %s", count(len(found), rm.old.Kind+" was", rm.old.Kind+" objects were"), rm.old.GroupVersion()), Detail: detail}, found)
	}
}

// listAs picks the served resource holding rm's objects, preferring the
// replacement so the list keeps working on either side of the upgrade.
func listAs(served []kube.DiscoveredResource, rm removal) (kube.DiscoveredResource, bool) {
	var fallback *kube.DiscoveredResource
	for i, r := range served {
		if strings.Contains(r.Resource, "/") {
			continue
		}
		if r.Kind == rm.replacement.Kind && r.Group == rm.replacement.Group && r.Kind != "" {
			return r, true
		}
		if r.Kind == rm.old.Kind && r.Group == rm.old.Group {
			fallback = &served[i]
		}
	}
	if fallback == nil {
		return kube.DiscoveredResource{}, false
	}
	return *fallback, true
}

// writer names who last wrote o through apiVersion, or "" when no one did.
func writer(o unstructured.Unstructured, apiVersion string) string {
	if raw := o.GetAnnotations()[lastApplied]; raw != "" {
		var head metav1.TypeMeta
		if json.Unmarshal([]byte(raw), &head) == nil && head.APIVersion == apiVersion {
			return "kubectl apply"
		}
	}
	for _, m := range o.GetManagedFields() {
		if m.APIVersion == apiVersion {
			return m.Manager
		}
	}
	return ""
}

func objectText(o unstructured.Unstructured) string {
	if ns := o.GetNamespace(); ns != "" {
		return o.GetKind() + "/" + ns + "/" + o.GetName()
	}
	return o.GetKind() + "/" + o.GetName()
}
