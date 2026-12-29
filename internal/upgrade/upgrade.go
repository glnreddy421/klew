// Package upgrade lists what would break, or get in the way, when a cluster
// moves to a newer Kubernetes minor version. It only gets and lists.
package upgrade

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"regexp"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"

	policyv1 "k8s.io/api/policy/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/glnreddy421/klew/v2/internal/kube"
)

// Level says how much an item matters to the upgrade.
type Level string

const (
	// Blocker: something stops working, or the upgrade is not supported.
	Blocker Level = "blocker"
	// Warning: it can hold the upgrade up, or breaks in a later version.
	Warning Level = "warning"
)

// maxObjects caps the objects named per item; Total has the full count.
const maxObjects = 20

// Item is one thing to deal with.
type Item struct {
	Check  string `json:"check"`
	Level  Level  `json:"level"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
	// Objects are up to 20 of the objects concerned, as Kind/namespace/name.
	Objects []string `json:"objects,omitempty"`
	Total   int      `json:"total,omitempty"`
}

// Report is the result for one cluster and target version.
type Report struct {
	Context string `json:"context"`
	Current string `json:"current"`
	Target  string `json:"target"`
	Items   []Item `json:"items"`
	// NotChecked says what could not be read, so it is not taken for fine.
	NotChecked []string `json:"not_checked,omitempty"`
	Notes      []string `json:"notes,omitempty"`
}

// Worst returns the most serious level in the report, or "".
func (r Report) Worst() Level {
	worst := Level("")
	for _, it := range r.Items {
		if it.Level == Blocker {
			return Blocker
		}
		worst = it.Level
	}
	return worst
}

type checker struct {
	c       *kube.Client
	metrics func(ctx context.Context) (io.ReadCloser, error)
	from    int
	to      int
	rep     Report
}

// Check compares the cluster with target, a minor version such as "1.38";
// empty means the next one.
func Check(ctx context.Context, c *kube.Client, target string) (Report, error) {
	k := &checker{c: c}
	k.metrics = func(ctx context.Context) (io.ReadCloser, error) {
		return c.Clientset.Discovery().RESTClient().Get().AbsPath("/metrics").Stream(ctx)
	}
	return k.run(ctx, target)
}

func (k *checker) run(ctx context.Context, target string) (Report, error) {
	v, err := k.c.Clientset.Discovery().ServerVersionWithContext(ctx)
	if err != nil {
		return Report{}, fmt.Errorf("read the cluster's version: %w", err)
	}
	from, ok := minorOf(v.GitVersion)
	if !ok {
		return Report{}, fmt.Errorf("cannot read the cluster's version %q", v.GitVersion)
	}
	k.from, k.to = from, from+1
	if target != "" {
		if k.to, ok = minorOf(target); !ok {
			return Report{}, fmt.Errorf("target version must look like 1.%d, not %q", from+1, target)
		}
		if k.to <= from {
			return Report{}, fmt.Errorf("the cluster already runs %s; name a newer minor version than 1.%d", v.GitVersion, from)
		}
	}
	k.rep = Report{Context: k.c.Context, Current: v.GitVersion, Target: fmt.Sprintf("1.%d", k.to), Items: []Item{}}

	k.requestedAPIs(ctx)
	k.writtenAPIs(ctx)
	k.kubelets(ctx)
	k.budgets(ctx)

	if k.to > k.from+1 {
		k.rep.Notes = append(k.rep.Notes, fmt.Sprintf("the control plane must be upgraded one minor version at a time, so this is %d upgrades", k.to-k.from))
	}
	if lib, ok := libraryMinor(); ok && k.to > lib {
		k.rep.Notes = append(k.rep.Notes, fmt.Sprintf("this version of Klew knows API removals as planned in Kubernetes 1.%d; later plans may differ", lib))
	}
	k.rep.Notes = append(k.rep.Notes,
		"calls to deprecated APIs come from the record of one API server since it last started; with several, the others may have seen more",
		"only the running cluster was checked: manifests in Git, Helm charts, custom resources and add-ons may need changes too, so read the release notes")
	sort.SliceStable(k.rep.Items, func(i, j int) bool {
		return k.rep.Items[i].Level == Blocker && k.rep.Items[j].Level != Blocker
	})
	return k.rep, nil
}

func (k *checker) notChecked(what string, err error) {
	k.rep.NotChecked = append(k.rep.NotChecked, fmt.Sprintf("%s: %v", what, err))
}

var minorRe = regexp.MustCompile(`^v?1\.(\d+)(?:[.+-].*)?$`)

func minorOf(v string) (int, bool) {
	m := minorRe.FindStringSubmatch(strings.TrimSpace(v))
	if m == nil {
		return 0, false
	}
	n, err := strconv.Atoi(m[1])
	return n, err == nil
}

// libraryMinor is the Kubernetes minor version of the API library Klew was
// built with (k8s.io/api v0.38.0 is 1.38).
func libraryMinor() (int, bool) {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return 0, false
	}
	for _, d := range info.Deps {
		if d.Path == "k8s.io/api" {
			return minorOf("1" + strings.TrimPrefix(d.Version, "v0"))
		}
	}
	return 0, false
}

// ---- API versions still called, from the API server's own record

const deprecatedMetric = "apiserver_requested_deprecated_apis{"

var metricLabelRe = regexp.MustCompile(`(\w+)="([^"]*)"`)

// requestedAPIs reads apiserver_requested_deprecated_apis, which the API
// server sets for every deprecated API version requested since it started.
func (k *checker) requestedAPIs(ctx context.Context) {
	const what = "deprecated APIs clients still call (the API server's /metrics)"
	body, err := k.metrics(ctx)
	if err != nil {
		k.notChecked(what, err)
		return
	}
	defer body.Close()
	sc := bufio.NewScanner(body)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	seen := map[string]bool{}
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, deprecatedMetric) || strings.HasSuffix(line, " 0") {
			continue
		}
		l := map[string]string{}
		for _, m := range metricLabelRe.FindAllStringSubmatch(line, -1) {
			l[m[1]] = m[2]
		}
		removed, ok := minorOf(l["removed_release"])
		if !ok || removed <= k.from {
			continue // deprecated without a removal version
		}
		api := l["resource"] + " in " + groupVersion(l["group"], l["version"])
		if seen[api] {
			continue
		}
		seen[api] = true
		it := Item{Check: "deprecated-api-calls", Level: Blocker, Title: fmt.Sprintf("Something still calls %s", api),
			Detail: fmt.Sprintf("1.%d stops serving it. A client has requested it since the API server last started; the API server's audit log names which one.", removed)}
		if removed > k.to {
			it.Level = Warning
			it.Detail = fmt.Sprintf("1.%d still serves it, but 1.%d does not. A client has requested it since the API server last started.", k.to, removed)
		}
		k.rep.Items = append(k.rep.Items, it)
	}
	if err := sc.Err(); err != nil {
		k.notChecked(what, err)
	}
}

func groupVersion(group, version string) string {
	if group == "" {
		return version
	}
	return group + "/" + version
}

// ---- nodes

// kubelets reports nodes too old for the new control plane, which supports
// kubelets up to three minor versions older (two before 1.25).
func (k *checker) kubelets(ctx context.Context) {
	l, err := k.c.Clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		k.notChecked("node versions", err)
		return
	}
	var old []string
	oldest := k.to
	for _, n := range l.Items {
		m, ok := minorOf(n.Status.NodeInfo.KubeletVersion)
		if !ok {
			continue
		}
		skew := 3
		if m < 25 {
			skew = 2
		}
		if k.to-m > skew {
			old = append(old, fmt.Sprintf("Node/%s (%s)", n.Name, n.Status.NodeInfo.KubeletVersion))
			oldest = min(oldest, m)
		}
	}
	if len(old) == 0 {
		return
	}
	k.add(Item{Check: "kubelet-version", Level: Blocker, Title: fmt.Sprintf("%s too old for a 1.%d control plane", count(len(old), "node is", "nodes are"), k.to),
		Detail: fmt.Sprintf("Kubernetes supports kubelets at most three minor versions behind the control plane, and the oldest here is 1.%d. Upgrade these nodes before the control plane.", oldest)}, old)
}

// ---- drains

// budgets reports PodDisruptionBudgets that allow no eviction, which make a
// node drain wait until they do.
func (k *checker) budgets(ctx context.Context) {
	l, err := k.c.Clientset.PolicyV1().PodDisruptionBudgets("").List(ctx, metav1.ListOptions{})
	if err != nil {
		k.notChecked("PodDisruptionBudgets", err)
		return
	}
	var never, now []string
	for _, p := range l.Items {
		if p.Status.ExpectedPods == 0 || p.Status.DisruptionsAllowed > 0 {
			continue
		}
		if p.Status.DesiredHealthy >= p.Status.ExpectedPods {
			never = append(never, budgetText(p))
		} else {
			now = append(now, budgetText(p))
		}
	}
	if len(never) > 0 {
		k.add(Item{Check: "disruption-budget", Level: Warning, Title: count(len(never), "PodDisruptionBudget never allows", "PodDisruptionBudgets never allow") + " an eviction",
			Detail: "They require every pod to stay up, so draining a node that runs one waits until it times out. Add a replica or relax the budget before upgrading nodes."}, never)
	}
	if len(now) > 0 {
		k.add(Item{Check: "disruption-budget", Level: Warning, Title: count(len(now), "PodDisruptionBudget allows", "PodDisruptionBudgets allow") + " no eviction right now",
			Detail: "Too few of their pods are healthy, so node drains wait until more are."}, now)
	}
}

func budgetText(p policyv1.PodDisruptionBudget) string {
	return fmt.Sprintf("PodDisruptionBudget/%s/%s (%d of %d healthy, needs %d)", p.Namespace, p.Name, p.Status.CurrentHealthy, p.Status.ExpectedPods, p.Status.DesiredHealthy)
}

func (k *checker) add(it Item, objects []string) {
	sort.Strings(objects)
	it.Total = len(objects)
	it.Objects = objects[:min(len(objects), maxObjects)]
	k.rep.Items = append(k.rep.Items, it)
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
