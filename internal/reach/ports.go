package reach

import (
	"fmt"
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

// podPort is the port to use on a workload's or pod's own address.
func podPort(to target, port string, proto corev1.Protocol) (int32, string, error) {
	pod := to.pods[0]
	if port == "" {
		var have []string
		var n int32
		for _, cp := range pod.Ports {
			if portProtocol(cp.Protocol) == proto {
				n = cp.ContainerPort
				have = append(have, strconv.Itoa(int(n)))
			}
		}
		if len(have) != 1 {
			return 0, "", fmt.Errorf("name a port: %s %s declares %s", to.Kind, to.Name, orNone(have))
		}
		return n, fmt.Sprintf("%d/%s", n, proto), nil
	}
	if n, err := strconv.ParseInt(port, 10, 32); err == nil {
		if n < 1 || n > 65535 {
			return 0, "", fmt.Errorf("port must be between 1 and 65535, not %s", port)
		}
		return int32(n), fmt.Sprintf("%d/%s", n, proto), nil
	}
	if n, ok := namedPort(pod, port, proto); ok {
		return n, fmt.Sprintf("%d/%s", n, proto), nil
	}
	return 0, "", fmt.Errorf("no container of %s %s has a %s port named %q", to.Kind, to.Name, proto, port)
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
