package main

import (
	"context"
	"time"

	"github.com/glnreddy421/klew/v2/internal/reach"
)

const reachTimeout = 45 * time.Second

// ReachOptions asks whether From can connect to To. From and To are
// Kind/name.
type ReachOptions struct {
	Context     string `json:"context"`
	Kubeconfig  string `json:"kubeconfig"`
	Namespace   string `json:"namespace"`
	From        string `json:"from"`
	ToNamespace string `json:"toNamespace"`
	To          string `json:"to"`
	Port        string `json:"port"`
	Protocol    string `json:"protocol"`
}

// CheckReach says whether the cluster's Services and NetworkPolicies let one
// workload connect to another. Read-only: it gets and lists objects and sends
// no traffic.
func (a *App) CheckReach(opts ReachOptions) (reach.Result, error) {
	client, ns, err := a.resolveCatalogClient(CatalogOptions{Context: opts.Context, Kubeconfig: opts.Kubeconfig, Namespace: opts.Namespace})
	if err != nil {
		return reach.Result{}, err
	}
	ctx, cancel := context.WithTimeout(a.bindingCtx(), reachTimeout)
	defer cancel()
	return reach.Check(ctx, client, reach.Request{
		Namespace: ns, From: opts.From, To: opts.To, ToNamespace: opts.ToNamespace, Port: opts.Port, Protocol: opts.Protocol,
	})
}

// ReachChoicesOptions names the namespace to pick from.
type ReachChoicesOptions struct {
	Context    string `json:"context"`
	Kubeconfig string `json:"kubeconfig"`
	Namespace  string `json:"namespace"`
}

// ReachChoices lists what can be picked as either end of a connection.
func (a *App) ReachChoices(opts ReachChoicesOptions) (reach.Choices, error) {
	client, ns, err := a.resolveCatalogClient(CatalogOptions{Context: opts.Context, Kubeconfig: opts.Kubeconfig, Namespace: opts.Namespace})
	if err != nil {
		return reach.Choices{}, err
	}
	ctx, cancel := context.WithTimeout(a.bindingCtx(), reachTimeout)
	defer cancel()
	return reach.ListChoices(ctx, client, ns), nil
}
