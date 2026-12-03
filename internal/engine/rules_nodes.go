package engine

import (
	"fmt"

	"github.com/glnreddy421/klew/v2/internal/model"
)

// Packing thresholds: requests near allocatable mean the node is hard to
// schedule onto; requests high while live usage is low mean requests are
// overstated for rightsizing.
const (
	packingTightPct      = 90
	packingWasteReqPct   = 40
	packingWasteUsagePct = 25
)

// nodePackingFindings flags nodes whose pods request most of allocatable
// capacity, or request far more than live usage when metrics exist.
func nodePackingFindings(b model.EvidenceBundle) []model.Finding {
	var out []model.Finding
	for _, n := range b.Nodes {
		ref := model.ObjectRef{Kind: "Node", Name: n.Name}
		if n.AllocatableCPUM > 0 && pctOf(n.RequestedCPUM, n.AllocatableCPUM) >= packingTightPct {
			out = append(out, model.Finding{
				Rule: "node-packing", Object: ref, Severity: model.SeverityWarning,
				State: "CPURequestsTight",
				Facts: []string{fmt.Sprintf("requested %dm of %dm allocatable (%d%%) across %d pods",
					n.RequestedCPUM, n.AllocatableCPUM, pctOf(n.RequestedCPUM, n.AllocatableCPUM), n.PodCount)},
			})
		}
		if n.AllocatableMemMi > 0 && pctOf(n.RequestedMemMi, n.AllocatableMemMi) >= packingTightPct {
			out = append(out, model.Finding{
				Rule: "node-packing", Object: ref, Severity: model.SeverityWarning,
				State: "MemoryRequestsTight",
				Facts: []string{fmt.Sprintf("requested %dMi of %dMi allocatable (%d%%) across %d pods",
					n.RequestedMemMi, n.AllocatableMemMi, pctOf(n.RequestedMemMi, n.AllocatableMemMi), n.PodCount)},
			})
		}
		if !n.UsageKnown {
			continue
		}
		if n.AllocatableCPUM > 0 &&
			pctOf(n.RequestedCPUM, n.AllocatableCPUM) >= packingWasteReqPct &&
			pctOf(n.UsageCPUM, n.RequestedCPUM) <= packingWasteUsagePct {
			out = append(out, model.Finding{
				Rule: "node-packing", Object: ref, Severity: model.SeverityWarning,
				State: "CPURequestsOverstated",
				Facts: []string{fmt.Sprintf("usage %dm vs requested %dm (%d%% of requests; requests are %d%% of allocatable)",
					n.UsageCPUM, n.RequestedCPUM, pctOf(n.UsageCPUM, n.RequestedCPUM), pctOf(n.RequestedCPUM, n.AllocatableCPUM))},
			})
		}
		if n.AllocatableMemMi > 0 &&
			pctOf(n.RequestedMemMi, n.AllocatableMemMi) >= packingWasteReqPct &&
			pctOf(n.UsageMemMi, n.RequestedMemMi) <= packingWasteUsagePct {
			out = append(out, model.Finding{
				Rule: "node-packing", Object: ref, Severity: model.SeverityWarning,
				State: "MemoryRequestsOverstated",
				Facts: []string{fmt.Sprintf("usage %dMi vs requested %dMi (%d%% of requests; requests are %d%% of allocatable)",
					n.UsageMemMi, n.RequestedMemMi, pctOf(n.UsageMemMi, n.RequestedMemMi), pctOf(n.RequestedMemMi, n.AllocatableMemMi))},
			})
		}
	}
	return out
}

func pctOf(part, whole int64) int {
	if whole <= 0 {
		return 0
	}
	return int(part * 100 / whole)
}
