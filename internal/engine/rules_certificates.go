package engine

import (
	"fmt"
	"strings"
	"time"

	"github.com/glnreddy421/klew/v2/internal/kube"
	"github.com/glnreddy421/klew/v2/internal/model"
)

const (
	// certExpirySoon is how close to expiry a certificate with no renewal
	// time is reported.
	certExpirySoon = 7 * 24 * time.Hour
	// certRenewalGrace is how long cert-manager gets to finish a renewal, or
	// a first issuance, before it counts as stuck.
	certRenewalGrace = time.Hour
)

// certificateFindings reports cert-manager Certificates that have expired,
// whose renewal is overdue, or that were never issued. Klew never reads the
// TLS Secret itself: cert-manager publishes the dates in the Certificate.
func certificateFindings(b model.EvidenceBundle) []model.Finding {
	now := bundleNow(b)
	var out []model.Finding
	for _, c := range b.Resources[kube.CertificatesCollector] {
		if nestedStr(c, "metadata", "deletionTimestamp") != "" {
			continue
		}
		if f, ok := certificateFinding(c, now); ok {
			out = append(out, f)
		}
	}
	return out
}

func certificateFinding(c map[string]any, now time.Time) (model.Finding, bool) {
	at := func(path ...string) time.Time { return model.Timestamp(nestedStr(c, path...)).Time() }
	expires, renew := at("status", "notAfter"), at("status", "renewalTime")
	f := model.Finding{Object: objRef(c, "Certificate")}
	secret := nestedStr(c, "spec", "secretName")

	switch {
	case expires.IsZero():
		ready, _, _, known := statusCondition(c, "Ready")
		created := at("metadata", "creationTimestamp")
		if !known || ready == "True" || created.IsZero() || now.Sub(created) < certRenewalGrace {
			return f, false
		}
		f.Severity, f.State = model.SeverityHigh, "CertificateNotIssued"
		f.Facts = append(f.Facts, fmt.Sprintf("certificate %s was created %s ago and has never been issued", objName(c), ago(now.Sub(created))))
	case !now.Before(expires):
		f.Severity, f.State = model.SeverityCritical, "CertificateExpired"
		f.Facts = append(f.Facts, fmt.Sprintf("certificate %s expired %s ago (%s)", objName(c), ago(now.Sub(expires)), expires.UTC().Format(time.RFC3339)))
	case !renew.IsZero():
		late := now.Sub(renew)
		if late < certRenewalGrace {
			return f, false
		}
		left := expires.Sub(now)
		f.Severity, f.State = model.SeverityWarning, "CertificateRenewalOverdue"
		if left < certExpirySoon {
			f.Severity = model.SeverityHigh
		}
		f.Facts = append(f.Facts, fmt.Sprintf("certificate %s expires in %s and should have renewed %s ago", objName(c), ago(left), ago(late)))
	default:
		// No renewal time: warn a week ahead, or in the last third of a
		// certificate too short-lived for that.
		window := certExpirySoon
		if start := at("status", "notBefore"); !start.IsZero() {
			window = min(window, expires.Sub(start)/3)
		}
		if expires.Sub(now) > window {
			return f, false
		}
		f.Severity, f.State = model.SeverityWarning, "CertificateExpiringSoon"
		f.Facts = append(f.Facts, fmt.Sprintf("certificate %s expires in %s and has no renewal time", objName(c), ago(expires.Sub(now))))
	}

	if hosts := stringList(nested(c, "spec", "dnsNames")); len(hosts) > 0 {
		f.Facts = append(f.Facts, "it covers "+listNames(hosts, 4))
	}
	if secret != "" {
		f.Facts = append(f.Facts, fmt.Sprintf("it is stored in Secret %s; whatever serves that Secret serves this certificate", secret))
	}
	for _, t := range []string{"Issuing", "Ready"} {
		status, reason, message, ok := statusCondition(c, t)
		if ok && message != "" && (t == "Issuing" || status != "True") {
			f.Facts = append(f.Facts, fmt.Sprintf("cert-manager: %s", strings.TrimPrefix(reason+": "+message, ": ")))
			break
		}
	}
	if issuer := nestedStr(c, "spec", "issuerRef", "name"); issuer != "" {
		kind := nestedStr(c, "spec", "issuerRef", "kind")
		if kind == "" {
			kind = "Issuer"
		}
		f.Facts = append(f.Facts, fmt.Sprintf("issued by %s %s; its CertificateRequest and Order say why issuing fails", kind, issuer))
	}
	return f, true
}
