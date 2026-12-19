package kube

import (
	"context"
	"fmt"
	"sort"
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/glnreddy421/klew/v2/internal/model"
)

const (
	helmCollectorName   = "helm-releases"
	helmStatusLabel     = "status"
	helmPendingSelector = helmOwnerLabel + "=" + helmOwnerValue + "," + helmStatusLabel + " in (pending-install,pending-upgrade,pending-rollback)"
)

// collectHelmPending finds Helm releases whose latest revision is still
// pending. Helm keeps each revision's status in a label of its release Secret
// (or ConfigMap), so only pending revisions are listed and decoded; a
// release's other revisions are listed only when one of them is pending.
//
// Release history lives only in those Secrets. When Secrets cannot be listed
// and in-scope workloads carry Helm's release annotation, coverage names the
// releases that went unchecked instead of reporting nothing.
func collectHelmPending(ctx context.Context, env *CollectEnv, b *model.EvidenceBundle) {
	known := helmReleasesInScope(b.Workloads)
	if env.Options.Query != "" && len(known) == 0 {
		// One workload, not installed by Helm: nothing of Helm's applies.
		env.record(helmCollectorName, StatusNotInstalled, "no Helm-managed workloads in scope")
		return
	}
	objs, secretsDenied, err := listHelmPending(ctx, env.Client, env.Namespace)
	if err != nil {
		b.Warnings = append(b.Warnings, fmt.Sprintf("list Helm releases: %v", err))
		env.record(helmCollectorName, StatusFailed, err.Error())
		return
	}
	if secretsDenied {
		switch {
		case len(known) > 0:
			env.record(helmCollectorName, StatusNoPermission,
				fmt.Sprintf("needs list secrets; Helm releases %s not checked for stuck installs or upgrades", strings.Join(known, ", ")))
		default:
			env.record(helmCollectorName, StatusNotInstalled, "no Helm-managed workloads seen; Secrets not readable")
		}
	}
	for _, obj := range objs {
		rec, err := helmRecordFromStorage(obj)
		if err != nil {
			continue
		}
		if env.Options.Query != "" && !containsString(known, rec.Name) {
			continue
		}
		state := model.HelmReleaseState{
			Name: rec.Name, Namespace: rec.Namespace, Revision: rec.Revision, Status: rec.Status,
			Since: model.TimestampFrom(rec.Updated), Description: rec.Description,
			Chart: strings.TrimSpace(rec.Chart + " " + rec.ChartVersion),
		}
		if st := obj.labels[helmStatusLabel]; st != "" {
			state.Status = st // the label is what was selected on
		}
		latest, lastGood, ok := helmRevisionLabels(ctx, env.Client, rec.Namespace, rec.Name)
		if ok && latest > rec.Revision {
			continue // a newer revision exists: this pending one no longer blocks
		}
		if lastGood < rec.Revision {
			state.LastDeployed = lastGood
		}
		b.HelmPending = append(b.HelmPending, state)
	}
	sort.Slice(b.HelmPending, func(i, j int) bool { return b.HelmPending[i].Name < b.HelmPending[j].Name })
}

// helmReleasesInScope returns the Helm releases named by workloads'
// meta.helm.sh/release-name annotation, sorted.
func helmReleasesInScope(workloads []model.WorkloadSummary) []string {
	seen := map[string]bool{}
	var out []string
	for _, w := range workloads {
		if r := w.Annotations[helmMetaReleaseName]; r != "" && !seen[r] {
			seen[r] = true
			out = append(out, r)
		}
	}
	sort.Strings(out)
	return out
}

// listHelmPending lists pending release revisions from Secrets and, for
// Helm's ConfigMap driver, ConfigMaps. secretsDenied reports a forbidden
// Secrets list; a forbidden ConfigMaps list is ignored (that driver is rare).
func listHelmPending(ctx context.Context, client *Client, ns string) (objs []helmStorageObject, secretsDenied bool, err error) {
	opts := metav1.ListOptions{LabelSelector: helmPendingSelector}
	secs, serr := client.Clientset.CoreV1().Secrets(ns).List(ctx, opts)
	switch {
	case apierrors.IsForbidden(serr) || apierrors.IsUnauthorized(serr):
		secretsDenied = true
	case serr != nil:
		return nil, false, serr
	default:
		for i := range secs.Items {
			s := &secs.Items[i]
			if isHelmReleaseSecret(s) && len(s.Data[helmReleaseDataKey]) > 0 {
				objs = append(objs, helmStorageObject{kind: "Secret", namespace: s.Namespace, name: s.Name,
					created: s.CreationTimestamp.Time, labels: s.Labels, data: s.Data[helmReleaseDataKey]})
			}
		}
	}
	if cms, cerr := client.Clientset.CoreV1().ConfigMaps(ns).List(ctx, opts); cerr == nil {
		for i := range cms.Items {
			c := &cms.Items[i]
			if !isHelmReleaseConfigMap(c) {
				continue
			}
			raw := c.BinaryData[helmReleaseDataKey]
			if len(raw) == 0 {
				raw = []byte(c.Data[helmReleaseDataKey])
			}
			if len(raw) > 0 {
				objs = append(objs, helmStorageObject{kind: "ConfigMap", namespace: c.Namespace, name: c.Name,
					created: c.CreationTimestamp.Time, labels: c.Labels, data: raw})
			}
		}
	}
	return objs, secretsDenied, nil
}

// helmRevisionLabels reads one release's revision labels: the newest
// revision, and the newest that was deployed (deployed or superseded).
func helmRevisionLabels(ctx context.Context, client *Client, ns, release string) (latest, lastGood int, ok bool) {
	objs, access, _, err := listHelmStorageObjectsMatching(ctx, client, CatalogEntityScope{Namespace: ns}, helmReleaseNameLabel+"="+release)
	if err != nil || access != model.ResourceAccessAllowed {
		return 0, 0, false
	}
	for _, o := range objs {
		rev := helmRevisionFromLabels(o.labels, o.name)
		if rev > latest {
			latest = rev
		}
		if st := o.labels[helmStatusLabel]; (st == "deployed" || st == "superseded") && rev > lastGood {
			lastGood = rev
		}
	}
	return latest, lastGood, true
}
