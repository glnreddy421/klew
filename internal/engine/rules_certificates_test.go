package engine

import (
	"testing"
	"time"

	"github.com/glnreddy421/klew/v2/internal/kube"
	"github.com/glnreddy421/klew/v2/internal/model"
)

func TestCertificateExpiry(t *testing.T) {
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	in := func(d time.Duration) string { return now.Add(d).Format(time.RFC3339) }
	cert := func(set map[string]any) obj {
		c := meta("Certificate", "web")
		with(c, "metadata.creationTimestamp", in(-90*day))
		with(c, "spec.secretName", "web-tls")
		with(c, "spec.dnsNames", []any{"shop.example.com"})
		for k, v := range set {
			with(c, k, v)
		}
		return c
	}
	tests := []struct {
		name  string
		set   map[string]any
		state string
		sev   model.Severity
	}{
		{"valid", map[string]any{"status.notAfter": in(60 * day), "status.renewalTime": in(30 * day)}, "", ""},
		{"renewing now", map[string]any{"status.notAfter": in(30 * day), "status.renewalTime": in(-10 * time.Minute)}, "", ""},
		{"overdue", map[string]any{"status.notAfter": in(20 * day), "status.renewalTime": in(-10 * day)}, "CertificateRenewalOverdue", model.SeverityWarning},
		{"overdue and close", map[string]any{"status.notAfter": in(3 * day), "status.renewalTime": in(-27 * day)}, "CertificateRenewalOverdue", model.SeverityHigh},
		{"expired", map[string]any{"status.notAfter": in(-2 * day), "status.renewalTime": in(-32 * day)}, "CertificateExpired", model.SeverityCritical},
		{"no renewal time", map[string]any{"status.notAfter": in(5 * day)}, "CertificateExpiringSoon", model.SeverityWarning},
		{"short-lived", map[string]any{"status.notBefore": in(-2 * time.Hour), "status.notAfter": in(22 * time.Hour)}, "", ""},
		{"never issued", map[string]any{"status.conditions": []any{cond("Ready", "False", "DoesNotExist", "Issuer le not found")}}, "CertificateNotIssued", model.SeverityHigh},
		{"just created", map[string]any{"metadata.creationTimestamp": in(-time.Minute), "status.conditions": []any{cond("Ready", "False", "Issuing", "x")}}, "", ""},
	}
	for _, tt := range tests {
		b := model.EvidenceBundle{Namespace: "ns", CollectedAt: model.TimestampFrom(now),
			Resources: map[string][]map[string]any{kube.CertificatesCollector: {cert(tt.set)}}}
		got := findingsOf(b, "certificate-expiry")
		if tt.state == "" {
			if len(got) != 0 {
				t.Errorf("%s: findings = %+v", tt.name, got)
			}
			continue
		}
		if len(got) != 1 || got[0].State != tt.state || got[0].Severity != tt.sev || !hasFact(got[0], "shop.example.com") || !hasFact(got[0], "web-tls") {
			t.Errorf("%s: findings = %+v", tt.name, got)
		}
	}
}
