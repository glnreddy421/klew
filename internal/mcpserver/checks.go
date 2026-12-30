package mcpserver

import (
	"context"
	"fmt"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/glnreddy421/klew/v2/internal/reach"
	"github.com/glnreddy421/klew/v2/internal/upgrade"
)

// checkTimeout bounds klew_check_reachability and klew_check_upgrade.
const checkTimeout = time.Minute

func (s *Server) registerCheckTools(srv *mcp.Server) {
	mcp.AddTool(srv, &mcp.Tool{
		Name: "klew_check_reachability",
		Description: "Can workload A connect to B? Follows the connection through the cluster's objects: the Service and its port, targetPort and ready endpoints, " +
			"then the NetworkPolicies on both sides (outgoing from A, DNS, incoming to B), and names the object that blocks it. " +
			"Returns a verdict (allowed, blocked, partial, unclear), each step, and caveats. Sends no traffic: it reports what the rules allow, not live packets. " +
			"Cilium, Calico, Istio and admin policies are detected but not evaluated, which makes an otherwise allowed connection unclear. " +
			"Use it for connection timeouts or refusals between pods.",
		Annotations: readOnly("Check reachability", true),
		InputSchema: schemaFor[reachIn](map[string]func(*jsonschema.Schema){
			"protocol": enum("TCP", "UDP", "SCTP"),
		}),
	}, s.checkReachability)

	mcp.AddTool(srv, &mcp.Tool{
		Name: "klew_check_upgrade",
		Description: "What would break when this cluster moves to a newer Kubernetes minor version: removed API versions that clients still call or that objects were last written with, " +
			"nodes too old for the new control plane, and PodDisruptionBudgets that make node drains wait. Covers the whole cluster. " +
			"not_checked lists what the user's permissions did not allow; treat that as unknown, not fine. It cannot see manifests in Git or Helm charts.",
		Annotations: readOnly("Check a Kubernetes upgrade", true),
	}, s.checkUpgrade)
}

type reachIn struct {
	KubeContext string `json:"kube_context,omitempty" jsonschema:"Kube context name from klew_list_contexts. Omit to use the server default (kubeconfig current-context)."`
	Namespace   string `json:"namespace" jsonschema:"Namespace of the source, and of the destination unless to_namespace is set."`
	From        string `json:"from" jsonschema:"The workload or pod that opens the connection: Kind/name (Deployment/checkout, Pod/checkout-7f9c) or a bare name."`
	To          string `json:"to" jsonschema:"What it connects to: a Service, workload or pod, as Kind/name or a bare name (tried as a Service first)."`
	ToNamespace string `json:"to_namespace,omitempty" jsonschema:"Namespace of the destination when it differs."`
	Port        string `json:"port,omitempty" jsonschema:"Port number or name; for a Service, the Service's port. Omit when the destination has only one."`
	Protocol    string `json:"protocol,omitempty" jsonschema:"Transport protocol. Default TCP."`
}

type reachOut struct {
	Context string `json:"context"`
	reach.Result
}

func (s *Server) checkReachability(ctx context.Context, _ *mcp.CallToolRequest, in reachIn) (*mcp.CallToolResult, reachOut, error) {
	ns, err := parseNamespace(in.Namespace)
	if err != nil {
		return nil, reachOut{}, err
	}
	// given stays empty when it is omitted, so "db.billing" can name its own.
	toNS, given := ns, ""
	if in.ToNamespace != "" {
		if toNS, err = parseNamespace(in.ToNamespace); err != nil {
			return nil, reachOut{}, err
		}
		given = toNS
	}
	client, err := s.newClient(in.KubeContext, ns)
	if err != nil {
		return nil, reachOut{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	for _, n := range []string{ns, toNS} {
		if namespaceMissing(ctx, client, n) {
			return nil, reachOut{}, errNamespaceNotFound(n, client.Context)
		}
	}
	r, err := reach.Check(ctx, client, reach.Request{
		Namespace: ns, From: in.From, To: in.To, ToNamespace: given, Port: in.Port, Protocol: in.Protocol,
	})
	if err != nil {
		return nil, reachOut{}, fmt.Errorf("%s", clean(err.Error()))
	}
	r.Summary = clean(r.Summary)
	for i := range r.Steps {
		r.Steps[i].Detail = clean(r.Steps[i].Detail)
	}
	r.Caveats = mapSlice(r.Caveats, clean)
	// pod_count keeps the full number.
	r.To.Pods = capSlice(r.To.Pods, 10)
	return nil, reachOut{Context: client.Context, Result: r}, nil
}

type upgradeIn struct {
	KubeContext   string `json:"kube_context,omitempty" jsonschema:"Kube context name from klew_list_contexts. Omit to use the server default (kubeconfig current-context)."`
	TargetVersion string `json:"target_version,omitempty" jsonschema:"Kubernetes minor version to upgrade to, e.g. 1.38. Omit for the next one."`
}

func (s *Server) checkUpgrade(ctx context.Context, _ *mcp.CallToolRequest, in upgradeIn) (*mcp.CallToolResult, upgrade.Report, error) {
	client, err := s.newClient(in.KubeContext, "")
	if err != nil {
		return nil, upgrade.Report{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	r, err := s.upgradeCheck(ctx, client, in.TargetVersion)
	if err != nil {
		return nil, upgrade.Report{}, fmt.Errorf("%s", clean(err.Error()))
	}
	for i := range r.Items {
		r.Items[i].Title, r.Items[i].Detail = clean(r.Items[i].Title), clean(r.Items[i].Detail)
		r.Items[i].Objects = mapSlice(r.Items[i].Objects, clean)
	}
	if len(r.NotChecked) > 0 {
		r.NotChecked = briefWarnings(r.NotChecked)
	}
	return nil, r, nil
}
