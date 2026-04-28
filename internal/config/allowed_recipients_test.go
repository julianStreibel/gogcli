package config

import "testing"

func TestIsRecipientAllowed(t *testing.T) {
	cases := []struct {
		name      string
		allowlist []string
		addr      string
		want      bool
	}{
		{name: "empty allowlist allows everything", allowlist: nil, addr: "alice@example.com", want: true},
		{name: "exact match", allowlist: []string{"alice@example.com"}, addr: "alice@example.com", want: true},
		{name: "exact match is case-insensitive", allowlist: []string{"alice@EXAMPLE.com"}, addr: "ALICE@example.com", want: true},
		{name: "exact mismatch", allowlist: []string{"alice@example.com"}, addr: "bob@example.com", want: false},
		{name: "domain prefix matches", allowlist: []string{"@example.com"}, addr: "anyone@example.com", want: true},
		{name: "domain prefix is case-insensitive", allowlist: []string{"@Example.COM"}, addr: "Alice@example.com", want: true},
		{name: "domain prefix does not match other domain", allowlist: []string{"@example.com"}, addr: "alice@evil.com", want: false},
		{name: "domain prefix does not match subdomain", allowlist: []string{"@example.com"}, addr: "alice@sub.example.com", want: false},
		{name: "display-name address parses", allowlist: []string{"@example.com"}, addr: `"Alice" <alice@example.com>`, want: true},
		{name: "mixed list with one domain entry", allowlist: []string{"bob@other.com", "@example.com"}, addr: "alice@example.com", want: true},
		{name: "malformed address rejected", allowlist: []string{"@example.com"}, addr: "not-an-email", want: false},
		{name: "blank entries ignored", allowlist: []string{"", "  ", "@example.com"}, addr: "alice@example.com", want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := IsRecipientAllowed(tc.allowlist, tc.addr)
			if got != tc.want {
				t.Fatalf("IsRecipientAllowed(%v, %q) = %v, want %v", tc.allowlist, tc.addr, got, tc.want)
			}
		})
	}
}
