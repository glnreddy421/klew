package kube

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	corev1 "k8s.io/api/core/v1"
)

// heapEnvVars hold runtime options that may cap the heap. Only their literal
// values are read, and only the matching flag is kept: these variables can
// also carry passwords in -D properties.
var heapEnvVars = map[string]bool{
	"JAVA_OPTS": true, "JAVA_TOOL_OPTIONS": true, "_JAVA_OPTIONS": true, "JDK_JAVA_OPTIONS": true,
	"NODE_OPTIONS": true, "GOMEMLIMIT": true,
}

var (
	xmxRe        = regexp.MustCompile(`(?:^|\s)(-Xmx(\d+)([kKmMgGtT]?))(?:\s|$)`)
	maxRAMPctRe  = regexp.MustCompile(`(?:^|\s)(-XX:MaxRAMPercentage=(\d+(?:\.\d+)?))(?:\s|$)`)
	maxOldRe     = regexp.MustCompile(`(?:^|\s)(--max-old-space-size=(\d+))(?:\s|$)`)
	goMemLimitRe = regexp.MustCompile(`^(\d+)(B|KiB|MiB|GiB|TiB)?$`)
)

// heapSetting finds a heap cap in the container's command, args and the
// literal values of runtime option variables. The command line wins over env.
func heapSetting(c corev1.Container) (setting string, mi int64, percent float64) {
	if s, mi, pct := heapFlag(strings.Join(append(append([]string{}, c.Command...), c.Args...), " ")); s != "" {
		return s + " (command)", mi, pct
	}
	for _, e := range c.Env {
		if !heapEnvVars[e.Name] || e.Value == "" {
			continue
		}
		if e.Name == "GOMEMLIMIT" {
			if m := goMemLimitRe.FindStringSubmatch(strings.TrimSpace(e.Value)); m != nil {
				n, _ := strconv.ParseInt(m[1], 10, 64)
				return "GOMEMLIMIT=" + strings.TrimSpace(e.Value), n * unitBytes(strings.TrimSuffix(m[2], "iB")) / (1 << 20), 0
			}
			continue
		}
		if s, mi, pct := heapFlag(e.Value); s != "" {
			return fmt.Sprintf("%s (%s)", s, e.Name), mi, pct
		}
	}
	return "", 0, 0
}

func heapFlag(s string) (string, int64, float64) {
	if m := xmxRe.FindStringSubmatch(s); m != nil {
		n, _ := strconv.ParseInt(m[2], 10, 64)
		return m[1], n * unitBytes(m[3]) / (1 << 20), 0
	}
	if m := maxOldRe.FindStringSubmatch(s); m != nil {
		n, _ := strconv.ParseInt(m[2], 10, 64)
		return m[1], n, 0
	}
	if m := maxRAMPctRe.FindStringSubmatch(s); m != nil {
		pct, _ := strconv.ParseFloat(m[2], 64)
		return m[1], 0, pct
	}
	return "", 0, 0
}

// unitBytes is the size of a JVM or Go memory unit suffix; none means bytes.
func unitBytes(u string) int64 {
	switch strings.ToUpper(u) {
	case "K":
		return 1 << 10
	case "M":
		return 1 << 20
	case "G":
		return 1 << 30
	case "T":
		return 1 << 40
	default:
		return 1
	}
}

// memoryVolumeMounts lists the container's mounts of memory-backed emptyDir
// volumes.
func memoryVolumeMounts(pod corev1.Pod, c corev1.Container) []string {
	tmpfs := map[string]string{} // volume name → size note
	for _, v := range pod.Spec.Volumes {
		if v.EmptyDir == nil || v.EmptyDir.Medium != corev1.StorageMediumMemory {
			continue
		}
		note := ""
		if q := v.EmptyDir.SizeLimit; q != nil && !q.IsZero() {
			note = ", sizeLimit " + q.String()
		}
		tmpfs[v.Name] = note
	}
	var out []string
	for _, m := range c.VolumeMounts {
		if note, ok := tmpfs[m.Name]; ok {
			out = append(out, fmt.Sprintf("%s (%s%s)", m.MountPath, m.Name, note))
		}
	}
	return out
}
