# NeoRouter help

Each "## " section is one answer for search_help. Keep sections short and true
to the code.

## What NeoRouter is
NeoRouter is a self-hosted router for AI models. You connect providers (free tiers, prepaid plans, pay-per-use APIs, local models), create router keys (nrt_…), and point any OpenAI- or Anthropic-compatible app at one address. For each request NeoRouter picks a model, falls back to another when one fails, and learns which models work best.
Only request metadata is logged (model, timing, tokens, cost), never prompts or answers.

## Getting started
1. Providers: add a key from Groq, Google Gemini, OpenRouter or another provider. NeoRouter checks it and imports its models.
2. API keys: create a router key for your app, optionally limited to free models or a budget.
3. In your app, set the base URL to your NeoRouter address plus /v1 (e.g. http://localhost:4600/v1), the API key to the nrt_… key, and the model to "auto".
Settings → Connect your apps gives exact steps for many apps and checks that the key works.

## Base URL and address
The OpenAI-compatible base URL is <your NeoRouter>/v1, by default http://localhost:4600/v1 (port 4600). The web app is at /app.
Anthropic SDKs take the address without /v1 (they add it themselves).
Apps on other devices or in the cloud cannot reach localhost: set NEOROUTER_HOST=0.0.0.0 or open network access in Settings → Connect your apps, and for internet services put NeoRouter behind a domain (reverse proxy or tunnel) and set NEOROUTER_PUBLIC_URL.

## Use with the OpenAI SDK
Python: OpenAI(base_url="http://localhost:4600/v1", api_key="nrt_…"), then client.chat.completions.create(model="auto", messages=[...]).
JavaScript: new OpenAI({ baseURL: "http://localhost:4600/v1", apiKey: "nrt_…" }).
Stream when you can ("stream": true): text appears sooner and long answers do not hit client timeouts.

## Use with the Anthropic SDK and Claude Code
Anthropic SDK: Anthropic(base_url="http://localhost:4600", api_key="nrt_…") – without /v1, the SDK appends it. Model "auto" works.
Claude Code: export ANTHROPIC_BASE_URL=<your NeoRouter address> and ANTHROPIC_AUTH_TOKEN=nrt_…, optionally ANTHROPIC_MODEL=auto, then run claude.

## Use with Cursor
Cursor calls models from its own servers, so NeoRouter needs an address reachable from the internet (a domain via reverse proxy or tunnel, with NEOROUTER_PUBLIC_URL set); localhost does not work.
In Cursor Settings → Models: turn on "OpenAI API Key" and paste the router key, turn on "Override OpenAI Base URL" and paste <address>/v1, then add a custom model named "auto" and turn it on.

## Use with coding agents (Cline, Roo Code, Continue, Aider)
Cline / Roo Code: set API Provider to "OpenAI Compatible", Base URL <address>/v1, API key nrt_…, Model ID auto.
Continue (config.yaml): a model with provider: openai, model: auto, apiBase: <address>/v1, apiKey: nrt_….
Aider: export OPENAI_API_BASE=<address>/v1 and OPENAI_API_KEY=nrt_…, then aider --model openai/auto.

## Use with chat apps and automation (Open WebUI, LibreChat, n8n)
Open WebUI: Admin Panel → Settings → Connections → add an OpenAI API connection with <address>/v1 and the key. "auto" lets NeoRouter choose.
LibreChat: add a custom endpoint in librechat.yaml (baseURL <address>/v1, apiKey, models default ["auto"], fetch: true), then restart.
n8n: create an "OpenAI" credential with the key and base URL, and type "auto" as the model in OpenAI nodes.
When an app runs in Docker on the same machine, it cannot use localhost; Settings → Connect your apps shows the right address.

## Connect your apps wizard
Settings → Connect your apps: pick your app and where it runs (this computer, a container, another device in your network, or the internet). NeoRouter shows exactly what to paste, can create a dedicated key for the app, and checks live that the key is being used.
Giving each app its own key lets you see its usage and switch it off on its own.

## Model names (auto, auto:style, exact models)
- auto: NeoRouter picks, using the key's routing style (default balanced).
- auto:fast, auto:smart, auto:balanced, or auto:<your style>: pick with that style. Old names still work: reliable and cheap mean balanced, best means smart.
- auto-free, auto-plan, auto-paid: only free models, only models your plans cover, or only paid ones; combine with a style, e.g. auto-free:fast.
- pool:<group>: route inside a routing group.
- provider-slug/model-id: that exact model first; the same model on your other connections is the fallback.
- model-id alone: any connected provider that serves it.
GET /v1/models lists exactly what a key may use.

## auto:smart, auto:fast and auto:balanced
These are the built-in routing styles:
- balanced (default): a mix of quality, speed, reliability and cost.
- fast ("Fastest"): the shortest wait for an answer, from models that rarely fail.
- smart ("Smartest"): weighs intelligence most; for hard tasks.
In every style, of two models with similar quality the cheaper one is used. Long, code-heavy or tool requests lean towards smarter models (adaptive).

## How auto picks a model
For each request NeoRouter estimates size and needs (tools, vision, JSON) and the kind of task. It drops models that are off, not allowed for the key, too small, missing a feature, cooling down or out of quota. The rest are scored on intelligence (benchmarks), measured speed, measured reliability and cost, weighted by the style. It draws among the top few so bursts spread out, and learns from every outcome.

## Fallback and retries
If a provider fails, times out, rate-limits or returns unusable output (including broken tool-call JSON), NeoRouter tries the next candidate automatically. Streams are only committed once real output arrives, so a failed attempt never shows in your stream.
The header X-NeoRouter-Trail lists every model tried; more than one means a fallback happened. Rate limits and errors earn cooldowns, and a failing connection rests for a while.

## Custom routing styles
Services → Models → Smart routing: create your own style and set how much quality, speed, reliability and cost count, which kinds of models to prefer (free, plan, paid, with "if needed" kinds only stepping in when preferred ones cannot answer), and limits such as minimum intelligence, maximum output price, maximum time to first token, and included or excluded providers and models.
Use a style by asking for auto:<style name> or by choosing it as a key's routing style.

## Routing preview
Smart routing has a preview: enter a sample prompt and see which models a style would choose right now. Nothing is sent to a provider.

## Routing groups
A routing group (Services → Models → Routing groups) is a named set of connections and/or model patterns (e.g. groq/*) that requests are routed within. A group can set a routing style, a minimum intelligence, a fallback group, a preferred connection ("Use first"), a separate group for subagent requests, whether per-use charges are allowed, and whether other connections may be tried as a last resort.
Use a group with the model name pool:<name>, the header X-NeoRouter-Group: <name>, or as a key's default routing group. Names use lowercase letters, digits, - and _ and cannot be changed later.
Routing groups are different from pools (sharing with other people).

## Routing group options
- Use first (preferred connection): try this connection first; switch when it cannot take the request. "Always try" gives it the first attempt even while it is cooling down.
- Fallback group: used when every model in the group is busy or failing.
- Try other connections as a last resort: lets NeoRouter go outside the group when it has run out of options; key permissions and spending limits still apply.
- Allow per-use charges: includes connections that bill after an allowance runs out.
- Subagent requests: same group, or another group for your app's helper requests. Apps send child requests with X-NeoRouter-Workload: subagent and the same pool:<name> model.

## Combining two subscriptions
Create a routing group with both plan connections, pick one under "Use first", and give your key that group (or use model pool:<name>). NeoRouter uses the preferred plan and switches to the other when it is busy or at its limit.

## Spreading limits evenly (smoothing)
Settings → Usage can spread free and plan allowances evenly until they reset, based on observed balances, reset times and your learned demand by hour. When everything needs to save allowance, requests wait or get a retry time.
It can only be turned on after enough history: about 7 days, 5 active days, 100 requests and known limits for half of the usage. High-priority keys are never held back; paid models are not affected.

## Router keys (API keys)
Router keys (nrt_…) let apps use NeoRouter. Each key has its own rules: which kinds of models it may use, a spending limit, rate limits, allowed models, routing style or group, minimum privacy score, pool access, mail access and an expiry date. Requests outside these rules are refused or routed around; a request cannot widen them.
The secret is shown only once when the key is created. Keys are listed on the API keys page with spend and last use.

## Free, plan and paid models on a key
A key can allow any mix of:
- Free models: never cost anything.
- Prepaid plans: the allowance of subscriptions you already pay for (e.g. ChatGPT, Ollama Cloud). These cost nothing extra and do not count against budgets.
- Paid models: billed per use by the provider, within the key's spending limit.
A key with only free (and plan) models never touches a paid model. auto-free, auto-plan and auto-paid narrow one request further.

## Budget per key (spending limit)
A key can have a USD budget that resets daily, monthly or never (total). Only paid usage counts; free and plan models do not. When the budget is used up, the key keeps working on free (and plan) models it allows; a key that may only use paid models gets 402 BUDGET_EXHAUSTED until the period resets.
Daily and monthly budgets are paced: if spending runs ahead, NeoRouter favours cheaper models; well under pace, better models win. The X-NeoRouter-Budget-Pace header says ahead, on_track, tight or over.

## Token limit per key
A key can cap tokens on free and plan models per day, month or in total. Once reached, the key gets 429 TOKEN_LIMIT_REACHED until the period resets. Useful to stop one app from using up shared free allowances.

## Rate limits per key (requests per minute, parallel requests)
- Requests per minute: over it, 429 KEY_RATE_LIMITED with Retry-After.
- Parallel requests (concurrency): how many may run at once, streams included; over it, 429 KEY_CONCURRENCY_LIMITED.
GET /v1/limits tells a client how many requests it may send now and at once.

## Key priority
Each key is low, normal (default) or high. Priority only matters when capacity is short: when requests must wait for a model, higher-priority keys are served first. It never changes which models a key may use. High-priority keys are also never held back when limits are spread evenly (smoothing).

## Allowed models on a key
A key can be limited to a list of model ids or patterns (e.g. groq/*, *llama*). Entries can also name routes such as pool:* or pool:<group> to allow routing groups. An empty list allows everything the key's other rules allow. Requests for other models get 403 MODEL_NOT_ALLOWED.
Kinds of models: a key can also be limited to kinds such as chat, embeddings, images or speech (e.g. only speech for a voice app).

## Maximum price per million tokens
A key can exclude paid models whose output price is above a set USD amount per million tokens; paid models with an unknown price are excluded too. Free and plan models are unaffected.

## Routing style and group on a key
A key has a default routing style (balanced, fast, smart or your own) used when an app asks for "auto". It can also have a default routing group, used for automatic routing; explicitly named models keep their normal behaviour.

## Key expiry
A key can expire after 7, 30 or 90 days or at a chosen date and time. After that, new requests get 401. An expired key can be renewed by setting a new date or no expiry; its secret stays the same. Revoking is permanent and cannot be undone by renewing.

## Revoke vs delete a key
Revoke: the key stops working at once but stays listed with its history. It cannot be reactivated.
Delete: the key and its settings are removed.
Either way, apps using it stop working; create a new key for them.

## The assistant's own key
The in-app assistant runs on its own key, "NeoRouter assistant", created automatically. By default it may use free and plan models only, so it never spends money unless you allow paid models on it. You can change its settings, but not revoke, delete or give it an expiry date.

## Providers and connections
Connections page: add a provider by pasting its API key. NeoRouter checks the key, stores it encrypted, imports all models and keeps them in sync. You can connect the same provider several times (e.g. two Groq keys); requests are spread by allowance left and learned limits.
Some providers connect by signing in instead: OpenRouter (one click), ChatGPT plans and Nous Portal (enter a code shown by NeoRouter).
Categories: free tiers, paid APIs, aggregators, prepaid plans, local runtimes, custom endpoints, search engines and weather services.

## Billing setting of a connection
Each connection has a billing setting:
- Free tier / Free models only: no payment method or credits, so only free models are used.
- Prepaid plan: a subscription with an included allowance; used first while there is room, stops when used up.
- Plan, then pay per use: the allowance first, then billed and counted against key budgets.
- Pay per use: billed per request.
- Flat rate / concurrency slots: a subscription with no per-request charge, limited by parallel slots.
NeoRouter treats a model as free only when that is proven (listing price 0, documented always-free, or a verified free tier). Unknown prices are never free. If a provider bills a "free" model, it is marked paid.

## Free providers worth adding
Providers in the free category have free tiers, among them Groq, Google Gemini, Cloudflare Workers AI, Cohere, Hugging Face, NVIDIA NIM, SambaNova Cloud, OVHcloud AI Endpoints, Z.ai (GLM), Kilo Gateway and Pollinations; OpenRouter (an aggregator) also has free models. Each extra free provider gives auto more capacity and more fallbacks. The Connections page marks providers that have free models.
Some free tiers end once billing is attached to the account (e.g. Groq, Google); NeoRouter checks this automatically and stops treating those models as free.

## Prepaid plans and subscriptions
Subscriptions such as ChatGPT Plus/Pro (via the Codex sign-in), Ollama Cloud, OpenCode Go, Synthetic, MiniMax M Plan, Kimi Code and Kourier can be connected as plans. Plan models cost nothing extra per request, do not draw from key budgets, and free-only keys may use them if the key allows plans. NeoRouter reads the remaining allowance, prefers plans while there is room, holds back when little is left and stops (or bills) when used up.

## Local models (Ollama, LM Studio and others)
Connect models running on your own machine or network: Ollama, LM Studio, llama.cpp server, Jan, vLLM, MLX, llamafile, KoboldCpp, GPT4All, or any OpenAI-compatible server. Local models are free and score 10/10 for privacy.
Only the admin may use local or private network addresses for providers, unless the server sets NEOROUTER_ALLOW_PRIVATE_PROVIDER_URLS=true.

## Custom endpoints
"Custom OpenAI-compatible" and "Custom Anthropic-compatible" connect any endpoint by base URL and key. If the endpoint has no /models list, add model names by hand. Custom endpoints count as Unknown privacy (0/10) until you choose their privacy model.

## Provider problems and cooldowns
When a provider returns errors, NeoRouter cools that model or connection down and uses others meanwhile: rate limits (429) start at about 90 seconds and grow when they repeat, exhausted quotas longer, payment errors 24 hours, rejected keys are re-checked and the connection is disabled after 3 confirmed rejections. Home shows connections giving trouble. After fixing a key, use "mark fixed" or re-validate on the Providers page.

## Privacy scores
Every provider has a privacy score from 0 to 10:
- 10: local / self-hosted.
- 8–9: Zero Data Retention (ZDR).
- 5–6: no training, bounded retention.
- 3–4: no training, unknown retention.
- 0: may train on prompts, or unknown.
You can override a connection's privacy model. The X-NeoRouter-Privacy-Score response header shows the score of the provider that answered.

## Minimum privacy score on a key
A key can require a minimum provider privacy score:
- 1–2: blocks models that train on prompts or have an unknown policy.
- 3–6: also enforces OpenRouter's no-data-collection.
- 7–9: requires Zero Data Retention or equivalent (enforces OpenRouter ZDR).
- 10: only local / self-hosted models.
A single request can be stricter with the header X-NeoRouter-Min-Privacy: 0–10 (never looser than the key).

## Privacy shield (hide personal data)
Privacy shield is an extension: turn it on under Extensions → Privacy shield, where its settings are too. Before a request leaves your server, sensitive values are replaced with placeholders, and put back into the answer. It applies to every key and the Playground. Categories include email addresses, phone numbers, bank accounts (IBAN), payment cards, network addresses, passwords and API keys (250+ formats), dates of birth, crypto wallets, locations, vehicles, last names, postal addresses, organizations and ID/tax/insurance numbers, plus your own private terms.
Per category: "Hide & restore" (value comes back in the answer), "Hide only" (stays hidden; best for passwords and cards) or off. An allow list keeps values that may go out (start with @ for a whole mail domain). "Try it" shows what a provider would receive.
It is off by default. The X-NeoRouter-Redacted header counts hidden values.

## AI privacy filter
An optional AI detector finds names, organizations and similar data that patterns miss. It runs on your own server, so no provider sees the text, and adds a fraction of a second to new messages. It is an extension under Extensions → Local models: an admin offers it there first (it downloads a model); then each user can turn on AI detection inside Privacy shield.

## Prompt compression
Compression is an extension that makes prompts smaller, so requests are cheaper, faster and fit more models. Off by default: turn it on under Extensions → Compression and pick a level there. Levels:
- Lossless: removes extra whitespace, minifies JSON, drops duplicate blocks; code is never changed.
- Balanced: lossless plus collapsing repeated log lines, compact JSON tables and trimming very long tool outputs to start and end. Recommended for agents.
- Aggressive: balanced plus hiding older tool outputs and shortening older long messages. Your latest message is never cut.
Each step only applies when it actually saves space. A request can lower the level with X-NeoRouter-Compression (never raise it).

## Pools (sharing with friends)
A pool shares free capacity between people who each run their own NeoRouter. Nobody hands out keys: each request runs on the server of whoever shares it, and your own requests always come first.
Start a pool and send an invite link (works once, expires in 7 days), or join with a link. Choose which connections you share; free models by default, optionally subscription or paid models (these use your allowance or cost you money). Limits per partner are automatic and fair, or fixed in advanced settings.
Your keys use partners' models only if "Use the pool" (pool access) is on for that key. Some providers do not allow sharing free access; check their terms.

## Pool relay and privacy
Members without a public address can take part through the host ("Connect partners through me"); their requests pass sealed end to end, so the host cannot read them. Very sensitive requests can be kept on your own connections; the X-NeoRouter-Kept-Private header says when that happened.
Leaving a pool cuts access both ways at once; when the host leaves, the pool closes for everyone.

## Teams (let others help manage)
Team page: invite people to help manage your NeoRouter. Create an invite link with the rights they get; anyone with an open link can join until it expires, is used up or you revoke it. Members work in your space with only those rights, and everything they create stays yours. You can change rights or remove members any time; a member can leave.
Members switch between their own space and yours in the app.

## Team permissions
Rights are set per area: activity (see activity and costs), playground (use it), keys (see, create, change, delete), providers (see, add and change, delete), mail (see, add and change, delete), models (turn on or off), routing (see, change) and privacy & compression (see, change).
Presets: View (see everything, change nothing), Keys (manage keys plus use the playground) and Full. Members can only change or revoke keys they created themselves.

## Extensions
Extensions page (sidebar): optional features that stay out of the way until you want them. They are Privacy shield, Compression, Email, Weather, Sandboxes, the Benchmarks page, the AI privacy filter and Subnautica PDA Voice. Each one is set up entirely in its own panel there. "For you" extensions you turn on for your own account; "For everyone on this server" extensions an admin sets up once. Turning an extension off pauses it: what you set up and the key rights stay stored and come back when you turn it on again.
Admins choose per extension, in its panel under "For everyone on this server", who may use it: everyone, only admins, or nobody (Privacy shield is always available). The Server page links to the Extensions page; it has no extension settings of its own.

## Email for keys (mailboxes)
Email is an extension: turn it on under Extensions → Email. Then connect mailboxes there over IMAP/SMTP (presets for Gmail, Outlook, iCloud, Yahoo, Fastmail, GMX, WEB.DE, Proton Mail Bridge, or other). Gmail, iCloud, Yahoo and similar need an app password, not your normal one.
Then allow a key to use mailboxes in its settings under Email (shown once the extension is on), per mailbox with Read, Send, Organize (mark, move, drafts) and Delete. A key starts with no email access.
Apps use it through /v1/mail/... or the MCP server at <address>/v1/mcp with the router key as Bearer token.

## Cloud sandboxes
Sandboxes is an extension: turn it on under Extensions → Sandboxes. Then connect a sandbox provider (e.g. Freestyle, Daytona, E2B, Modal, Vercel, Upstash) and allow it on a key under Sandboxes. That key can start isolated machines, run commands and read or write files through /v1/sandboxes or the MCP server at <address>/v1/mcp.
NeoRouter starts each sandbox where free allowance is left, renewing allowances before one-time credit, then paid providers by price. Idle sandboxes are stopped automatically; the Sandboxes page sets how long to wait and how many may run at once.

## Sandbox credentials with an ID and a secret
Most sandbox providers need one API key. Some need more, and the connect form asks for each part by the name the provider uses: Modal a token ID and token secret, AWS an access key ID, secret access key and region, Vercel a team ID and project ID next to the access token, Blaxel a workspace, Railway an environment ID, Buddy a workspace and project. If a connection was made before these fields existed, edit it and fill them in.

## Sandbox credit left (reported or estimated)
The Sandboxes page says for each provider where its figure comes from. "Reported by" means the provider itself told NeoRouter, so usage from elsewhere is included; it is read again every few minutes. "Estimated" means the provider has no way to ask, so NeoRouter counts only the sandboxes started here. When a provider cannot be reached or the key may not read billing, the estimate is shown instead.

## Account and profile
Settings → Account: change your display name and email, password (at least 12 characters; signs you out), two-factor authentication with an authenticator app, passkeys and security keys, sessions (sign out devices), export your data, export or import provider keys, and delete your account.
Changing email asks for your password. Passkeys need HTTPS or localhost.

## Signing in
Sign in with username or email and password, a passkey, or by scanning a QR code with a phone that is already signed in. Optional authenticator 2FA with one-time recovery codes. "Forgot password?" works only when the server has email (SMTP) set up; otherwise an admin runs neorouter reset-password.

## Playground
Playground: chat through the real router with one of your keys and see which model answered, how fast and what it cost. A "free only" toggle keeps a request on free models. It also tries embeddings, images, speech, transcription, moderation (System One), video, web search, weather (while the Weather extension is on) and email for keys that allow them.

## Activity and logs
Activity shows what your apps asked for and how NeoRouter answered: model, key, tokens, latency, cost, fallbacks. Only metadata is kept, never messages. Analytics charts traffic, latency, tokens, cost and providers over time; Quotas shows usage against each provider's limits.

## What NeoRouter learned (insights)
NeoRouter learns per model: how smart it is for each kind of work (benchmarks, your ratings), measured speed (time to first word, writing speed, by hour of day), reliability (recent answers count most) and how long answers usually are. It also learns your daily rhythm, so free limits last through busy hours. Apps can rate answers with POST /v1/feedback ("good"/"bad").

## Savings
Home and analytics show what free and plan models saved compared with paid prices, and how many tokens compression removed.

## Models page
Services in the sidebar lists what NeoRouter routes: Models, Web search and Weather (while its extension is on). Models lists all models your connections offer, with price, context size, intelligence, speed and privacy. You can turn models off, mark a model free or paid when NeoRouter got it wrong, and override its intelligence or prices.

## Other API endpoints
Besides chat (/v1/chat/completions, /v1/messages, /v1/responses) NeoRouter routes /v1/embeddings, /v1/images/generations, /v1/audio/speech, /v1/audio/transcriptions, /v1/moderations, /v1/systemone, /v1/videos, /v1/search (web search) and /v1/weather, with the same keys, budgets and fallback. GET /v1/models?type=embedding (or image, speech, …) lists a kind.
/v1/weather belongs to the Weather extension, which is on for everyone unless an admin changes that.
Embeddings with "auto" are pinned to the first model used, so vectors stay comparable; DELETE /v1/embeddings/pin resets it.

## Web search for any model
Connect a search engine (Tavily, Exa, Linkup, Parallel, Firecrawl, Serper, Brave Search, Jina or your own SearXNG). Then chat requests that ask for web search (OpenAI web_search_options, OpenRouter's web plugin or :online models, a Responses web_search tool, an Anthropic web_search tool) get it for whichever model answers: NeoRouter runs the searches. POST /v1/search searches directly.

## Response headers and routing stats
Answers carry headers such as X-NeoRouter-Model (who answered), X-NeoRouter-Trail (models tried), X-NeoRouter-Group, X-NeoRouter-Privacy-Score, X-NeoRouter-Task (kind and difficulty), X-NeoRouter-Budget-Pace, X-NeoRouter-Redacted and X-NeoRouter-Compression. Chat answers also include a "neorouter" field with model, attempts, latency, cost and limits (streams end with a ": neorouter {…}" comment line).

## Common API errors
- 401 INVALID_API_KEY: wrong or expired key.
- 402 BUDGET_EXHAUSTED: the key's budget is used up.
- 403 MODEL_NOT_ALLOWED: the model or group is outside the key's rules; use auto or a listed model.
- 429 KEY_RATE_LIMITED / KEY_CONCURRENCY_LIMITED / TOKEN_LIMIT_REACHED: the key's own limits.
- 503 NO_MODEL_AVAILABLE: no allowed model can take the request now (limits, quotas, missing features); the message and Retry-After say why and when. Connecting more providers or allowing more kinds of models helps.
- 502 ALL_ATTEMPTS_FAILED: every candidate failed; retry later.
Retry 429, 502 and 503 with backoff.

## No model available or only free models busy
"No model available" means none of the models this key may use could take the request right now: free limits used up, cooling down, or missing a needed feature (tools, vision, long context). Fixes: connect more free providers, allow plan or paid models on the key, raise context limits by choosing bigger models, or wait for the Retry-After time.

## Apps that ask for a key (Connect with NeoRouter)
Apps can request a key with OAuth instead of you pasting one: they send you to an approval page (or show a code for devices), where you choose which kinds of models, budget and limits the key gets. Connected apps appear under API keys; revoke their key to disconnect them.

## Installing and updating
Install on macOS or Linux with the install script, on Windows with the release exe, with Docker Compose, or from the umbrelOS app store. Data lives in ~/.neorouter (or /data in Docker). The first account becomes the administrator.
Update with neorouter update (or the button in Settings when available; Docker: pull a new image). Channels: stable or beta (neorouter channel beta). Settings, keys and usage are kept.

## Command line (neorouter CLI)
neorouter install, start, stop, restart, status, doctor, repair, logs, update (--check, --notes), channel, backup [list], restore, env, reset-password, reset-2fa, providers import, uninstall, version. neorouter help --all lists everything.

## Admin and server settings
Admins see Settings → Server: sign-ups (open or closed), people and accounts, server details, model metadata sources (an Artificial Analysis key adds benchmark scores), and updates. Configuration is done with NEOROUTER_* environment variables (host, port, public URL, email/SMTP, routing timeouts).

## Anonymous statistics
NeoRouter sends coarse, anonymous product statistics (feature use, outcome kinds, provider failure kinds) to NeoAnalytics; never prompts, keys, names, model names you type, emails or IPs. Turn it off with ANALYTICS_ENABLED=false in the server's .env and restart.
