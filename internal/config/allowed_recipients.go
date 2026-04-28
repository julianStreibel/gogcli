package config

import (
	"net/mail"
	"strings"
)

// IsRecipientAllowed reports whether addr is permitted by allowlist.
// An empty allowlist disables the check (returns true).
//
// Entries are matched case-insensitively. Two forms are accepted:
//   - full address ("alice@example.com") matches that exact address
//   - "@example.com" matches any address with that domain
//
// addr may be a bare address or an RFC 5322 "Name <addr>" form.
func IsRecipientAllowed(allowlist []string, addr string) bool {
	if len(allowlist) == 0 {
		return true
	}
	parsed, err := mail.ParseAddress(strings.TrimSpace(addr))
	if err != nil {
		return false
	}
	target := strings.ToLower(parsed.Address)
	at := strings.LastIndex(target, "@")
	var targetDomain string
	if at >= 0 {
		targetDomain = target[at:]
	}
	for _, entry := range allowlist {
		entry = strings.ToLower(strings.TrimSpace(entry))
		if entry == "" {
			continue
		}
		if strings.HasPrefix(entry, "@") {
			if entry == targetDomain {
				return true
			}
			continue
		}
		if entry == target {
			return true
		}
	}
	return false
}
