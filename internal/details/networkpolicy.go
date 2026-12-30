package details

import (
	"context"
	"fmt"
	"sort"
	"strings"

	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type networkPolicyProvider struct{}

func (networkPolicyProvider) Kind() string { return "NetworkPolicy" }

func (networkPolicyProvider) Build(ctx context.Context, req *Request) (*ObjectDetail, error) {
	np, err := getNetworkPolicy(ctx, req)
	if err != nil {
		return nil, err
	}
	sel := labelSelectorSummary(&np.Spec.PodSelector)
	if sel == "" {
		sel = "all pods"
	}
	podRows, podCount := networkPolicyPods(ctx, req, &np.Spec.PodSelector)
	types := make([]string, 0, len(np.Spec.PolicyTypes))
	for _, t := range np.Spec.PolicyTypes {
		types = append(types, string(t))
	}
	detail := &ObjectDetail{
		Title:    "NetworkPolicy/" + np.Name,
		Category: "network",
		Status:   StatusBadge{Tone: "healthy", Label: strings.Join(types, ", ")},
		Summary: fields(
			"Pod Selector", sel,
			"Policy Types", strings.Join(types, ", "),
			"Affected Pods", podCount,
		),
	}
	var sections []Section
	sections = append(sections, sectionFields("podSelector", "Pod Selector", GroupRelationships, fields(
		"Selector", sel,
	)))
	if rows := netpolIngressRows(np.Spec.Ingress); len(rows) > 0 {
		sections = append(sections, sectionTable("ingressRules", "Ingress Rules", GroupSpec,
			[]string{"From", "Ports"}, rows))
	}
	if rows := netpolEgressRows(np.Spec.Egress); len(rows) > 0 {
		sections = append(sections, sectionTable("egressRules", "Egress Rules", GroupSpec,
			[]string{"To", "Ports"}, rows))
	}
	sections = append(sections, sectionFields("policyTypes", "Policy Types", GroupSpec, fields(
		"Types", strings.Join(types, ", "),
	)))
	if len(podRows) > 0 {
		sections = append(sections, sectionTable("affectedPods", "Affected Pods", GroupRelationships,
			[]string{"Name", "Phase", "Ready"}, podRows))
	}
	sections = append(sections, metaSections(np.Labels, np.Annotations, ownerRefsFromMeta(np.OwnerReferences, np.Namespace))...)
	if mf := managedFieldsSection(np.ManagedFields); !mf.Empty() {
		sections = append(sections, mf)
	}
	detail.Sections = sections
	return detail, nil
}

// networkPolicyPods lists the pods a policy selects and how many there are. An
// empty selector selects every pod in the namespace. The count says so when
// the pods cannot be listed, rather than reading as zero.
func networkPolicyPods(ctx context.Context, req *Request, podSelector *metav1.LabelSelector) ([][]string, string) {
	selector, err := metav1.LabelSelectorAsSelector(podSelector)
	c := cs(req)
	if err != nil || c == nil {
		return nil, "unknown"
	}
	list, err := c.CoreV1().Pods(nsOr(req, "")).List(ctx, metav1.ListOptions{
		LabelSelector: selector.String(),
		Limit:         batchRelationshipListLimit,
	})
	if err != nil {
		return nil, "unknown (pods could not be listed)"
	}
	rows := make([][]string, 0, len(list.Items))
	for _, pod := range list.Items {
		rows = append(rows, []string{pod.Name, string(pod.Status.Phase), podReadyLabel(pod)})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i][0] < rows[j][0] })
	count := fmtInt(len(rows))
	if list.Continue != "" {
		count += "+"
	}
	return rows, count
}

func netpolIngressRows(rules []networkingv1.NetworkPolicyIngressRule) [][]string {
	var rows [][]string
	for _, r := range rules {
		rows = append(rows, []string{peerList(r.From), portList(r.Ports)})
	}
	return rows
}

func netpolEgressRows(rules []networkingv1.NetworkPolicyEgressRule) [][]string {
	var rows [][]string
	for _, r := range rules {
		rows = append(rows, []string{peerList(r.To), portList(r.Ports)})
	}
	return rows
}

func peerList(peers []networkingv1.NetworkPolicyPeer) string {
	if len(peers) == 0 {
		return "*"
	}
	var parts []string
	for _, p := range peers {
		switch {
		case p.PodSelector != nil:
			parts = append(parts, "pod:"+selectorString(p.PodSelector.MatchLabels))
		case p.NamespaceSelector != nil:
			parts = append(parts, "ns:"+selectorString(p.NamespaceSelector.MatchLabels))
		case p.IPBlock != nil:
			parts = append(parts, "cidr:"+p.IPBlock.CIDR)
		}
	}
	return strings.Join(parts, "; ")
}

func portList(ports []networkingv1.NetworkPolicyPort) string {
	if len(ports) == 0 {
		return "*"
	}
	var parts []string
	for _, p := range ports {
		proto := "TCP"
		if p.Protocol != nil {
			proto = string(*p.Protocol)
		}
		port := "*"
		if p.Port != nil {
			port = p.Port.String()
		}
		parts = append(parts, fmt.Sprintf("%s/%s", port, proto))
	}
	return strings.Join(parts, ", ")
}
