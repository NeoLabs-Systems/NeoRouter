# Setup assistant: useful help or dashboard clutter?

**Recommendation for beta:** keep the assistant available on demand, but do
not make it a required setup step. Evaluate the next change against the
provider → key → first request flow, not chat volume. This is a source review
and a study design, not feedback from real participants.

## What the UI already does

The host in `flutter_app/lib/main_assistant.dart` offers starters for connecting
a provider, creating a key, picking a model, and explaining a failed request.
It switches sessions when the signed-in person, active space, or language
changes. It loads a session when the host builds, even if nobody opens chat.
The existing forms remain the direct route, including for someone who knows
which fields to fill. The chat is most valuable when a user does **not** know
which step failed or what “provider” and “router key” mean.

## Test on a disposable install

Give each tester a fresh instance, a mock upstream and the goal “connect your
provider, restrict a key to free models, and get one successful reply.”
Counterbalance which version they see first; use different mock provider names
on the second pass to reduce learning effects. Compare the normal interface to
one with the optional assistant. Repeat with an intentionally expired mock
credential to distinguish onboarding from diagnosis.

Record completion without intervention, time to first reply, wrong turns,
whether they noticed the assistant, and whether it covered a control at a
narrow viewport. Ask which step they'd repeat without help. Use a stopwatch
and observer notes; never collect keys, chat transcripts or real prompts.
The failed-credential case should explain the problem rather than weaken
key rules. Cancel an offered change and verify nothing was applied.

## Decision rule

If beginners recover from failures more often without compromising normal
setup, retain contextual entry points near errors. If experienced testers
complete routine setup faster without the floating control or cannot reach a
form action on mobile, move the entry into Help or add a hide preference.
If both paths fail at the same form field, fix the label or validation first:
chat is not a substitute for an intelligible form. Until a study is run, do
not claim a measured improvement or remove a working setup path.
