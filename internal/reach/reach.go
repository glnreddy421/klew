// Package reach answers "can A reach B?" from what the cluster's objects say:
// the Service and its endpoints, and the NetworkPolicies on both sides. It
// only gets and lists; it sends no traffic, so it reports what the rules
// should allow, not what a packet did.
package reach

import (
	"fmt"
	"sort"
	"strings"

	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
)

// Verdict is the overall answer.
type Verdict string

const (
	// Allowed: nothing Klew read blocks the connection.
	Allowed Verdict = "allowed"
	// Blocked: something certain to stop the connection was found.
	Blocked Verdict = "blocked"
	// Partial: some of the Service's pods can be reached and some cannot.
	Partial Verdict = "partial"
	// Unclear: nothing blocks it, but something Klew cannot evaluate might.
	Unclear Verdict = "unclear"
)

// Status is the outcome of one step.
type Status string

// Step outcomes.
const (
	OK          Status = "ok"
	StatusBlock Status = "blocked"
	// StatusPartial: some of the destination's pods are blocked.
	StatusPartial Status = "partial"
	Unknown       Status = "unknown"
	Note          Status = "note"
)

// Step is one check along the way from source to destination.
type Step struct {
	Name   string `json:"name"`
	Status Status `json:"status"`
	Detail string `json:"detail"`
	// Objects are the objects the result rests on, as Kind/namespace/name.
	Objects []string `json:"objects,omitempty"`
}

// Endpoint is one side of the connection.
type Endpoint struct {
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	// Pods are the pods checked for this side.
	Pods []string `json:"pods,omitempty"`
	// PodCount is how many pods were checked, for when Pods is shortened.
	PodCount int `json:"pod_count,omitempty"`
}

func (e Endpoint) String() string { return e.Namespace + "/" + strings.ToLower(e.Kind) + "/" + e.Name }

// Result is the answer and how it was reached.
type Result struct {
	From     Endpoint `json:"from"`
	To       Endpoint `json:"to"`
	Port     string   `json:"port"`
	Protocol string   `json:"protocol"`
	Verdict  Verdict  `json:"verdict"`
	Summary  string   `json:"summary"`
	Steps    []Step   `json:"steps"`
	// Caveats say what the answer does not cover.
	Caveats []string `json:"caveats,omitempty"`
}

// Pod is what the evaluation needs to know about a pod.
type Pod struct {
	Name        string
	Namespace   string
	Labels      map[string]string
	IPs         []string
	HostNetwork bool
	Ready       bool
	// OtherDNS: it does not use the cluster's DNS.
	OtherDNS bool
	Ports    []corev1.ContainerPort
}

// Namespace holds a namespace's labels. Partial means the labels could not
// be read, so only the name label every namespace has is known.
type Namespace struct {
	Name    string
	Labels  map[string]string
	Partial bool
}

func object(kind, ns, name string) string { return kind + "/" + ns + "/" + name }

// policySide is the outcome of the policies on one side of a connection.
type policySide struct {
	allow Status // OK, StatusBlock or Unknown
	// selecting are the policies that apply; allowing the first that permits.
	selecting []networkingv1.NetworkPolicy
	allowing  string
	unsure    string
	viaIP     bool
}

// evalPolicies applies policies of one direction to subject. peer is the pod
// at the other end, dest the pod whose port is being connected to.
func evalPolicies(policies []networkingv1.NetworkPolicy, dir networkingv1.PolicyType, subject, peer, dest Pod, peerNS Namespace, port int32, proto corev1.Protocol) policySide {
	side := policySide{allow: OK}
	if subject.Namespace == peer.Namespace && subject.Name == peer.Name {
		return side // a pod can always reach itself
	}
	for _, np := range policies {
		if np.Namespace != subject.Namespace || !hasType(np, dir) || !selects(&np.Spec.PodSelector, subject.Labels) {
			continue
		}
		side.selecting = append(side.selecting, np)
	}
	if len(side.selecting) == 0 {
		return side
	}
	side.allow = StatusBlock
	for _, np := range side.selecting {
		for _, r := range rulesOf(np, dir) {
			if !portAllowed(r.ports, port, proto, dest) {
				continue
			}
			match, viaIP, unsure := peerAllowed(r.peers, np.Namespace, peer, peerNS)
			if match {
				// A match by pod is certain; keep looking for one when the
				// only match so far is by IP range.
				if side.allow != OK || side.viaIP && !viaIP {
					side.allow, side.allowing, side.viaIP = OK, np.Name, viaIP
				}
				continue
			}
			if unsure != "" && side.allow != OK {
				side.allow, side.unsure = Unknown, unsure
			}
		}
	}
	return side
}

type policyRule struct {
	ports []networkingv1.NetworkPolicyPort
	peers []networkingv1.NetworkPolicyPeer
}

func rulesOf(np networkingv1.NetworkPolicy, dir networkingv1.PolicyType) []policyRule {
	var out []policyRule
	if dir == networkingv1.PolicyTypeIngress {
		for _, r := range np.Spec.Ingress {
			out = append(out, policyRule{r.Ports, r.From})
		}
		return out
	}
	for _, r := range np.Spec.Egress {
		out = append(out, policyRule{r.Ports, r.To})
	}
	return out
}

// hasType applies the API's default when policyTypes is unset.
func hasType(np networkingv1.NetworkPolicy, dir networkingv1.PolicyType) bool {
	if len(np.Spec.PolicyTypes) == 0 {
		return dir == networkingv1.PolicyTypeIngress || len(np.Spec.Egress) > 0
	}
	for _, t := range np.Spec.PolicyTypes {
		if t == dir {
			return true
		}
	}
	return false
}

func portAllowed(ports []networkingv1.NetworkPolicyPort, port int32, proto corev1.Protocol, dest Pod) bool {
	if len(ports) == 0 {
		return true
	}
	for _, p := range ports {
		want := corev1.ProtocolTCP
		if p.Protocol != nil {
			want = *p.Protocol
		}
		if want != proto {
			continue
		}
		switch {
		case p.Port == nil:
			return true
		case p.Port.StrVal != "":
			if n, ok := namedPort(dest, p.Port.StrVal, proto); ok && n == port {
				return true
			}
		case p.EndPort != nil:
			if port >= p.Port.IntVal && port <= *p.EndPort {
				return true
			}
		case p.Port.IntVal == port:
			return true
		}
	}
	return false
}

func namedPort(p Pod, name string, proto corev1.Protocol) (int32, bool) {
	for _, cp := range p.Ports {
		cproto := cp.Protocol
		if cproto == "" {
			cproto = corev1.ProtocolTCP
		}
		if cp.Name == name && cproto == proto {
			return cp.ContainerPort, true
		}
	}
	return 0, false
}

// describePeers says in words who a side's policies allow, to show why the
// other pod is not among them.
func describePeers(policies []networkingv1.NetworkPolicy, dir networkingv1.PolicyType) string {
	var out []string
	seen := map[string]bool{}
	for _, np := range policies {
		for _, r := range rulesOf(np, dir) {
			d := describeRule(r)
			if !seen[d] {
				seen[d] = true
				out = append(out, d)
			}
		}
	}
	if len(out) == 0 {
		return "nothing"
	}
	return list(out, 4)
}

func describeRule(r policyRule) string {
	who := "any address"
	if len(r.peers) > 0 {
		var parts []string
		for _, p := range r.peers {
			parts = append(parts, describePeer(p))
		}
		who = strings.Join(parts, " or ")
	}
	if len(r.ports) == 0 {
		return who
	}
	var ports []string
	for _, p := range r.ports {
		proto := corev1.ProtocolTCP
		if p.Protocol != nil {
			proto = *p.Protocol
		}
		switch {
		case p.Port == nil:
			ports = append(ports, string(proto))
		case p.EndPort != nil:
			ports = append(ports, fmt.Sprintf("%s-%d/%s", p.Port.String(), *p.EndPort, proto))
		default:
			ports = append(ports, fmt.Sprintf("%s/%s", p.Port.String(), proto))
		}
	}
	return who + " on " + strings.Join(ports, ", ")
}

func list(items []string, n int) string {
	if len(items) <= n {
		return strings.Join(items, "; ")
	}
	return fmt.Sprintf("%s; and %d more", strings.Join(items[:n], "; "), len(items)-n)
}

func labelText(m map[string]string) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		// Added by controllers; no one writes policies against them.
		if k == "pod-template-hash" || k == "controller-revision-hash" || k == "pod-template-generation" {
			continue
		}
		keys = append(keys, k)
	}
	if len(keys) == 0 {
		return "no labels"
	}
	sort.Strings(keys)
	for i, k := range keys {
		keys[i] = k + "=" + m[k]
	}
	if len(keys) > 6 {
		return strings.Join(keys[:6], ",") + ",…"
	}
	return strings.Join(keys, ",")
}
