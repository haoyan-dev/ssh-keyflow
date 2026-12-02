Status: ready-for-agent
Blocked by: 02

# 04: fleet sync accepts http://

Spec criteria 3 and 6. In `internal/app/sync.go`, accept `http://` as
well as `https://`; keep the redirect limit and refuse an `https://` →
`http://` redirect. Tests: sync from a plain HTTP server (newer version,
tampered file), refused downgrade redirect, existing HTTPS tests
unchanged. `fleet publish-url set` stays `https://`-only.

## Comments
