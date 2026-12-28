package engine

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/glnreddy421/klew/v2/internal/model"
)

var (
	// Kubelet: `secret "db-creds" not found`, in a container's
	// CreateContainerConfigError message or a Failed / FailedMount event.
	secretNotFoundRe = regexp.MustCompile(`secret "([^"]+)" not found`)
	// Kubelet: "Unable to retrieve some image pull secrets (regcred, other); ..."
	pullSecretRe = regexp.MustCompile(`Unable to retrieve some image pull secrets \(([^)]+)\)`)
)

// secretMissingFindings reports pods that cannot start because a Secret they
// need does not exist, and says exactly where the pod uses it. Klew never
// reads Secrets: the kubelet's own errors name the missing ones.
func secretMissingFindings(b model.EvidenceBundle) []model.Finding {
	events := eventsByPod(b)
	var out []model.Finding
	for _, p := range b.Pods {
		if p.DeleteBy != "" || !PodCountsAsUnready(p) {
			continue
		}
		missing, pullOnly := missingSecrets(p, events[p.Name])
		names := make([]string, 0, len(missing)+len(pullOnly))
		for s := range missing {
			names = append(names, s)
		}
		for s := range pullOnly {
			names = append(names, s)
		}
		sort.Strings(names)
		for _, s := range names {
			out = append(out, secretMissingFinding(b, p, s, pullOnly[s]))
		}
	}
	return out
}

// missingSecrets returns the Secrets the kubelet reported missing for p, and
// separately those it only failed to use as image pull secrets.
func missingSecrets(p model.PodSummary, events []model.EventRecord) (missing, pullOnly map[string]bool) {
	missing, pullOnly = map[string]bool{}, map[string]bool{}
	notFound := func(msg string) {
		for _, m := range secretNotFoundRe.FindAllStringSubmatch(msg, -1) {
			missing[m[1]] = true
		}
	}
	for _, c := range p.Containers {
		notFound(c.Message)
	}
	for _, e := range events {
		switch e.Reason {
		case "Failed", "FailedMount", "FailedCreatePodContainer":
			notFound(e.Message)
		case "FailedToRetrieveImagePullSecret":
			if m := pullSecretRe.FindStringSubmatch(e.Message); m != nil {
				for _, s := range strings.Split(m[1], ",") {
					if s = strings.TrimSpace(s); s != "" {
						pullOnly[s] = true
					}
				}
			}
		}
	}
	for s := range missing {
		delete(pullOnly, s)
	}
	return missing, pullOnly
}

func secretMissingFinding(b model.EvidenceBundle, p model.PodSummary, secret string, pullOnly bool) model.Finding {
	f := model.Finding{
		Object:   model.ObjectRef{Kind: "Pod", Name: p.Name, Namespace: p.Namespace},
		Severity: model.SeverityCritical, State: "SecretMissing",
	}
	var uses []string
	for _, u := range p.SecretUses {
		if u.Secret == secret && !u.Optional {
			uses = append(uses, u.Use)
		}
	}
	fact := fmt.Sprintf("Secret %s does not exist", secret)
	if len(uses) > 0 {
		fact += "; the pod needs it for " + listNames(uses, 4)
	}
	f.Facts = append(f.Facts, fact)
	if pullOnly {
		f.Severity, f.State = model.SeverityHigh, "ImagePullSecretMissing"
		f.Facts = append(f.Facts, "images from a private registry cannot be pulled without it")
	} else if strings.Contains(strings.Join(uses, " "), "volume ") {
		f.Facts = append(f.Facts, "a Secret volume is mounted before any container starts, so the whole pod waits for it")
	}
	f.Facts = append(f.Facts, secretProducerFacts(b, secret)...)
	return f
}

// secretProducerFacts names collected objects that should write the Secret
// (a cert-manager Certificate's spec.secretName, an ExternalSecret's
// spec.target.name, a SealedSecret of the same name) and their Ready state.
func secretProducerFacts(b model.EvidenceBundle, secret string) []string {
	var found []string
	for _, k := range sortedKeys(b.Resources) {
		for _, o := range b.Resources[k] {
			if nestedStr(o, "metadata", "namespace") != b.Namespace {
				continue
			}
			kind := nestedStr(o, "kind")
			writes := nestedStr(o, "spec", "secretName") == secret ||
				nestedStr(o, "spec", "target", "name") == secret ||
				(kind == "SealedSecret" && objName(o) == secret)
			if !writes || kind == "" {
				continue
			}
			fact := fmt.Sprintf("%s %s should create it", kind, objName(o))
			if status, reason, message, ok := statusCondition(o, "Ready"); ok && status != "True" {
				fact += ", but is not Ready"
				if msg := strings.TrimSpace(reason + ": " + message); msg != ":" {
					fact += " (" + strings.Trim(msg, ": ") + ")"
				}
			}
			// A user collector may list the same Certificates as the built-in one.
			found = appendUniqueString(found, fact)
		}
	}
	if len(found) == 0 {
		return []string{"create it, or if a controller makes it (cert-manager Certificate, ExternalSecret, SealedSecret), check that object"}
	}
	return found
}

func sortedKeys(m map[string][]map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
