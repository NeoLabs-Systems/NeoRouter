# Adaptive routing V2

The existing Go router remains the baseline: hard policy filters, routing
groups and source tiers, quota/budget reservations, task classification,
decayed reliability, Thompson sampling, softmax selection and recovery.
Learning supplies estimates to the existing scorer; it must never override
privacy, explicit model selection, budget, capability or capacity constraints.

## First increment

Adaptive chat profiles estimate output length from bounded, recent successful
local chat usage. The estimate shrinks task and input-size groups towards a
broader average, honors the client's output cap, and is shared by candidates
so verbose models are not automatically treated as worse. Predicted completion
time combines measured TTFT and generation throughput. Paid token-priced
models use the forecast input/output mix rather than a fixed 3:1 ratio.
Existing scores remain the fallback on a cold start, missing measurements,
media, or profiles with adaptation disabled. Plan pricing and worst-case
budget reservations are unchanged. Privacy preference is applied after sibling
score normalization.

This is a first increment, not a claim that the router is already optimal.
Successful output length is a proxy for demand and may be biased by truncation,
routing selection and provider usage accounting. TTFT and throughput are
aggregate measurements, not size-conditional distributions yet. A client
output cap is an upper bound, not an expected length. The history is capped
and cached to bound reads; benchmark refresh costs under realistic traffic.

## Follow-up increments

### Decision and outcome telemetry

Persist local, versioned events linked by request and attempt ID, with short
retention and no prompt/response, credentials, or raw provider error text.

- Request: timestamp, task and classifier version, difficulty, input tokens
  and tokenizer source, output cap, tool/format/modalities, reasoning and
  streaming settings when available, profile and deadline.
- Decision: candidate identities (canonical model, provider, account scope),
  hard-filter reason, tier, features, scores, uncertainty, quota/capacity state,
  price version, cache affinity and chosen candidate. Record the actual pool
  and selection probability under the executed policy. Conditional softmax
  probabilities after Thompson sampling are not marginal propensities; log
  the randomization stages or adopt an explicit evaluable exploration policy.
- Attempt: lease time, queue time, upstream start, first token, completion or
  cancellation, input/output/cache tokens and usage provenance, typed error,
  retry/hedge role, measured monetary cost and quota use.
- Outcome: end-to-end success and latency, total cost including retries,
  objective validation and separately recorded delayed user/application
  feedback. HTTP success does not imply semantic quality. Censored hedge
  losers and user cancellations are not completed-latency observations.

Record all relevant candidates before selection, not just the winner. Keep
local metadata separate from opt-in aggregate sharing. Bound storage and
write asynchronously without silently dropping the sampling metadata needed
for evaluation. Preserve deletion/export and tenant isolation.

### Dynamic statistics and predictors

Maintain separate fast, medium and slow decayed statistics for latency,
throughput and failure classes. Use elapsed-time decay, not fixed sample
counts, and effective sample size for confidence. Compare short-term and
long-term residuals using change-point detection; increase adaptation speed
only on sustained changes. Track latency quantiles and deadline misses;
censor timed-out/hedged attempts rather than treating elapsed time as a
completed sample.

Estimate TTFT using input size, cache state, provider/account load and time;
estimate decoding throughput independently. Estimate output length by task,
input-size bucket, reasoning mode and model where sufficient data exists.
Use hierarchical shrinkage across canonical model, provider, account and
request context rather than a separate sparse model for every combination.
Separate model quality from provider reliability. Distinguish invalid requests,
quota pressure, upstream errors and correlated provider outages. Use metadata
priors for cold start, with decaying confidence. Prefer small online models
and quantile statistics; compare them to the existing EWMA baseline.

### Resource and retry optimization

Forecast offered demand (including requests that could not be served) separately
from successful consumption. Keep deterministic quota reservations and hard
reset windows. Use expected remaining capacity and time to reset to assign
a soft opportunity cost to metered allowance, considering scarce model
capabilities. Account for work remaining in live requests rather than only
their count. Estimate expected cache savings and retry/hedge cost, and
avoid retrying multiple correlated endpoints. Never treat forecasts as an
authorization to exceed an actual budget or quota.

### Controlled learning and evaluation

Keep user-selected profile preferences fixed. Tune bounded internal parameters
only with recorded policy versions and rollback. Use a contextual bandit with
safe exploration among policy-eligible, comparable candidates. Do not send
extra paid or private requests solely for learning without explicit permission.
Offline replay can compare predictions with observed outcomes but cannot
identify unobserved counterfactuals without sufficient exploration overlap.
Use time-ordered splits, shadow predictions, then randomized online tests.
Measure p50/p95/p99 TTFT and completion time, deadline miss rate, success,
cost per successful request, task quality, quota exhaustion, calibration and
routing overhead. Compare each increment with the current router and roll
back regressions. Consider more complex ML only when it demonstrably beats
these baselines under the same constraints.

References: [RouteLLM](https://github.com/lm-sys/RouteLLM),
[RouterBench](https://github.com/withmartian/routerbench),
[FrugalGPT](https://arxiv.org/abs/2305.05176),
[LiteLLM routing](https://docs.litellm.ai/docs/routing),
[SGLang](https://github.com/sgl-project/sglang).
