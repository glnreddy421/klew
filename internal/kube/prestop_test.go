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

func TestPodSecretUses(t *testing.T) {
	yes := true
	pod := corev1.Pod{Spec: corev1.PodSpec{
		Volumes: []corev1.Volume{
			{Name: "tls", VolumeSource: corev1.VolumeSource{Secret: &corev1.SecretVolumeSource{SecretName: "web-tls"}}},
			{Name: "bundle", VolumeSource: corev1.VolumeSource{Projected: &corev1.ProjectedVolumeSource{Sources: []corev1.VolumeProjection{
				{Secret: &corev1.SecretProjection{LocalObjectReference: corev1.LocalObjectReference{Name: "ca"}, Optional: &yes}}}}}},
		},
		InitContainers: []corev1.Container{{Name: "wait-db", Env: []corev1.EnvVar{{Name: "DB_PASSWORD", ValueFrom: &corev1.EnvVarSource{
			SecretKeyRef: &corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "db-creds"}, Key: "password"}}}}}},
		Containers:       []corev1.Container{{Name: "app", EnvFrom: []corev1.EnvFromSource{{SecretRef: &corev1.SecretEnvSource{LocalObjectReference: corev1.LocalObjectReference{Name: "app-env"}}}}}},
		ImagePullSecrets: []corev1.LocalObjectReference{{Name: "regcred"}},
	}}
	got := podSecretUses(pod)
	want := []string{
		"web-tls|volume tls|false", "ca|projected volume bundle|true",
		"db-creds|init container wait-db env DB_PASSWORD (key password)|false",
		"app-env|container app envFrom|false", "regcred|image pull secret|false",
	}
	if len(got) != len(want) {
		t.Fatalf("uses = %+v", got)
	}
	for i, u := range got {
		if s := u.Secret + "|" + u.Use + "|" + map[bool]string{true: "true", false: "false"}[u.Optional]; s != want[i] {
			t.Errorf("use %d = %q, want %q", i, s, want[i])
		}
	}
}

func TestHeapSetting(t *testing.T) {
	for _, tc := range []struct {
		c       corev1.Container
		setting string
		mi      int64
		pct     float64
	}{
		{corev1.Container{Args: []string{"java", "-Xmx2g", "-jar", "app.jar"}}, "-Xmx2g (command)", 2048, 0},
		{corev1.Container{Env: []corev1.EnvVar{{Name: "JAVA_OPTS", Value: "-Dpassword=hunter2 -Xmx512m"}}}, "-Xmx512m (JAVA_OPTS)", 512, 0},
		{corev1.Container{Env: []corev1.EnvVar{{Name: "JAVA_TOOL_OPTIONS", Value: "-XX:MaxRAMPercentage=90.0"}}}, "-XX:MaxRAMPercentage=90.0 (JAVA_TOOL_OPTIONS)", 0, 90},
		{corev1.Container{Command: []string{"node", "--max-old-space-size=1536", "server.js"}}, "--max-old-space-size=1536 (command)", 1536, 0},
		{corev1.Container{Env: []corev1.EnvVar{{Name: "GOMEMLIMIT", Value: "900MiB"}}}, "GOMEMLIMIT=900MiB", 900, 0},
		{corev1.Container{Env: []corev1.EnvVar{{Name: "OTHER", Value: "-Xmx1g"}}}, "", 0, 0},
	} {
		s, mi, pct := heapSetting(tc.c)
		if s != tc.setting || mi != tc.mi || pct != tc.pct {
			t.Errorf("heapSetting(%+v) = %q, %d, %v; want %q, %d, %v", tc.c, s, mi, pct, tc.setting, tc.mi, tc.pct)
		}
	}
}
