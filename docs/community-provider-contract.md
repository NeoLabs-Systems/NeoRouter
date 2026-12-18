# Readiness checklist for a public community inference provider

The proposed external scheduler is **not** NeoRouter's existing peer-to-peer
sharing pool. No public endpoint, stable protocol version or verified privacy
policy is specified in issue #31. Do not list a made-up provider, report mock
capacity as live, or silently send traffic to a contributor's device.

## What to obtain from the scheduler

| Area | Evidence required before enablement |
| --- | --- |
| Identity / access | Maintained API spec, base URL, version, supported authentication and a non-privileged test tenant. Distinguish public discovery from credentials used to execute a request. |
| Discovery | Real example of a stable model ID, capabilities, and context limits; explain how a model appears unavailable and how removals are represented. |
| Capacity | Definition and units of active and available slots, scope (model, contributor, or tenant), freshness timestamp and expiry. “Unknown” is not zero or unlimited. |
| Requests | Supported chat format, streaming termination, cancellations and errors; a correlation ID that carries no prompt contents. |
| Queues / quota | Is a request accepted into a queue or rejected? Identify retryable 429/503 responses, retry hints and fair-share scope. Never retry an already accepted job solely because a queue is slow. |
| Privacy and price | State who can see prompts/outputs, retention and logging on both coordinator and worker, opt-in and withdrawal, billing and whether contributing affects priority. Unknown terms do not justify a high privacy score or a “free” badge. |

## Integration gate

1. Obtain redacted discovery, success, saturation, expiry and cancellation
   samples from the upstream project. No production prompt or API secret
   belongs in source control.
2. Use the existing [provider definition and adapter process](providers.md)
   when the actual protocol fits. Bind credentials to the configured account;
   do not issue provider calls from the dashboard or distribute keys to workers.
3. Before public opt-in, run a contract test against the scheduler's sandbox:
   discover a model, choose it in a routing group, send a harmless request,
   revoke access, then verify the same route no longer selects it.
4. Force a stale capacity response and one throttled request in the fixture.
   The UI must distinguish stale/unknown from exhausted; the router must
   respect upstream retry hints without replaying an accepted stream.
5. Verify an existing key and group that did not opt in send **no traffic**
   to the provider, including fallback. A strict privacy requirement must not
   silently loosen when access or capacity changes.

This checklist is a handoff, not an adapter or a promise of availability.
