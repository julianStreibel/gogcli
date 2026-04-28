# Gmail recipient allowlist

Send-side guard: only allow Gmail send-path commands when every recipient
matches a configured allowlist. Complements `gmail_no_send` (block-all) and
`no_send_accounts` (block by sender).

## Surface

Mirrors the existing `gmail_no_send` triple (env / flag / config):

- env: `GOG_GMAIL_ALLOWED_RECIPIENTS=alice@example.com,@partner.com`
- flag: `--gmail-allowed-recipients=...`
- config (`config.json`):
  ```json5
  {
    gmail_allowed_recipients: ["alice@example.com", "@partner.com"],
  }
  ```

Allowlist entry forms:

- Full address: `alice@example.com` (case-insensitive, exact match on
  `addr-spec`)
- Domain prefix: `@example.com` (matches any address with that domain,
  case-insensitive)

Empty/unset = no enforcement (backwards compatible). Combines with
`gmail_no_send`: no-send wins (already runs first in `enforceGmailNoSend`).

## Enforced commands

All paths in `gmailSendCommandPaths` (`internal/cmd/gmail_no_send.go:11-18`):

- `gmail.send` / `send`
- `gmail.autoreply`
- `gmail.forward` / `gmail.fwd`
- `gmail.drafts.send`

`gmail.drafts.create` is **not** enforced — drafts don't auto-send, and the
agents-create-draft-for-human-review pattern is exactly what the workers fork
needs to keep working when sends are otherwise locked down.

## Implementation

### Config

`internal/config/config.go:14-23` — add field:

```go
GmailAllowedRecipients []string `json:"gmail_allowed_recipients,omitempty"`
```

`internal/config/keys.go` — add `KeyGmailAllowedRecipients` with CSV
serializer matching the existing `KeyGmailNoSend` pattern (lines 70-90), so
`gog config set gmail_allowed_recipients alice@x.com,@y.com` works.

New file `internal/config/allowed_recipients.go`:

```go
// IsRecipientAllowed checks one address against the configured allowlist.
// Returns true if the allowlist is empty (no enforcement) or addr matches.
func IsRecipientAllowed(addr string) (bool, error)

// allowedRecipientMatch is exported for testing — pure function, no IO.
func allowedRecipientMatch(addr string, allowlist []string) bool
```

Match rules (in `allowedRecipientMatch`):

- Lower-case both sides; trim spaces.
- Entry starts with `@` → suffix-match the address's `@domain` part.
- Otherwise → exact match on full address.

### Send-path enforcement

Add to `internal/cmd/gmail_no_send.go`:

```go
func checkRecipientsAllowed(to, cc, bcc []string) error
```

Walks all three slices, parses each via `net/mail.ParseAddressList` (already
used at `gmail_reply.go:198` and `backup_export_gmail.go:426`), checks each
extracted `addr.Address` against `config.IsRecipientAllowed`, returns the
first disallowed address as a `usagef` error: `"recipient not in allowlist: %s"`.

Call sites:

| File:line | Hook point |
|---|---|
| `internal/cmd/gmail_send.go:159` | After `bccRecipients := splitCSV(c.Bcc)`, before `buildSendBatches`. |
| `internal/cmd/gmail_forward.go:111` | After `bccRecipients :=` line, before `buildGmailMessage`. |
| `internal/cmd/gmail_autoreply.go:237` | After `recipients` resolved (line 227-237), before `sendGmailBatches`. CC/BCC nil here. |
| `internal/cmd/gmail_drafts.go:227` | `GmailDraftsSendCmd.Run`: after `requireGmailSendService`, fetch the draft via `svc.Users.Drafts.Get(...).Format("metadata").MetadataHeaders("To","Cc","Bcc")`, parse headers, then check. Only path that needs an extra API call. |

### Flag wiring

`internal/cmd/root.go`:

- Line 37 area — add:
  ```go
  GmailAllowedRecipients string `help:"Comma-separated list of allowed recipients; '@domain.com' allowed for domain wildcards" default:"${gmail_allowed_recipients}"`
  ```
- Line 318-326 vars — add:
  ```go
  "gmail_allowed_recipients": envOr("GOG_GMAIL_ALLOWED_RECIPIENTS", configCSV(cfg.GmailAllowedRecipients)),
  ```
  (or whatever helper matches the existing pattern — check `envOr`/`boolString` neighbors)

`enforceGmailNoSend` stays as-is (it runs before account-level / recipient
checks, so hard block still wins). Recipient check uses the resolved flag
when present, falling back to config — wire via a new `effectiveAllowedRecipients(flags *RootFlags) ([]string, error)` helper next to `checkRecipientsAllowed`, mirroring how `enforceGmailNoSend` consults flags first then `config.ReadConfig()`.

## Tests

New `internal/config/allowed_recipients_test.go`:

- empty list → all allowed
- exact match (case-insensitive)
- domain prefix `@example.com` matches `Alice <alice@EXAMPLE.com>`
- domain prefix does *not* match `alice@evil.com` or `alice@sub.example.com` (sub-domain wildcards out of scope for v1)
- malformed address → returns false (caller turns into error)

New `internal/cmd/gmail_no_send_recipients_test.go`:

- `checkRecipientsAllowed` happy path
- mix of allowed + disallowed → fails on first disallowed
- display-name addresses (`"Bob" <bob@x.com>`)
- `--gmail-allowed-recipients` flag overrides config

Update `internal/cmd/gmail_send_helpers_test.go` and existing autoreply/forward
tests as needed (most use empty allowlist so should be unaffected).

## Docs

- `README.md` — add row near `GOG_GMAIL_NO_SEND` in the env-var list and a `gmail_allowed_recipients` line in the config example.
- `docs/spec.md` — add bullet next to `gmail_no_send` and `no_send_accounts` send-guard entries.

## Out of scope (v1)

- Sub-domain wildcards (`@*.example.com`)
- Regex / glob patterns
- Per-account allowlists (use multiple `gog` configs if needed)
- Allowlisting display names
- A `gog config no-send-allow add/list/remove` subcommand (can copy the `no-send` UX later)

## Workers integration (mono follow-up — separate PR)

`services/workers/backend/internal/sandbox/e2b/template/e2b.Dockerfile:40-43`
currently pulls `steipete/gogcli` v0.12.0 release tarball. After the feature
ships in this fork, options:

1. **Build from source in the image** (preferred while feature is fork-only):
   ```dockerfile
   RUN go install github.com/julianStreibel/gogcli/cmd/gog@<sha-or-tag>
   ```
   Requires Go in the build stage; pin the commit.
2. **Publish releases under the fork** via `.goreleaser.yaml` (already present
   upstream) and switch the `curl` URL.

Then add `GOG_GMAIL_ALLOWED_RECIPIENTS` to the env map at
`services/workers/backend/internal/agent/worker.go:747-752` next to
`GOG_ENABLE_COMMANDS`, sourced from agent config.
