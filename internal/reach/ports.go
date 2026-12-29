package reach

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	corev1 "k8s.io/api/core/v1"
)

// errNoPort: the Service exists but does not serve the port asked for, which
// is an answer rather than a mistake in the question.
type errNoPort string

func (e errNoPort) Error() string { return string(e) }

func parseProtocol(s string) (corev1.Protocol, error) {
	switch p := corev1.Protocol(strings.ToUpper(strings.TrimSpace(s))); p {
	case "":
		return corev1.ProtocolTCP, nil
	case corev1.ProtocolTCP, corev1.ProtocolUDP, corev1.ProtocolSCTP:
		return p, nil
	}
	return "", fmt.Errorf("protocol must be TCP, UDP or SCTP, not %q", s)
}

// parseDestination splits "payments.billing:8080" into its parts. The
// namespace may also be written as payments.billing.svc.cluster.local.
func parseDestination(req Request) (name, ns, port string, err error) {
	name, ns, port = strings.TrimSpace(req.To), req.ToNamespace, strings.TrimSpace(req.Port)
	if i := strings.LastIndex(name, ":"); i >= 0 {
		if port != "" && port != name[i+1:] {
			return "", "", "", fmt.Errorf("two ports given: %s and %s", name[i+1:], port)
		}
		name, port = name[:i], name[i+1:]
	}
	kind, base, hasKind := strings.Cut(name, "/")
	if !hasKind {
		kind, base = "", name
	}
	// Only a Service has a DNS name; other objects' names may contain dots.
	if k := strings.ToLower(kind); k == "" || k == "svc" || k == "service" {
		if svc, rest, ok := strings.Cut(base, "."); ok {
			dnsNS, _, _ := strings.Cut(rest, ".")
			if ns != "" && ns != dnsNS {
				return "", "", "", fmt.Errorf("two namespaces given: %s and %s", dnsNS, ns)
			}
			name, ns = "svc/"+svc, dnsNS
		}
	}
	if ns == "" {
		ns = req.Namespace
	}
	return name, ns, port, nil
}

func portProtocol(p corev1.Protocol) corev1.Protocol {
	if p == "" {
		return corev1.ProtocolTCP
	}
	return p
}

func servicePort(svc *corev1.Service, port string, proto corev1.Protocol) (corev1.ServicePort, error) {
	var have []string
	var match []corev1.ServicePort
	for _, p := range svc.Spec.Ports {
		label := fmt.Sprintf("%d/%s", p.Port, portProtocol(p.Protocol))
		if p.Name != "" {
			label += " (" + p.Name + ")"
		}
		have = append(have, label)
		if portProtocol(p.Protocol) == proto && (port == "" || port == p.Name || port == strconv.Itoa(int(p.Port))) {
			match = append(match, p)
		}
	}
	switch {
	case len(match) == 1:
		return match[0], nil
	case len(match) > 1:
		return corev1.ServicePort{}, fmt.Errorf("name a port, Service %s has several: %s", svc.Name, strings.Join(have, ", "))
	case port == "":
		return corev1.ServicePort{}, fmt.Errorf("no %s port on Service %s; it has %s", proto, svc.Name, orNone(have))
	}
	return corev1.ServicePort{}, errNoPort(fmt.Sprintf("Service %s does not serve port %s/%s; it has %s", svc.Name, port, proto, orNone(have)))
}

func orNone(have []string) string {
	if len(have) == 0 {
		return "none"
	}
	return strings.Join(have, ", ")
}

// targetPort is the pod port a Service port leads to.
func targetPort(p Pod, sp corev1.ServicePort, proto corev1.Protocol) (int32, bool) {
	if sp.TargetPort.StrVal != "" {
		return namedPort(p, sp.TargetPort.StrVal, proto)
	}
	if sp.TargetPort.IntVal != 0 {
		return sp.TargetPort.IntVal, true
	}
	return sp.Port, true
}

// podPorts are the port to use on each pod of a workload, at the pod's own
// address. A name can stand for different numbers on different pods, as in the
// middle of a rollout; pods without that name are left out.
func podPorts(to target, port string, proto corev1.Protocol) ([]Pod, []int32, string, error) {
	n := int32(0)
	if port == "" {
		var have []string
		for _, cp := range to.pods[0].Ports {
			if portProtocol(cp.Protocol) != proto {
				continue
			}
			if text := strconv.Itoa(int(cp.ContainerPort)); !slices.Contains(have, text) {
				n, have = cp.ContainerPort, append(have, text)
			}
		}
		if len(have) != 1 {
			return nil, nil, "", fmt.Errorf("name a port: %s %s declares %s", to.Kind, to.Name, orNone(have))
		}
	} else if v, err := strconv.ParseInt(port, 10, 32); err == nil {
		if v < 1 || v > 65535 {
			return nil, nil, "", fmt.Errorf("port must be between 1 and 65535, not %s", port)
		}
		n = int32(v)
	}
	var pods []Pod
	var ports []int32
	same := true
	for _, p := range to.pods {
		pn := n
		if pn == 0 {
			var ok bool
			if pn, ok = namedPort(p, port, proto); !ok {
				continue
			}
		}
		pods, ports = append(pods, p), append(ports, pn)
		same = same && pn == ports[0]
	}
	if len(pods) == 0 {
		return nil, nil, "", fmt.Errorf("no container of %s %s has a %s port named %q", to.Kind, to.Name, proto, port)
	}
	if !same {
		return pods, ports, port + "/" + string(proto), nil
	}
	return pods, ports, fmt.Sprintf("%d/%s", ports[0], proto), nil
}

func undeclared(p Pod, port int32, proto corev1.Protocol) bool {
	for _, cp := range p.Ports {
		if cp.ContainerPort == port && portProtocol(cp.Protocol) == proto {
			return false
		}
	}
	return true
}

func anyReady(pods []Pod) bool {
	for _, p := range pods {
		if p.Ready {
			return true
		}
	}
	return false
}
