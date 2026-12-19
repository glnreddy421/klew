package changes

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/glnreddy421/klew/v2/internal/model"
)

func helmRevs(base time.Time) []HelmRevision {
	return []HelmRevision{
		{Revision: 1, Time: base.Add(-time.Hour), Chart: "shop", ChartVersion: "1.0.0",
			Values: map[string]interface{}{"image": map[string]interface{}{"tag": "v1"}, "db": map[string]interface{}{"password": "hunter2"}}},
		{Revision: 2, Time: base.Add(30 * time.Second), Chart: "shop", ChartVersion: "1.1.0",
			Values: map[string]interface{}{"image": map[string]interface{}{"tag": "v2"}, "db": map[string]interface{}{"password": "s3cret"}}},
	}
}

func TestLinkHelmNamesUpgradeBehindRollout(t *testing.T) {
	at := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	m := &model.WorkloadChangeMarker{Name: "shop-api", Revision: 4, Time: model.TimestampFrom(at)}
	LinkHelm(m, "shop", "shop", helmRevs(at))
	want := &model.HelmUpgradeLink{Release: "shop", Namespace: "shop", Revision: 2, Chart: "shop 1.1.0",
		Values: []string{"db.password", "image.tag"}, ValuesTotal: 2}
	if !reflect.DeepEqual(m.Helm, want) {
		t.Fatalf("helm = %+v, want %+v", m.Helm, want)
	}
}

// Only value paths are kept: no value, redacted or not, may reach the link.
func TestLinkHelmNeverCarriesValues(t *testing.T) {
	at := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	m := &model.WorkloadChangeMarker{Time: model.TimestampFrom(at)}
	LinkHelm(m, "shop", "shop", helmRevs(at))
	for _, v := range append(m.Helm.Values, m.Helm.Chart) {
		if strings.Contains(v, "hunter2") || strings.Contains(v, "s3cret") {
			t.Fatalf("secret value leaked: %v", m.Helm)
		}
	}
}

func TestLinkHelmNoUpgradeNearRollout(t *testing.T) {
	at := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	m := &model.WorkloadChangeMarker{Time: model.TimestampFrom(at.Add(10 * time.Minute))}
	LinkHelm(m, "shop", "shop", helmRevs(at))
	if m.Helm != nil {
		t.Fatalf("linked an upgrade 10m away: %+v", m.Helm)
	}
}

func TestLinkHelmCapsValuePaths(t *testing.T) {
	at := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	prev, next := map[string]interface{}{}, map[string]interface{}{}
	for _, k := range []string{"a", "b", "c", "d", "e", "f", "g"} {
		prev[k], next[k] = "1", "2"
	}
	revs := []HelmRevision{{Revision: 1, Time: at.Add(-time.Hour), Values: prev}, {Revision: 2, Time: at, Values: next}}
	m := &model.WorkloadChangeMarker{Time: model.TimestampFrom(at)}
	LinkHelm(m, "ns", "rel", revs)
	if m.Helm == nil || len(m.Helm.Values) != maxLinkedValues || m.Helm.ValuesTotal != 7 || m.Helm.Chart != "" {
		t.Fatalf("helm = %+v", m.Helm)
	}
}
