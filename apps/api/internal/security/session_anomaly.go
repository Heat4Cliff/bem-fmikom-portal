package security

import (
	"crypto/sha256"
	"encoding/hex"
	"net/netip"
	"strings"
	"time"
)

func HashUserAgent(userAgent string) string {
	trimmed := strings.TrimSpace(userAgent)
	if trimmed == "" {
		return ""
	}
	digest := sha256.Sum256([]byte(trimmed))
	return hex.EncodeToString(digest[:])
}

// SameIPSubnet24 returns true when both IP strings are empty, or both parse as
// IPv4 within the same /24 subnet, or both parse as IPv6 within the same /64 subnet.
func SameIPSubnet24(ipA, ipB string) bool {
	a := strings.TrimSpace(ipA)
	b := strings.TrimSpace(ipB)
	if a == "" && b == "" {
		return true
	}
	if a == "" || b == "" {
		return false
	}
	addrA, errA := netip.ParseAddr(a)
	addrB, errB := netip.ParseAddr(b)
	if errA != nil || errB != nil {
		return a == b
	}
	addrA = addrA.Unmap()
	addrB = addrB.Unmap()
	if addrA.Is4() && addrB.Is4() {
		prefixA, errPA := addrA.Prefix(24)
		prefixB, errPB := addrB.Prefix(24)
		return errPA == nil && errPB == nil && prefixA == prefixB
	}
	if addrA.Is6() && addrB.Is6() {
		prefixA, errPA := addrA.Prefix(64)
		prefixB, errPB := addrB.Prefix(64)
		return errPA == nil && errPB == nil && prefixA == prefixB
	}
	return false
}

// SuspendDurationForLevel maps escalation levels 1, 2, 3 to 5, 15, 45 minutes.
func SuspendDurationForLevel(level int) time.Duration {
	switch level {
	case 1:
		return 5 * time.Minute
	case 2:
		return 15 * time.Minute
	case 3:
		return 45 * time.Minute
	default:
		return 45 * time.Minute
	}
}
