package reach

import (
	"net/netip"

	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
)

const nameLabel = "kubernetes.io/metadata.name"

func selects(s *metav1.LabelSelector, set map[string]string) bool {
	sel, err := metav1.LabelSelectorAsSelector(s)
	return err == nil && sel.Matches(labels.Set(set))
}

// peerAllowed reports whether peers include pod. viaIP is true when it is
// included only through an ipBlock, which network plugins apply to pod
// addresses differently. unsure is set when the answer needs namespace
// labels that could not be read.
func peerAllowed(peers []networkingv1.NetworkPolicyPeer, policyNS string, pod Pod, ns Namespace) (match, viaIP bool, unsure string) {
	if len(peers) == 0 {
		return true, false, ""
	}
	for _, p := range peers {
		if p.IPBlock != nil {
			if inBlock(p.IPBlock, pod.IPs) {
				viaIP = true
			}
			continue
		}
		if p.PodSelector != nil && !selects(p.PodSelector, pod.Labels) {
			continue
		}
		if p.NamespaceSelector == nil {
			if pod.Namespace == policyNS {
				return true, false, ""
			}
			continue
		}
		if selects(p.NamespaceSelector, ns.Labels) {
			if ns.Partial && !onlyNameLabel(p.NamespaceSelector) {
				unsure = "the labels of namespace " + ns.Name + " could not be read"
				continue
			}
			return true, false, ""
		}
		if ns.Partial && !onlyNameLabel(p.NamespaceSelector) {
			unsure = "the labels of namespace " + ns.Name + " could not be read"
		}
	}
	return viaIP, viaIP, unsure
}

// onlyNameLabel reports whether s needs no label beyond the name label, which
// is known without reading the namespace.
func onlyNameLabel(s *metav1.LabelSelector) bool {
	for k := range s.MatchLabels {
		if k != nameLabel {
			return false
		}
	}
	for _, e := range s.MatchExpressions {
		if e.Key != nameLabel {
			return false
		}
	}
	return true
}

func inBlock(b *networkingv1.IPBlock, ips []string) bool {
	for _, s := range ips {
		ip, err := netip.ParseAddr(s)
		if err != nil || !contains(b.CIDR, ip) {
			continue
		}
		excepted := false
		for _, e := range b.Except {
			excepted = excepted || contains(e, ip)
		}
		if !excepted {
			return true
		}
	}
	return false
}

func contains(cidr string, ip netip.Addr) bool {
	p, err := netip.ParsePrefix(cidr)
	return err == nil && p.Contains(ip)
}

func describePeer(p networkingv1.NetworkPolicyPeer) string {
	if p.IPBlock != nil {
		s := "addresses in " + p.IPBlock.CIDR
		if len(p.IPBlock.Except) > 0 {
			s += " (with exceptions)"
		}
		return s
	}
	who := "all pods"
	if p.PodSelector != nil {
		if s := selectorText(p.PodSelector); s != "" {
			who = "pods with " + s
		}
	}
	if p.NamespaceSelector == nil {
		return who + " in the same namespace"
	}
	if s := selectorText(p.NamespaceSelector); s != "" {
		return who + " in namespaces with " + s
	}
	return who + " in any namespace"
}

func selectorText(s *metav1.LabelSelector) string {
	sel, err := metav1.LabelSelectorAsSelector(s)
	if err != nil {
		return "an invalid selector"
	}
	return sel.String()
}
