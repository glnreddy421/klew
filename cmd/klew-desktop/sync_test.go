package main

import (
	"testing"

	"github.com/glnreddy421/klew/v2/internal/kube"
)

func TestFinishSyncKeepsNewerSelection(t *testing.T) {
	a := &App{cluster: kube.ClusterState{SelectedContext: "b", SelectedNamespace: "shop"}}

	st, moved := a.finishSync(kube.ClusterState{SelectedContext: "a"}, "a", "")
	if !moved || st.SelectedContext != "b" || a.cluster.SelectedContext != "b" {
		t.Fatalf("a finished sync switched the context back: %+v", a.cluster)
	}

	fresh := kube.ClusterState{SelectedContext: "b", SelectedNamespace: "shop", Namespaces: []string{"shop"}}
	if _, moved := a.finishSync(fresh, "b", "shop"); moved || len(a.cluster.Namespaces) != 1 {
		t.Fatalf("sync of the same selection was dropped: %+v", a.cluster)
	}

	// A namespace picked meanwhile stays, with the refreshed lists.
	a.cluster = kube.ClusterState{SelectedContext: "b", SelectedNamespace: "billing", SyncError: "old"}
	st, moved = a.finishSync(fresh, "b", "shop")
	if moved || st.SelectedNamespace != "billing" || len(a.cluster.Namespaces) != 1 || a.cluster.SyncError != "" {
		t.Fatalf("namespace change dropped the sync: %+v", a.cluster)
	}
}
