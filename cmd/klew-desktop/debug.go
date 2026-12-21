package main

import (
	"context"
	"strings"

	"github.com/glnreddy421/klew/v2/internal/kube"
	"github.com/glnreddy421/klew/v2/internal/model"
)

// DebugContainersOptions selects the cluster and the browse scope used as a
// fallback when listing pods across all namespaces is forbidden.
type DebugContainersOptions struct {
	Namespace     string   `json:"namespace"`
	AllNamespaces bool     `json:"allNamespaces"`
	Namespaces    []string `json:"namespaces"`
	Kubeconfig    string   `json:"kubeconfig"`
	Context       string   `json:"context"`
}

// ListDebugContainers returns every ephemeral (debug) container on pods the
// current identity can list. Read-only: it lists pods and nothing else.
func (a *App) ListDebugContainers(opts DebugContainersOptions) (kube.DebugContainerList, error) {
	client, ns, err := a.resolveCatalogClient(CatalogOptions{
		Namespace:     opts.Namespace,
		AllNamespaces: opts.AllNamespaces,
		Namespaces:    opts.Namespaces,
		Kubeconfig:    opts.Kubeconfig,
		Context:       opts.Context,
	})
	if err != nil {
		return kube.DebugContainerList{AccessState: model.ResourceAccessError, Error: err.Error()}, err
	}
	fallback := opts.Namespaces
	if opts.Namespace != "" {
		fallback = append([]string{opts.Namespace}, fallback...)
	}
	if len(fallback) == 0 && ns != "" {
		fallback = []string{ns}
	}
	return kube.ListDebugContainers(a.bindingCtx(), client, fallback)
}

// DebugAccessOptions names the pod's namespace and cluster.
type DebugAccessOptions struct {
	Namespace  string `json:"namespace"`
	Kubeconfig string `json:"kubeconfig"`
	Context    string `json:"context"`
}

// GetDebugAccess reports whether the current identity may start a debug
// container in a namespace. It runs SelfSubjectAccessReviews, which only ask
// the API server and change nothing; it never starts a container.
func (a *App) GetDebugAccess(opts DebugAccessOptions) kube.DebugAccess {
	ns := strings.TrimSpace(opts.Namespace)
	client, _, err := a.resolveCatalogClient(CatalogOptions{
		Namespace:  ns,
		Kubeconfig: opts.Kubeconfig,
		Context:    opts.Context,
	})
	if err != nil {
		return kube.DebugAccess{Ephemeral: kube.DebugAccessUnknown, Copy: kube.DebugAccessUnknown, Error: err.Error()}
	}
	return kube.CheckDebugAccess(a.bindingCtx(), client, ns)
}

func (a *App) bindingCtx() context.Context {
	if a.ctx == nil {
		return context.Background()
	}
	return a.ctx
}
