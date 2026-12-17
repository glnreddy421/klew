package kube

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

func TestDescribePreStop(t *testing.T) {
	cases := []struct {
		h     *corev1.LifecycleHandler
		desc  string
		sleep int64
	}{
		{nil, "", 0},
		{&corev1.LifecycleHandler{Sleep: &corev1.SleepAction{Seconds: 15}}, "sleep 15s", 15},
		{&corev1.LifecycleHandler{Exec: &corev1.ExecAction{Command: []string{"/bin/sleep", "10"}}}, "exec /bin/sleep 10", 10},
		{&corev1.LifecycleHandler{Exec: &corev1.ExecAction{Command: []string{"sh", "-c", "sleep 5"}}}, "exec sh -c sleep 5", 5},
		{&corev1.LifecycleHandler{Exec: &corev1.ExecAction{Command: []string{"sh", "-c", "sleep 5 && nginx -s quit"}}}, "exec sh -c sleep 5 && nginx -s quit", 0},
		{&corev1.LifecycleHandler{HTTPGet: &corev1.HTTPGetAction{Path: "/drain", Port: intstr.FromInt32(8080)}}, "http-get :8080/drain", 0},
	}
	for _, c := range cases {
		desc, sleep := describePreStop(c.h)
		if desc != c.desc || sleep != c.sleep {
			t.Errorf("describePreStop(%+v) = %q, %d; want %q, %d", c.h, desc, sleep, c.desc, c.sleep)
		}
	}
}
