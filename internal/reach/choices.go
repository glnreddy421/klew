package reach

import (
	"context"
	"slices"
	"sort"
	"sync"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"

	"github.com/glnreddy421/klew/v2/internal/kube"
)

// Choice is an object that can be picked as one end of a connection.
type Choice struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
	// Ports are the ports it serves (Service) or its containers declare.
	Ports []ChoicePort `json:"ports"`
}

// ChoicePort is one port of a Choice.
type ChoicePort struct {
	Port     int32  `json:"port"`
	Name     string `json:"name,omitempty"`
	Protocol string `json:"protocol"`
}

// Choices are the objects of a namespace a picker can offer.
type Choices struct {
	Items []Choice `json:"items"`
	// Unlisted are kinds that could not be listed, such as for lack of
	// permission, so a missing object is not taken for absent.
	Unlisted []string `json:"unlisted"`
}

// choicesOf turns listed objects into choices, leaving out those pick refuses.
func choicesOf[T any](items []T, pick func(T) (Choice, bool)) []Choice {
	var out []Choice
	for _, item := range items {
		if ch, ok := pick(item); ok {
			out = append(out, ch)
		}
	}
	return out
}

func serviceChoice(s corev1.Service) (Choice, bool) {
	ch := Choice{Kind: "Service", Name: s.Name}
	for _, p := range s.Spec.Ports {
		ch.Ports = append(ch.Ports, ChoicePort{Port: p.Port, Name: p.Name, Protocol: string(portProtocol(p.Protocol))})
	}
	return ch, true
}

const kindCronJob = "CronJob"

// ListChoices lists the Services, workloads and pods of namespace. Jobs of a
// listed CronJob are left out: the CronJob stands for them.
func ListChoices(ctx context.Context, c *kube.Client, namespace string) Choices {
	cs := c.Clientset
	opts := metav1.ListOptions{}
	startedBy := map[string]types.UID{} // Job → its CronJob; written only by the Job lister
	cronJobs := map[types.UID]bool{}    // written only by the CronJob lister
	listers := []struct {
		kind string
		list func() ([]Choice, error)
	}{
		{"Service", func() ([]Choice, error) {
			l, err := cs.CoreV1().Services(namespace).List(ctx, opts)
			if err != nil {
				return nil, err
			}
			return choicesOf(l.Items, serviceChoice), nil
		}},
		{"Deployment", func() ([]Choice, error) {
			l, err := cs.AppsV1().Deployments(namespace).List(ctx, opts)
			if err != nil {
				return nil, err
			}
			return choicesOf(l.Items, func(o appsv1.Deployment) (Choice, bool) {
				return workloadChoice("Deployment", o.Name, o.Spec.Template.Spec), true
			}), nil
		}},
		{"StatefulSet", func() ([]Choice, error) {
			l, err := cs.AppsV1().StatefulSets(namespace).List(ctx, opts)
			if err != nil {
				return nil, err
			}
			return choicesOf(l.Items, func(o appsv1.StatefulSet) (Choice, bool) {
				return workloadChoice("StatefulSet", o.Name, o.Spec.Template.Spec), true
			}), nil
		}},
		{"DaemonSet", func() ([]Choice, error) {
			l, err := cs.AppsV1().DaemonSets(namespace).List(ctx, opts)
			if err != nil {
				return nil, err
			}
			return choicesOf(l.Items, func(o appsv1.DaemonSet) (Choice, bool) {
				return workloadChoice("DaemonSet", o.Name, o.Spec.Template.Spec), true
			}), nil
		}},
		{kindCronJob, func() ([]Choice, error) {
			l, err := cs.BatchV1().CronJobs(namespace).List(ctx, opts)
			if err != nil {
				return nil, err
			}
			return choicesOf(l.Items, func(o batchv1.CronJob) (Choice, bool) {
				cronJobs[o.UID] = true
				return workloadChoice(kindCronJob, o.Name, o.Spec.JobTemplate.Spec.Template.Spec), true
			}), nil
		}},
		{"Job", func() ([]Choice, error) {
			l, err := cs.BatchV1().Jobs(namespace).List(ctx, opts)
			if err != nil {
				return nil, err
			}
			return choicesOf(l.Items, func(o batchv1.Job) (Choice, bool) {
				if uid, ok := cronJobOf(o); ok {
					startedBy[o.Name] = uid
				}
				return workloadChoice("Job", o.Name, o.Spec.Template.Spec), true
			}), nil
		}},
		{"Pod", func() ([]Choice, error) {
			l, err := cs.CoreV1().Pods(namespace).List(ctx, opts)
			if err != nil {
				return nil, err
			}
			return choicesOf(l.Items, func(o corev1.Pod) (Choice, bool) {
				running := o.Status.Phase != corev1.PodSucceeded && o.Status.Phase != corev1.PodFailed
				return workloadChoice("Pod", o.Name, o.Spec), running
			}), nil
		}},
	}

	found := make([][]Choice, len(listers))
	errs := make([]error, len(listers))
	var wg sync.WaitGroup
	for i, l := range listers {
		wg.Go(func() { found[i], errs[i] = l.list() })
	}
	wg.Wait()

	res := Choices{Items: []Choice{}, Unlisted: []string{}}
	for i, l := range listers {
		if errs[i] != nil {
			res.Unlisted = append(res.Unlisted, l.kind)
			continue
		}
		if l.kind == "Job" {
			found[i] = slices.DeleteFunc(found[i], func(ch Choice) bool {
				uid, ok := startedBy[ch.Name]
				return ok && cronJobs[uid]
			})
		}
		sort.Slice(found[i], func(a, b int) bool { return found[i][a].Name < found[i][b].Name })
		res.Items = append(res.Items, found[i]...)
	}
	return res
}

func workloadChoice(kind, name string, spec corev1.PodSpec) Choice {
	ch := Choice{Kind: kind, Name: name}
	for _, p := range specPorts(spec) {
		ch.Ports = append(ch.Ports, ChoicePort{Port: p.ContainerPort, Name: p.Name, Protocol: string(portProtocol(p.Protocol))})
	}
	return ch
}

// cronJobOf identifies the CronJob that started j, if one did. A CronJob
// created again under the same name is another one.
func cronJobOf(j batchv1.Job) (types.UID, bool) {
	for _, o := range j.OwnerReferences {
		if o.Kind == kindCronJob {
			return o.UID, true
		}
	}
	return "", false
}
