package engine

import (
	"testing"

	"github.com/glnreddy421/klew/v2/internal/model"
)

func secretPod(name string, uses ...model.SecretUse) model.PodSummary {
	return model.PodSummary{Name: name, Namespace: "ns", Phase: "Pending", SecretUses: uses,
		Containers: []model.ContainerStatus{{Name: "app", State: "waiting", Reason: "ContainerCreating"}}}
}

func podEvent(pod, reason, msg string) model.EventRecord {
	return model.EventRecord{Type: "Warning", Reason: reason, Message: msg, InvolvedObject: model.ObjectRef{Kind: "Pod", Name: pod}}
}

func TestSecretMissingInitEnv(t *testing.T) {
	p := secretPod("migrate-1",
		model.SecretUse{Secret: "db-creds", Use: "init container wait-db env DB_PASSWORD (key password)"},
		model.SecretUse{Secret: "db-creds", Use: "container app env OPTIONAL_TOKEN (key token)", Optional: true})
	p.Containers = []model.ContainerStatus{{Name: "wait-db", Init: true, State: "waiting", Reason: "CreateContainerConfigError", Message: `secret "db-creds" not found`}}
	got := secretMissingFindings(model.EvidenceBundle{Namespace: "ns", Pods: []model.PodSummary{p}})
	if len(got) != 1 || got[0].State != "SecretMissing" || got[0].Severity != model.SeverityCritical {
		t.Fatalf("findings = %+v", got)
	}
	if !hasFact(got[0], "Secret db-creds does not exist; the pod needs it for init container wait-db env DB_PASSWORD (key password)") || hasFact(got[0], "OPTIONAL_TOKEN") {
		t.Errorf("facts = %q", got[0].Facts)
	}
	if !hasFact(got[0], "cert-manager Certificate, ExternalSecret, SealedSecret") {
		t.Errorf("no producer hint: %q", got[0].Facts)
	}
}

func TestSecretMissingVolumeWithProducer(t *testing.T) {
	cert := with(meta("Certificate", "web"), "spec.secretName", "web-tls")
	with(cert, "status.conditions", []any{cond("Ready", "False", "DoesNotExist", "Issuer letsencrypt not found")})
	b := model.EvidenceBundle{Namespace: "ns",
		Pods:      []model.PodSummary{secretPod("web-1", model.SecretUse{Secret: "web-tls", Use: "volume tls"})},
		Events:    []model.EventRecord{podEvent("web-1", "FailedMount", `MountVolume.SetUp failed for volume "tls" : secret "web-tls" not found`)},
		Resources: map[string][]map[string]any{"certificates": {cert}},
	}
	got := secretMissingFindings(b)
	if len(got) != 1 {
		t.Fatalf("findings = %+v", got)
	}
	for _, want := range []string{"needs it for volume tls", "whole pod waits", "Certificate web should create it, but is not Ready (DoesNotExist: Issuer letsencrypt not found)"} {
		if !hasFact(got[0], want) {
			t.Errorf("missing %q in %q", want, got[0].Facts)
		}
	}
	if hasFact(got[0], "check that object") {
		t.Errorf("generic hint given although the producer is known: %q", got[0].Facts)
	}
}

func TestImagePullSecretMissing(t *testing.T) {
	p := secretPod("api-1", model.SecretUse{Secret: "regcred", Use: "image pull secret"})
	p.Containers = []model.ContainerStatus{{Name: "app", State: "waiting", Reason: "ImagePullBackOff"}}
	b := model.EvidenceBundle{Namespace: "ns", Pods: []model.PodSummary{p},
		Events: []model.EventRecord{podEvent("api-1", "FailedToRetrieveImagePullSecret", "Unable to retrieve some image pull secrets (regcred); attempting to pull the image may not succeed.")}}
	got := secretMissingFindings(b)
	if len(got) != 1 || got[0].State != "ImagePullSecretMissing" || got[0].Severity != model.SeverityHigh || !hasFact(got[0], "needs it for image pull secret") {
		t.Fatalf("findings = %+v", got)
	}
}

func TestSecretMissingSkipsHealthyPods(t *testing.T) {
	p := secretPod("ok-1", model.SecretUse{Secret: "regcred", Use: "image pull secret"})
	p.Phase, p.Ready = "Running", true
	p.Containers = []model.ContainerStatus{{Name: "app", State: "running", Ready: true}}
	b := model.EvidenceBundle{Namespace: "ns", Pods: []model.PodSummary{p},
		Events: []model.EventRecord{podEvent("ok-1", "FailedToRetrieveImagePullSecret", "Unable to retrieve some image pull secrets (regcred); attempting to pull the image may not succeed.")}}
	if got := secretMissingFindings(b); len(got) != 0 {
		t.Fatalf("a running pod was flagged: %+v", got)
	}
}
