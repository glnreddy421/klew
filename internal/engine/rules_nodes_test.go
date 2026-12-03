package engine

import (
	"testing"

	"github.com/glnreddy421/klew/v2/internal/model"
)

func TestNodePackingFindingsTightAndOverstated(t *testing.T) {
	b := model.EvidenceBundle{Nodes: []model.NodeSummary{
		{
			Name: "tight", Ready: true,
			AllocatableCPUM: 1000, AllocatableMemMi: 1000,
			RequestedCPUM: 950, RequestedMemMi: 920, PodCount: 10,
		},
		{
			Name: "waste", Ready: true,
			AllocatableCPUM: 4000, AllocatableMemMi: 8192,
			RequestedCPUM: 2000, RequestedMemMi: 4096, PodCount: 5,
			UsageCPUM: 100, UsageMemMi: 200, UsageKnown: true,
		},
		{
			Name: "fine", Ready: true,
			AllocatableCPUM: 4000, AllocatableMemMi: 8192,
			RequestedCPUM: 500, RequestedMemMi: 512, PodCount: 2,
			UsageCPUM: 400, UsageMemMi: 400, UsageKnown: true,
		},
		{
			Name: "no-metrics", Ready: true,
			AllocatableCPUM: 4000, AllocatableMemMi: 8192,
			RequestedCPUM: 2000, RequestedMemMi: 4096, PodCount: 3,
		},
	}}
	got := nodePackingFindings(b)
	want := map[string]bool{
		"tight/CPURequestsTight":         true,
		"tight/MemoryRequestsTight":      true,
		"waste/CPURequestsOverstated":    true,
		"waste/MemoryRequestsOverstated": true,
	}
	for _, f := range got {
		key := f.Object.Name + "/" + f.State
		if !want[key] {
			t.Fatalf("unexpected finding %s (%v)", key, f.Facts)
		}
		delete(want, key)
		if f.Rule != "node-packing" || f.Severity != model.SeverityWarning {
			t.Fatalf("bad meta for %s: %+v", key, f)
		}
	}
	for key := range want {
		t.Fatalf("missing finding %s", key)
	}
}

func TestNodePackingIsHygiene(t *testing.T) {
	if !HygieneRule("node-packing") {
		t.Fatal("node-packing should be hygiene so it does not name crash states")
	}
}

func TestNodeSignalsIncludeTightPacking(t *testing.T) {
	b := model.EvidenceBundle{Nodes: []model.NodeSummary{{
		Name: "n1", Ready: true,
		AllocatableCPUM: 1000, AllocatableMemMi: 1000,
		RequestedCPUM: 900, RequestedMemMi: 900,
	}}}
	sigs := nodeSignals(b)
	ids := map[string]bool{}
	for _, s := range sigs {
		ids[s.ID] = true
	}
	if !ids["node_cpu_requests_tight"] || !ids["node_mem_requests_tight"] {
		t.Fatalf("expected tight packing signals, got %v", ids)
	}
}
