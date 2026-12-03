package kube

import (
	"context"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	metricsclient "k8s.io/metrics/pkg/client/clientset/versioned"

	"github.com/glnreddy421/klew/v2/internal/model"
)

// EnrichNodePacking sets each node's Requested* and PodCount from the given
// pods (typically investigation pods plus NodePods). Pods with no node name
// are skipped. Existing packing fields are replaced, not added to.
func EnrichNodePacking(nodes []model.NodeSummary, podLists ...[]model.PodSummary) {
	if len(nodes) == 0 {
		return
	}
	type pack struct {
		cpu, mem int64
		pods     int
	}
	byNode := map[string]*pack{}
	for _, list := range podLists {
		for _, p := range list {
			if p.Node == "" {
				continue
			}
			slot := byNode[p.Node]
			if slot == nil {
				slot = &pack{}
				byNode[p.Node] = slot
			}
			slot.pods++
			for _, c := range p.Containers {
				slot.cpu += milliCPU(c.RequestsCPU)
				slot.mem += mebiMem(c.RequestsMem)
			}
		}
	}
	for i := range nodes {
		n := &nodes[i]
		n.RequestedCPUM = 0
		n.RequestedMemMi = 0
		n.PodCount = 0
		if slot := byNode[n.Name]; slot != nil {
			n.RequestedCPUM = slot.cpu
			n.RequestedMemMi = slot.mem
			n.PodCount = slot.pods
		}
	}
}

// AttachNodeUsage fills Usage* on nodes from metrics.k8s.io NodeMetrics when
// the Metrics API is available. Nodes with no metrics row are left unchanged.
func AttachNodeUsage(ctx context.Context, client *Client, nodes []model.NodeSummary) {
	if client == nil || client.Config == nil || len(nodes) == 0 {
		return
	}
	mc, err := metricsclient.NewForConfig(client.Config)
	if err != nil {
		return
	}
	list, err := mc.MetricsV1beta1().NodeMetricses().List(ctx, metav1.ListOptions{})
	if err != nil {
		return
	}
	usage := map[string][2]int64{}
	for _, nm := range list.Items {
		var cpuM, memMi int64
		if cpu := nm.Usage.Cpu(); cpu != nil {
			cpuM = cpu.MilliValue()
		}
		if mem := nm.Usage.Memory(); mem != nil {
			memMi = mem.Value() / (1024 * 1024)
		}
		usage[nm.Name] = [2]int64{cpuM, memMi}
	}
	for i := range nodes {
		if u, ok := usage[nodes[i].Name]; ok {
			nodes[i].UsageCPUM = u[0]
			nodes[i].UsageMemMi = u[1]
			nodes[i].UsageKnown = true
		}
	}
}
