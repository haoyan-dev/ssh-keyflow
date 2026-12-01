Status: ready-for-agent
Blocked by: 02

# 03: Fetch before sign and fleet sync on admin nodes

Spec criteria 2, 4 and 5. Every signing command fetches the published
export first when `publish_url` is set, accepts a newer chained version,
and plans on top of it; `--offline` skips the fetch. `fleet sync` accepts
newer versions on admin nodes. Tests with an `httptest` TLS server and two
admin states.

## Comments
