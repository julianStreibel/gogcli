package cmd

import "testing"

func TestFirstDisallowedRecipient(t *testing.T) {
	cases := []struct {
		name      string
		allowlist []string
		groups    [][]string
		want      string
	}{
		{
			name:      "empty allowlist allows everything",
			allowlist: nil,
			groups:    [][]string{{"alice@example.com", "bob@evil.com"}},
			want:      "",
		},
		{
			name:      "all allowed by exact match",
			allowlist: []string{"alice@example.com", "bob@example.com"},
			groups:    [][]string{{"alice@example.com"}, {"bob@example.com"}, nil},
			want:      "",
		},
		{
			name:      "all allowed by domain",
			allowlist: []string{"@example.com"},
			groups:    [][]string{{"alice@example.com"}, {"bob@example.com"}, {"carol@example.com"}},
			want:      "",
		},
		{
			name:      "first disallowed in to",
			allowlist: []string{"@example.com"},
			groups:    [][]string{{"alice@example.com", "evil@bad.com"}, {"bob@example.com"}},
			want:      "evil@bad.com",
		},
		{
			name:      "first disallowed in cc",
			allowlist: []string{"@example.com"},
			groups:    [][]string{{"alice@example.com"}, {"evil@bad.com"}, nil},
			want:      "evil@bad.com",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := firstDisallowedRecipient(tc.allowlist, tc.groups...)
			if got != tc.want {
				t.Fatalf("firstDisallowedRecipient = %q, want %q", got, tc.want)
			}
		})
	}
}
