package security

import (
	"testing"
	"time"
)

func TestHashUserAgent(t *testing.T) {
	if got := HashUserAgent("   "); got != "" {
		t.Fatalf("expected empty hash for blank user agent, got %q", got)
	}
	h1 := HashUserAgent("Mozilla/5.0 TestBrowser/1.0")
	h2 := HashUserAgent("  Mozilla/5.0 TestBrowser/1.0  ")
	h3 := HashUserAgent("OtherBrowser/2.0")
	if len(h1) != 64 {
		t.Fatalf("expected 64-char sha256 hex digest, got length %d", len(h1))
	}
	if h1 != h2 {
		t.Fatalf("expected trimmed user agents to match")
	}
	if h1 == h3 {
		t.Fatalf("expected different user agents to produce different hashes")
	}
}

func TestSameIPSubnet24(t *testing.T) {
	cases := []struct {
		name string
		a, b string
		want bool
	}{
		{"both empty", "", "", true},
		{"one empty", "192.168.1.10", "", false},
		{"same ipv4 /24", "192.168.1.10", "192.168.1.250", true},
		{"diff ipv4 /24", "192.168.1.10", "192.168.2.10", false},
		{"same ipv6 /64", "2001:db8:abcd:0012::1", "2001:db8:abcd:0012::ffff", true},
		{"diff ipv6 /64", "2001:db8:abcd:0012::1", "2001:db8:abcd:0013::1", false},
		{"ipv4 vs ipv6", "192.168.1.10", "2001:db8::1", false},
		{"invalid equal", "invalid-ip", "invalid-ip", true},
		{"invalid diff", "invalid-a", "invalid-b", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := SameIPSubnet24(tc.a, tc.b); got != tc.want {
				t.Fatalf("SameIPSubnet24(%q, %q) = %v, want %v", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestSuspendDurationForLevel(t *testing.T) {
	if got := SuspendDurationForLevel(1); got != 5*time.Minute {
		t.Fatalf("level 1 = %v, want 5m", got)
	}
	if got := SuspendDurationForLevel(2); got != 15*time.Minute {
		t.Fatalf("level 2 = %v, want 15m", got)
	}
	if got := SuspendDurationForLevel(3); got != 45*time.Minute {
		t.Fatalf("level 3 = %v, want 45m", got)
	}
	if got := SuspendDurationForLevel(99); got != 45*time.Minute {
		t.Fatalf("default = %v, want 45m", got)
	}
}

func TestIssueAccessUntilWithSessionAndParseClaims(t *testing.T) {
	svc := NewTokenService([]byte("test-secret-key-for-session-claims-123456"), "bem-fmikom-api", 15*time.Minute)
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	deadline := now.Add(time.Hour)
	familyID := "0123456789abcdef0123456789abcdef"

	raw, expiresAt, err := svc.IssueAccessUntilWithSession(42, familyID, now, deadline)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	if !expiresAt.Equal(now.Add(15 * time.Minute)) {
		t.Fatalf("unexpected expiresAt: %v", expiresAt)
	}

	userID, claims, err := svc.ParseAccessClaims(raw, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("parse claims: %v", err)
	}
	if userID != 42 {
		t.Fatalf("userID = %d, want 42", userID)
	}
	if claims.SessionFamilyID != familyID {
		t.Fatalf("SessionFamilyID = %q, want %q", claims.SessionFamilyID, familyID)
	}
}
