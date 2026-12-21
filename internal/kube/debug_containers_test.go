package kube

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	authorizationv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes/fake"
	"k8s.io/client-go/rest"
	k8stesting "k8s.io/client-go/testing"

	"github.com/glnreddy421/klew/v2/internal/model"
)

func debugPod(ns, name string, ecs []corev1.EphemeralContainer, statuses []corev1.ContainerStatus) *corev1.Pod {
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name, UID: types.UID("uid-" + name)},
		Spec: corev1.PodSpec{
			Containers:          []corev1.Container{{Name: "app", Image: "app:1"}},
			EphemeralContainers: ecs,
		},
		Status: corev1.PodStatus{EphemeralContainerStatuses: statuses},
	}
}

func ephemeral(name, image, target string) corev1.EphemeralContainer {
	return corev1.EphemeralContainer{
		EphemeralContainerCommon: corev1.EphemeralContainerCommon{Name: name, Image: image},
		TargetContainerName:      target,
	}
}

func TestParseEphemeralContainersStates(t *testing.T) {
	started := metav1.NewTime(time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC))
	finished := metav1.NewTime(time.Date(2026, 12, 20, 10, 5, 0, 0, time.UTC))
	pod := debugPod("shop", "orders-1",
		[]corev1.EphemeralContainer{
			ephemeral("debugger-run", "nicolaka/netshoot", "app"),
			ephemeral("debugger-done", "busybox", ""),
			ephemeral("debugger-pull", "private/img:1", "app"),
			ephemeral("debugger-new", "alpine", "app"),
		},
		[]corev1.ContainerStatus{
			{Name: "debugger-run", State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{StartedAt: started}}},
			{Name: "debugger-done", State: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{
				ExitCode: 130, Reason: "Error", Message: "password=hunter2 failed", StartedAt: started, FinishedAt: finished,
			}}},
			{Name: "debugger-pull", State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "ImagePullBackOff", Message: "pull failed"}}},
		},
	)
	got := ParseEphemeralContainers(pod)
	if len(got) != 4 {
		t.Fatalf("got %d containers, want 4", len(got))
	}
	run, done, pull, fresh := got[0], got[1], got[2], got[3]

	if run.State != DebugStateRunning || run.Target != "app" || run.StartedAt != "2026-12-20T10:00:00Z" || run.ExitCode != nil {
		t.Errorf("running: %+v", run)
	}
	if run.Namespace != "shop" || run.Pod != "orders-1" || run.PodUID != "uid-orders-1" || run.Image != "nicolaka/netshoot" {
		t.Errorf("running identity: %+v", run)
	}
	if done.State != DebugStateTerminated || done.ExitCode == nil || *done.ExitCode != 130 || done.Reason != "Error" {
		t.Errorf("terminated: %+v", done)
	}
	if done.FinishedAt != "2026-12-20T10:05:00Z" || done.Target != "" {
		t.Errorf("terminated times/target: %+v", done)
	}
	if strings.Contains(done.Message, "hunter2") {
		t.Errorf("terminated message not redacted: %q", done.Message)
	}
	if pull.State != DebugStateWaiting || pull.Reason != "ImagePullBackOff" {
		t.Errorf("waiting: %+v", pull)
	}
	if fresh.State != DebugStateWaiting || fresh.Reason != "NoStatus" {
		t.Errorf("no status: %+v", fresh)
	}
}

func TestParseEphemeralContainersNone(t *testing.T) {
	if got := ParseEphemeralContainers(debugPod("a", "b", nil, nil)); got != nil {
		t.Fatalf("want nil, got %+v", got)
	}
	if got := ParseEphemeralContainers(nil); got != nil {
		t.Fatalf("want nil for nil pod, got %+v", got)
	}
}

func TestParseEphemeralContainersMany(t *testing.T) {
	var ecs []corev1.EphemeralContainer
	for i := 0; i < 60; i++ {
		ecs = append(ecs, ephemeral(fmt.Sprintf("debugger-%02d", i), "busybox", "app"))
	}
	got := ParseEphemeralContainers(debugPod("ns", "p", ecs, nil))
	if len(got) != 60 {
		t.Fatalf("got %d, want 60", len(got))
	}
	if got[59].Name != "debugger-59" {
		t.Fatalf("order not kept: %s", got[59].Name)
	}
}

func TestListDebugContainersAllNamespaces(t *testing.T) {
	cs := fake.NewSimpleClientset(
		debugPod("a", "p1", []corev1.EphemeralContainer{ephemeral("d1", "busybox", "app")}, nil),
		debugPod("b", "p2", nil, nil),
		debugPod("c", "p3", []corev1.EphemeralContainer{ephemeral("d2", "alpine", "")}, []corev1.ContainerStatus{
			{Name: "d2", State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}}},
		}),
	)
	var verbs []string
	cs.PrependReactor("*", "*", func(a k8stesting.Action) (bool, runtime.Object, error) {
		verbs = append(verbs, a.GetVerb())
		return false, nil, nil
	})
	got, err := ListDebugContainers(context.Background(), &Client{Clientset: cs}, []string{"a"})
	if err != nil {
		t.Fatal(err)
	}
	if got.AccessState != model.ResourceAccessAllowed || !got.AllScope || got.Total != 2 || got.PodsScanned != 3 {
		t.Fatalf("unexpected list: %+v", got)
	}
	if got.Items[0].Name != "d2" {
		t.Errorf("running should sort first, got %s", got.Items[0].Name)
	}
	for _, v := range verbs {
		if v != "list" {
			t.Errorf("non-read call %q", v)
		}
	}
}

func forbidPodsIn(cs *fake.Clientset, allowed map[string]bool) {
	cs.PrependReactor("list", "pods", func(a k8stesting.Action) (bool, runtime.Object, error) {
		ns := a.GetNamespace()
		if allowed[ns] {
			return false, nil, nil
		}
		return true, nil, apierrors.NewForbidden(schema.GroupResource{Resource: "pods"}, "", fmt.Errorf("denied"))
	})
}

func TestListDebugContainersFallsBackToScope(t *testing.T) {
	cs := fake.NewSimpleClientset(
		debugPod("team", "p1", []corev1.EphemeralContainer{ephemeral("d1", "busybox", "app")}, nil),
		debugPod("other", "p2", []corev1.EphemeralContainer{ephemeral("d2", "busybox", "app")}, nil),
	)
	forbidPodsIn(cs, map[string]bool{"team": true})
	got, err := ListDebugContainers(context.Background(), &Client{Clientset: cs}, []string{"team", "secret-ns", "team"})
	if err != nil {
		t.Fatal(err)
	}
	if got.AccessState != model.ResourceAccessAllowed || got.AllScope {
		t.Fatalf("unexpected state: %+v", got)
	}
	if got.Total != 1 || got.Items[0].Namespace != "team" {
		t.Fatalf("want only team's container, got %+v", got.Items)
	}
	if len(got.Denied) != 1 || got.Denied[0] != "secret-ns" {
		t.Fatalf("denied = %v", got.Denied)
	}
}

func TestListDebugContainersForbiddenEverywhere(t *testing.T) {
	cs := fake.NewSimpleClientset()
	forbidPodsIn(cs, nil)
	got, err := ListDebugContainers(context.Background(), &Client{Clientset: cs}, []string{"x"})
	if err != nil {
		t.Fatal(err)
	}
	if got.AccessState != model.ResourceAccessForbidden || len(got.Items) != 0 {
		t.Fatalf("want forbidden, got %+v", got)
	}
}

func TestListDebugContainersCapsRows(t *testing.T) {
	var objs []runtime.Object
	for i := 0; i < DebugContainersLimit+20; i++ {
		objs = append(objs, debugPod("ns", fmt.Sprintf("p%04d", i), []corev1.EphemeralContainer{ephemeral("d", "busybox", "")}, nil))
	}
	got, err := ListDebugContainers(context.Background(), &Client{Clientset: fake.NewSimpleClientset(objs...)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != DebugContainersLimit+20 || len(got.Items) != DebugContainersLimit {
		t.Fatalf("total=%d items=%d", got.Total, len(got.Items))
	}
}

func TestCheckDebugAccess(t *testing.T) {
	cs := fake.NewSimpleClientset()
	cs.PrependReactor("create", "selfsubjectaccessreviews", func(a k8stesting.Action) (bool, runtime.Object, error) {
		review := a.(k8stesting.CreateAction).GetObject().(*authorizationv1.SelfSubjectAccessReview)
		attrs := review.Spec.ResourceAttributes
		allowed := attrs.Subresource == "ephemeralcontainers" && attrs.Verb == "patch" && attrs.Namespace == "shop"
		review.Status.Allowed = allowed
		return true, review, nil
	})
	c := &Client{Clientset: cs, Context: "debug-access-test", Config: &rest.Config{Host: "h"}}
	got := CheckDebugAccess(context.Background(), c, "shop")
	if got.Ephemeral != DebugAccessAllowed || got.Copy != DebugAccessDenied {
		t.Fatalf("got %+v", got)
	}
	if got := CheckDebugAccess(context.Background(), c, ""); got.Ephemeral != DebugAccessUnknown {
		t.Fatalf("empty namespace should be unknown, got %+v", got)
	}
}

func TestCheckDebugAccessReviewFails(t *testing.T) {
	cs := fake.NewSimpleClientset()
	cs.PrependReactor("create", "selfsubjectaccessreviews", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, fmt.Errorf("authorization API unavailable")
	})
	c := &Client{Clientset: cs, Context: "debug-access-fail", Config: &rest.Config{Host: "h2"}}
	got := CheckDebugAccess(context.Background(), c, "shop")
	if got.Ephemeral != DebugAccessUnknown || got.Copy != DebugAccessUnknown || got.Error == "" {
		t.Fatalf("got %+v", got)
	}
}
