package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/alecthomas/kong"
	"google.golang.org/api/gmail/v1"

	"github.com/steipete/gogcli/internal/config"
)

var gmailSendCommandPaths = map[string]struct{}{
	"send":              {},
	"gmail.send":        {},
	"gmail.autoreply":   {},
	"gmail.forward":     {},
	"gmail.fwd":         {},
	"gmail.drafts.send": {},
}

func enforceGmailNoSend(kctx *kong.Context, flags *RootFlags) error {
	if !isGmailSendPath(commandPath(kctx.Command())) {
		return nil
	}
	if flags != nil && flags.GmailNoSend {
		return usage("Gmail sending is blocked by --gmail-no-send")
	}
	cfg, err := config.ReadConfig()
	if err != nil {
		return err
	}
	if cfg.GmailNoSend {
		return usage("Gmail sending is blocked by config gmail_no_send")
	}
	return nil
}

func checkAccountNoSend(account string) error {
	disabled, err := config.IsNoSendAccount(account)
	if err != nil {
		return err
	}
	if disabled {
		return usagef("Gmail sending is blocked for %s (config no-send)", strings.TrimSpace(account))
	}
	return nil
}

// checkRecipientsAllowed enforces the Gmail recipient allowlist from
// --gmail-allowed-recipients (CSV) or config gmail_allowed_recipients.
// The flag value, when non-empty, replaces the config list; otherwise the
// config list applies. An empty effective list disables the check.
func checkRecipientsAllowed(flags *RootFlags, to, cc, bcc []string) error {
	allowlist, err := effectiveAllowedRecipients(flags)
	if err != nil {
		return err
	}
	if disallowed := firstDisallowedRecipient(allowlist, to, cc, bcc); disallowed != "" {
		return usagef("recipient not in allowlist: %s", disallowed)
	}
	return nil
}

// firstDisallowedRecipient returns the first address across the given groups
// that is not permitted by allowlist. Returns "" if every address is allowed
// (including when allowlist is empty).
func firstDisallowedRecipient(allowlist []string, groups ...[]string) string {
	if len(allowlist) == 0 {
		return ""
	}
	for _, group := range groups {
		for _, addr := range group {
			if !config.IsRecipientAllowed(allowlist, addr) {
				return strings.TrimSpace(addr)
			}
		}
	}
	return ""
}

func effectiveAllowedRecipients(flags *RootFlags) ([]string, error) {
	if flags != nil {
		if list := splitCSV(flags.GmailAllowedRecipients); len(list) > 0 {
			return list, nil
		}
	}
	cfg, err := config.ReadConfig()
	if err != nil {
		return nil, err
	}
	return cfg.GmailAllowedRecipients, nil
}

// checkDraftRecipientsAllowed validates the draft's To/Cc/Bcc headers
// against the configured allowlist before sending. No-op when the
// allowlist is empty.
func checkDraftRecipientsAllowed(ctx context.Context, svc *gmail.Service, flags *RootFlags, draftID string) error {
	allowlist, err := effectiveAllowedRecipients(flags)
	if err != nil {
		return err
	}
	if len(allowlist) == 0 {
		return nil
	}
	draft, err := svc.Users.Drafts.Get("me", draftID).Format("metadata").Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("fetch draft for recipient check: %w", err)
	}
	if draft.Message == nil {
		return nil
	}
	to := parseAddressHeader(headerValue(draft.Message.Payload, "To"))
	cc := parseAddressHeader(headerValue(draft.Message.Payload, "Cc"))
	bcc := parseAddressHeader(headerValue(draft.Message.Payload, "Bcc"))
	if disallowed := firstDisallowedRecipient(allowlist, to, cc, bcc); disallowed != "" {
		return usagef("recipient not in allowlist: %s", disallowed)
	}
	return nil
}

func isGmailSendPath(path []string) bool {
	if len(path) == 0 {
		return false
	}
	_, ok := gmailSendCommandPaths[strings.Join(path, ".")]
	return ok
}
