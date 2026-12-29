package mcpserver

import (
	"context"
	"fmt"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/glnreddy421/klew/v2/internal/kube"
	"github.com/glnreddy421/klew/v2/internal/upgrade"
)

func TestCheckReachability(t *testing.T) {
	db := testPod("db-0", "Running", map[string]string{"app": "db"}, "pg")
	db.Spec.Containers[0].Ports = []corev1.ContainerPort{{ContainerPort: 5432}}
	deny := &networkingv1.NetworkPolicy{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "deny-all"}}
	cs := connect(t, resourceServer(t, Options{}, testPod("api-1", "Running", map[string]string{"app": "api"}, "api"), db, deny))
	res, out := call(t, cs, "klew_check_reachability", map[string]any{"namespace": "shop", "from": "Pod/api-1", "to": "Pod/db-0"})
	if res.IsError || out["verdict"] != "blocked" || out["port"] != "5432/TCP" {
		t.Errorf("result = %v %s", out, errText(res))
	}
	if res, _ := call(t, cs, "klew_check_reachability", map[string]any{"namespace": "shop", "from": "nope", "to": "Pod/db-0"}); !res.IsError {
		t.Error("unknown source accepted")
	}
}

func TestCheckUpgradeIsRedacted(t *testing.T) {
	s := resourceServer(t, Options{})
	var unchecked []string
	for i := range maxWarnings + 5 {
		unchecked = append(unchecked, fmt.Sprintf("kind %d", i))
	}
	s.upgradeCheck = func(_ context.Context, _ *kube.Client, target string) (upgrade.Report, error) {
		return upgrade.Report{Current: "v1.37.0", Target: target, NotChecked: unchecked, Items: []upgrade.Item{{Level: upgrade.Blocker, Title: "t", Detail: "owner jane@example.com", Objects: []string{"Node/a"}}}}, nil
	}
	res, out := call(t, connect(t, s), "klew_check_upgrade", map[string]any{"target_version": "1.38"})
	if res.IsError || out["target"] != "1.38" {
		t.Fatalf("result = %v %s", out, errText(res))
	}
	if d := out["items"].([]any)[0].(map[string]any)["detail"]; d == "owner jane@example.com" {
		t.Errorf("not redacted: %v", d)
	}
	list := out["not_checked"].([]any)
	if last := list[len(list)-1]; len(list) != maxWarnings+1 || !strings.Contains(last.(string), "5 more") {
		t.Errorf("not checked = %d entries, last %v", len(list), last)
	}
}
