package kube

import (
	"testing"

	"github.com/glnreddy421/klew/v2/internal/model"
)

func TestEnrichNodePackingSumsRequestsByNode(t *testing.T) {
	nodes := []model.NodeSummary{
		{Name: "n1", AllocatableCPUM: 4000, AllocatableMemMi: 8192},
		{Name: "n2", AllocatableCPUM: 2000, AllocatableMemMi: 4096},
	}
	scoped := []model.PodSummary{{
		Name: "a", Node: "n1",
		Containers: []model.ContainerStatus{
			{RequestsCPU: "500m", RequestsMem: "256Mi"},
			{RequestsCPU: "250m", RequestsMem: "128Mi"},
		},
	}}
	others := []model.PodSummary{
		{
			Name: "b", Node: "n1",
			Containers: []model.ContainerStatus{{RequestsCPU: "1", RequestsMem: "1Gi"}},
		},
		{
			Name: "c", Node: "n2",
			Containers: []model.ContainerStatus{{RequestsCPU: "100m", RequestsMem: "64Mi"}},
		},
		{Name: "pending", Node: ""},
	}
	EnrichNodePacking(nodes, scoped, others)
	if nodes[0].RequestedCPUM != 1750 || nodes[0].RequestedMemMi != 256+128+1024 || nodes[0].PodCount != 2 {
		t.Fatalf("n1 packing: cpu=%d mem=%d pods=%d", nodes[0].RequestedCPUM, nodes[0].RequestedMemMi, nodes[0].PodCount)
	}
	if nodes[1].RequestedCPUM != 100 || nodes[1].RequestedMemMi != 64 || nodes[1].PodCount != 1 {
		t.Fatalf("n2 packing: cpu=%d mem=%d pods=%d", nodes[1].RequestedCPUM, nodes[1].RequestedMemMi, nodes[1].PodCount)
	}
}

func TestEnrichNodePackingReplacesPriorValues(t *testing.T) {
	nodes := []model.NodeSummary{{Name: "n1", RequestedCPUM: 999, RequestedMemMi: 999, PodCount: 9}}
	EnrichNodePacking(nodes, []model.PodSummary{{
		Name: "a", Node: "n1",
		Containers: []model.ContainerStatus{{RequestsCPU: "100m", RequestsMem: "50Mi"}},
	}})
	if nodes[0].RequestedCPUM != 100 || nodes[0].RequestedMemMi != 50 || nodes[0].PodCount != 1 {
		t.Fatalf("got cpu=%d mem=%d pods=%d", nodes[0].RequestedCPUM, nodes[0].RequestedMemMi, nodes[0].PodCount)
	}
}
