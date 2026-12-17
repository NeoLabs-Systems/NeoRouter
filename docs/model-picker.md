# Compact model selection

The short list is a **presentation**, never a routing rule. It shows the
auto aliases and named routing groups available in that picker, your pinned
canonical models, and up to six available non-peer defaults. The default
representatives prefer free, then included-plan models, and stable exact IDs.
A new user is not presented with every pooled copy of every model. An
unavailable pin appears only if the underlying catalog still lists it.

Choose **Show full catalog** to browse the long tail, including eligible pool
models; star one to keep it on the short list. Preferences follow the signed-in
user and are saved on the server. Lists display one exact, eligible provider
model per canonical ID; the star targets the canonical model rather than a
specific account. In an exact-ID policy editor all original choices remain
available: showing a representative there would change the saved policy.

API clients should keep using `GET /v1/models` for full discovery, including
capabilities. Interactive consumers can request `?view=picker` to apply the
key owner's preferences or `?view=picker-all` to explore deduplicated eligible
models without changing the saved preference. Neither switch changes model
lookup, peer sync, key restrictions, or whether a request for an exact ID can
be routed. The dashboard listing accepts the same view flags under
`/api/v1/models` and applies the current space's catalog boundaries.
