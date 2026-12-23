package gateway

// GET /api/docs serves the gateway reference as Markdown, written for coding
// agents and LLM tools that read it directly. Examples carry this server's own
// origin.

import (
	"net/http"
	"strings"

	"github.com/NeoLabs-Systems/neorouter/internal/routing"
	"github.com/NeoLabs-Systems/neorouter/internal/routing/task"
)

// backtickMark stands for a backtick in apiDocsTemplate: a Go raw string cannot
// contain one, and the document is full of inline code.
const backtickMark = "\u00a7"

// apiDocsTemplate is the reference, with the server-specific parts as tokens.
const apiDocsTemplate = `# NeoRouter API

NeoRouter is a self-hosted inference router. One endpoint speaks the OpenAI
Chat Completions, OpenAI Responses and Anthropic Messages APIs, plus
OpenAI-style embeddings, images, speech, transcription, moderation, video,
web search and weather. It routes each request to one of the providers its owner has
connected and falls back to another model when one fails.

- OpenAI SDK base URL: §{{base}}§
- Anthropic SDK base URL: §{{origin}}§ (the SDK adds §/v1§)
- Model kinds on this server: {{kinds}}
- This document: §GET {{origin}}/api/docs§ (Markdown)
{{placeholder}}
## Quick start

1. Get a router key (§nrt_…§): create one in the web app at §{{origin}}/app/§
   (Keys), or let your app ask for one with OAuth (see "Getting a key from an app").
2. Configure your SDK with the base URL above for that client and use the router key.
3. Use §"model": "auto"§ unless you need a specific model.
4. Stream whenever your app can (§"stream": true§). See "Use streaming".

§§§bash
curl -N {{base}}/chat/completions \
  -H "Authorization: Bearer $NEOROUTER_KEY" \
  -H "Content-Type: application/json" \
  -d '{"model": "auto", "stream": true, "messages": [{"role": "user", "content": "Hello"}]}'
§§§

§§§python
import os
from openai import OpenAI
client = OpenAI(base_url="{{base}}", api_key=os.environ["NEOROUTER_KEY"])
stream = client.chat.completions.create(model="auto", stream=True, messages=[{"role": "user", "content": "Hello"}])
for chunk in stream:
    if chunk.choices and chunk.choices[0].delta.content:
        print(chunk.choices[0].delta.content, end="", flush=True)
§§§

§§§python
import os
from anthropic import Anthropic
client = Anthropic(base_url="{{origin}}", api_key=os.environ["NEOROUTER_KEY"])  # the SDK appends /v1
with client.messages.stream(model="auto", max_tokens=1024, messages=[{"role": "user", "content": "Hello"}]) as stream:
    for text in stream.text_stream:
        print(text, end="", flush=True)
§§§

## Use streaming

Apps should stream chat requests whenever they can: §"stream": true§ for
Chat Completions, Messages and Responses.

- **Faster.** Text shows as it is written, not after the whole answer.
- **Fewer timeouts.** Without streaming the connection stays silent until the
  answer is complete. Free and reasoning models can take minutes, long enough
  for a client, proxy or load balancer to give up.
- **Fallback still works.** A stream is only committed once the first real
  output arrives, so a provider that fails before that is replaced without your
  stream noticing.

Without streaming, set a client timeout of several minutes. The routing stats
arrive at the end of the stream as §: neorouter {…}§ (see "Routing stats in
the answer").

## Authentication

Every §/v1§ request needs a router key. Send it the way your SDK does; all
of these work:

- §Authorization: Bearer nrt_…§ (OpenAI SDKs)
- §x-api-key: nrt_…§ (Anthropic SDKs)
- §x-goog-api-key: nrt_…§ (Gemini tooling)

A missing or wrong key gives §401§ with code §INVALID_API_KEY§.

A key carries its own policy, set by its owner: which kinds of model it may use
(free, prepaid plans, paid), a USD budget (total, monthly or daily), a
requests-per-minute limit, a cap on requests at once, a token limit for free
and plan models, allowed models and routing groups, a default routing style
or group, a minimum provider privacy score, the censorship levels it may use,
whether it may use the owner's pool, which mailboxes it may reach, and an
expiry date. Requests outside that policy are refused or routed around; you
cannot widen it from the request.

**Pools.** An owner can share connections with partners in a pool. A key
allowed to use the pool may be answered by a partner's connection when that
fits best. If the owner wants it, very sensitive requests stay on the owner's
own connections (see §X-NeoRouter-Kept-Private§).

What a partner may use is the sharing owner's choice. By default it is a fair
daily share: every partner gets the same amount, one who gives more back gets
more, and the owner keeps what they usually still need that day. The owner can
also fix the limits by hand, or share without limits. A partner's NeoRouter
reads the remaining share from the §x-ratelimit-*-day§ headers of the answer
(none are sent when there are no limits) and routes around a partner whose
share is used up, so apps never see these refusals.

## Choosing a model

The §model§ field accepts:

| Value | Meaning |
|---|---|
| §auto§ | Let NeoRouter pick, using the key's default routing style. Also §auto:default§. |
| §auto:<style>§ | Pick with a named style: {{presets}}, or a custom style's name. Older names still work: {{aliases}}. |
| §auto-free§, §auto-plan§, §auto-paid§ | Like §auto§, but only free models, only models a subscription already covers, or only paid models. Combine with a built-in style: §auto-free:fast§. Custom styles already choose their kinds of model, so they have no such variants. |
| §pool:<name>§ | A routing group the owner set up: its own connections and models, style, minimum intelligence and fallback group. The key must allow the group. |
| §provider-slug/model-id§ | That exact model first; the same model on the owner's other providers is the fallback. |
| §model-id§ | Every connected provider that serves this model. |

§GET {{base}}/models§ lists exactly what this key may use, including every
§auto…§ variant. Do not hardcode model ids from elsewhere: the catalog
depends on which providers the owner connected.

Within §auto§, the router scores models on intelligence, measured speed,
measured reliability and cost, skips models that are rate limited, out of
quota, too small for the request or missing a needed feature (tools, vision),
and learns from every outcome.

## Response headers

| Header | Meaning |
|---|---|
| §X-Request-Id§ | Id of this request. Send your own §X-Request-Id§ to set it. |
| §X-NeoRouter-Model§ | The model that answered (§provider-slug/model-id§). |
| §X-NeoRouter-Group§ | The routing group the answer came through, when one was used. |
| §X-NeoRouter-Privacy-Score§ | The answering provider's privacy rating, §0§–§10§, or §unknown§. |
| §X-NeoRouter-Kept-Private§ | The request was judged very sensitive and kept off pool partners' connections; the reasons, comma-separated. |
| §X-NeoRouter-Trail§ | Every model tried, in order, comma-separated. More than one means a fallback happened. |
| §X-NeoRouter-Task§ | Chat only: the kind of task the router saw and how hard it judged it, e.g. §coding; difficulty=0.62§ (0 easy to 1 hard). Easy requests can go to smaller models that suffice. |
| §X-NeoRouter-Budget-Pace§ | For keys with a daily or monthly budget: §ahead§, §on_track§, §tight§ or §over§. |
| §X-NeoRouter-Redacted§ | How many values the privacy shield hid from the provider (restored in the answer). |
| §X-NeoRouter-Compression§ | Prompt compression level and estimated tokens saved, when enabled. |
| §X-NeoRouter-Web-Searches§ | Number of web searches run for a chat request. |
| §X-NeoRouter-Embedding-Pin§ | The embedding model an §auto§ embedding key is pinned to. |
| §X-NeoRouter-Audio-Format§ | The audio format actually returned by §/audio/speech§. |
| §Retry-After§ | Seconds to wait, on §429 KEY_RATE_LIMITED§. |
| §x-ratelimit-limit-requests§ | For keys with a requests-per-minute limit: that limit (OpenAI's header name). |
| §x-ratelimit-remaining-requests§ | Requests the key may still send in the current minute. |
| §x-ratelimit-reset-requests§ | When the oldest request leaves the minute window, e.g. §12s§. |
| §X-NeoRouter-Concurrency-Limit§ | Chat only: the key’s configured concurrency cap, or the estimated provider capacity when known. |
| §X-NeoRouter-Concurrency-Available§ | Of those, how many are free right now. More at once only waits or fails over. |

## Routing stats in the answer

Chat answers carry one extra top-level field, §neorouter§. OpenAI and
Anthropic SDKs ignore fields they do not know, so nothing else changes
(in the OpenAI Python SDK it is §reply.model_extra["neorouter"]§):

§§§json
"neorouter": {
  "request_id": "…", "model": "groq/llama-3.3-70b", "routing_group": null,
  "task": "coding", "attempts": 1, "trail": ["groq/llama-3.3-70b"],
  "latency_ms": 840, "ttft_ms": null, "tokens_per_second": 310,
  "free": true, "cost_usd": 0, "max_tokens_raised_to": null,
  "limits": { "requests": { "perMinute": 60, "remaining": 58, "resetSeconds": 41, "intervalMs": 1000 },
              "concurrent": { "limit": 8, "inFlight": 1, "available": 7 } }
}
§§§

Streams end with the same object as an SSE comment line,
§: neorouter {…}§, which SSE parsers skip. §max_tokens_raised_to§ is set
when a free reasoning model was given more output room than asked for.
§requests§ is null for keys without a per-minute limit; §concurrent.limit§
is null when the key has no configured cap and provider capacity is unknown.
A request over the key’s concurrency cap returns §429 KEY_CONCURRENCY_LIMITED§. The cap covers each
request through completion, including streams, and applies across connections.

## Pacing: §GET {{base}}/limits§

The same §limits§ object on its own, without sending a request, so a
client can ask how often and how many at once before it starts a batch:
send at most §concurrent.available§ requests at a time and at least
§requests.intervalMs§ apart.

## Request headers

All optional. None can widen the key's policy.

| Header | Meaning |
|---|---|
| §X-Request-Id§ | Your own id for this request; it comes back in the response. |
| §X-NeoRouter-Compression: off \| lossless \| balanced \| aggressive§ | Lowers the owner's prompt compression level for this request (it can never raise it). |
| §X-NeoRouter-Task: <kind>§ | Chat only: names the task when you know it better than the prompt shows. Kinds: {{taskKinds}}. Unknown kinds are ignored. |
| §X-NeoRouter-Group: <name>§ | Chat only: route within this routing group when the §model§ field names none. Same as §"model": "pool:<name>"§ for §auto§. |
| §X-NeoRouter-Workload: subagent§ | Chat only: for a routing group with a separate subagent group, send it on child requests, with the same §pool:<name>§ model as the parent. The key must allow both groups. Apps that set a separate model for subagents can use the subagent group's alias directly. |
| §X-NeoRouter-Min-Privacy: 0–10§ | Chat only: use only providers with at least this privacy score. Also accepted as the body field §neorouter_min_privacy§, which is removed before the request leaves. The strictest of the header, the body field and the key's own minimum wins. |
| §X-NeoRouter-Min-Censorship§ / §X-NeoRouter-Max-Censorship: strict \| standard \| relaxed \| uncensored§ | Use only models whose censorship level lies in this range (see §neorouter.censorship§ on the model list). Chat also accepts the body fields §neorouter_min_censorship§ and §neorouter_max_censorship§, which are removed before the request leaves. The narrowest of the headers, the body fields and the key's own range wins. |

## Chat

### POST /v1/chat/completions

OpenAI Chat Completions. Supports §stream§ (use it when you can), §tools§ / §tool_choice§,
images in content parts, §response_format§, §max_tokens§, §temperature§
and the other usual fields. Response and stream chunks have the OpenAI shape.

### POST /v1/messages

Anthropic Messages, including streaming, tools and images. Errors use the
Anthropic error shape. §POST /v1/messages/count_tokens§ returns an estimate:
§{"input_tokens": 123}§.

### POST /v1/responses

OpenAI Responses API, including streaming and tools. It is stateless: send the
whole conversation in §input§. §previous_response_id§ gives
§400 UNSUPPORTED_PARAMETER§.

### Behaviour shared by all three

- **Fallback is transparent.** If a provider fails, times out or returns
  nothing usable, the next candidate is tried. Streams are only committed
  once the first real output arrives, so a failed attempt never leaks into
  your stream. Check §X-NeoRouter-Trail§ to see what happened.
- **Tool calls are checked.** Malformed tool-call JSON, or an answer without
  a tool call when §tool_choice§ requires one, counts as a failure and is retried elsewhere.
- **Built-in web search.** Ask for search the way your API does it
  (§web_search_options§, OpenRouter's §plugins: [{"id": "web"}]§ or a
  §:online§ model, a Responses §web_search§ tool, an Anthropic
  §web_search_*§ tool). If the owner connected a search engine, NeoRouter
  runs the searches and loops until the model answers. Without one, the
  request runs without search.
- **Privacy shield.** If the owner enabled it, secrets and personal data are
  replaced by placeholders before the request leaves, and put back in the answer.

### POST /v1/feedback

Tell the router whether an answer was good. It learns which models do well at
each kind of task, for this owner.

§§§json
{"request_id": "…", "rating": "good"}
§§§

§request_id§ is the §X-Request-Id§ (or §neorouter.request_id§) of an
answer this key received. §rating§ is §"good"§ or §"bad"§ (also §1§ or §-1§).
Returns §{"ok": true, "model": "…", "task": "…"}§.

## Models

### GET /v1/models

Lists the models this key may use, §auto§ variants first. Add
§?type=<kind>§ to list another kind (§embedding§, §image§, §speech§,
§transcription§, §moderation§, §video§, §search§, §weather§, §live§); the default is §chat§.
With an §anthropic-version§ header the list uses the Anthropic shape.

Each model has the OpenAI fields plus:

- §context_length§
- §pricing.prompt§ / §pricing.completion§: USD per token as strings; §"0"§
  for free and plan models, §null§ when unknown
- §neorouter§: §kind§, §free§, §plan§, §intelligence§ (0–1), §tools§,
  §vision§, and §unit_price§ / §price_unit§ for kinds priced per image, second,
  minute or character. Live models list §protocols§; moderation models say
  whether they are §decision§ models.
- §neorouter.censorship§: how readily the model refuses, §strict§, §standard§,
  §relaxed§ or §uncensored§. §neorouter.censorship_guess§ is §true§ when
  nothing rated the model and §standard§ is only a default. Ratings come from
  the owner's own setting, then the provider's listing (a stated level, or a
  group such as §Abliterated§), then the model's name
  (such as §abliterated§ or §uncensored§).

The list also carries §neorouter.not_allowed_for_key§: how many models of this
kind exist but are outside the key's free/plan/paid choice. Use it to tell
"nothing connected" from "not allowed for this key".

### GET /v1/models/{model}

One chat model, or §404 MODEL_NOT_FOUND§.

## Embeddings

### POST /v1/embeddings

§§§json
{"model": "auto", "input": ["first text", "second text"], "dimensions": 768, "encoding_format": "float", "input_type": "document"}
§§§

- §input§: a string or up to 2048 strings.
- §input_type§ (NeoRouter extension): §query§ or §document§ (also
  §passage§, §search_query§, §search_document§) for retrieval models that embed them differently.
- **Pinning:** with §auto§, the key is pinned to the first model and size it
  used, because vectors of different models cannot be compared. Later requests
  only move between hosts of that same model. §GET /v1/embeddings/pin§ shows
  the pin, §DELETE /v1/embeddings/pin§ resets it (then re-embed your data).
  Asking for other §dimensions§ than the pin gives §400 EMBEDDING_PIN_MISMATCH§.

## Images

### POST /v1/images/generations

§§§json
{"model": "auto", "prompt": "a lighthouse at dawn", "n": 1, "size": "1024x1024", "response_format": "b64_json"}
§§§

§n§ is 1–4. §response_format§ is §b64_json§ (default) or §url§. URLs
point at §{{base}}/media/{id}§, need no key and expire.

## Speech

### POST /v1/audio/speech

§§§json
{"model": "auto", "input": "Hello there", "voice": "alloy", "response_format": "mp3", "speed": 1.0}
§§§

Returns audio bytes. §input§ is at most 4096 characters. §response_format§:
§mp3§, §opus§, §aac§, §flac§, §wav§, §pcm§.

Voices an admin installed on the server (such as the Subnautica PDA voices)
are speech models too: §"model": "subnautica-voice/pda-en"§ or
§subnautica-voice/pda-de§. They run on the server and cost nothing. List them
with §GET {{base}}/models?type=speech§.

## Transcription

### POST /v1/audio/transcriptions and POST /v1/audio/translations

§multipart/form-data§ with a §file§ field (at most 25 MB) and optional
§model§, §language§, §prompt§, §temperature§, §response_format§
(§json§, §text§, §srt§, §vtt§, §verbose_json§). Translations return English text.

§§§bash
curl {{base}}/audio/transcriptions -H "Authorization: Bearer $NEOROUTER_KEY" \
  -F file=@meeting.mp3 -F model=auto -F response_format=srt
§§§

## Moderation (System One)

### POST /v1/moderations

§§§json
{"model": "auto", "input": "text to check", "check": "safety"}
§§§

Returns OpenAI moderation results. §check§ (NeoRouter extension) is
§safety§ (default), §prompt_injection§, or §topic§ together with a
§policy§ that says which topics are allowed. §input§ may be up to 32 texts.

### POST /v1/systemone

Typed decisions over the decision models of the connected providers.

§§§json
{"model": "auto", "state": {"…": "…"}, "questions": {"…": "…"}}
§§§

Returns §{"model": "…", "answers": …, "usage": …}§.

## Video

Video generation is asynchronous.

- §POST /v1/videos§ with §{"model": "auto", "prompt": "…", "seconds": 4, "size": "1280x720"}§
  (§seconds§ 1–60) returns a job: §{"id", "object": "video", "status", "progress", …}§.
- §GET /v1/videos/{id}§ refreshes and returns the job. Poll it every few seconds until §status§ is §completed§ or §failed§.
- §GET /v1/videos/{id}/content§ streams the finished video.
- §GET /v1/videos?limit=20§ lists recent jobs.

## Web search

### POST /v1/search

§§§json
{"model": "auto", "query": "latest node.js release", "max_results": 5, "include_domains": [], "exclude_domains": [], "recency": "week"}
§§§

§max_results§ is 1–20; §recency§ is §day§, §week§, §month§ or §year§.
Returns §{"object": "search", "model", "query", "results": [{"title", "url", "snippet", "content", "published"}]}§.

## Weather

### POST /v1/weather

§§§json
{"model": "auto", "location": "Berlin", "current": true, "hourly": false, "daily": true, "days": 3, "units": "metric"}
§§§

§location§ is a place name or §{"latitude": 52.52, "longitude": 13.41}§.
§days§ is 1–16 (services cap it at their own forecast length); §units§ is
§metric§ (°C, km/h, mm) or §imperial§ (°F, mph, inch). At least one of
§current§, §hourly§ and §daily§ must be true. Services: Open-Meteo (no key),
OpenWeatherMap, WeatherAPI.com, Tomorrow.io and Visual Crossing.

Returns the same shape whichever service answered; a part not asked for is §null§:

§§§json
{"object": "weather", "model": "open-meteo/open-meteo-forecast", "units": "metric",
 "location": {"name", "latitude", "longitude", "timezone"},
 "current": {"time", "temperature", "feels_like", "humidity", "wind_speed", "wind_direction", "precipitation", "condition"},
 "hourly": [{"time", "temperature", "precipitation_probability", "precipitation", "wind_speed", "condition"}],
 "daily": [{"date", "temperature_max", "temperature_min", "precipitation", "precipitation_probability", "condition", "sunrise", "sunset"}]}
§§§

## Email

Mailboxes the key's owner connected under Email. A key reaches only the
mailboxes its settings allow, each with its own permissions: §read§ (list,
search, read, attachments), §send§ (send, reply), §organize§ (mark, move,
drafts) and §delete§. A key starts with no email access.

| Method | Path | Permission |
|---|---|---|
| GET | §/v1/mail/mailboxes§ | any |
| GET | §/v1/mail/mailboxes/{id}/folders§ | read |
| GET | §/v1/mail/mailboxes/{id}/messages?folder=INBOX&q=&from=&to=&subject=&unread=&flagged=&since=&before=&limit=25&cursor=§ | read |
| GET | §/v1/mail/mailboxes/{id}/messages/{messageId}§ | read |
| GET | §/v1/mail/mailboxes/{id}/messages/{messageId}/attachments/{index}§ | read |
| POST | §/v1/mail/mailboxes/{id}/send§ | send |
| POST | §/v1/mail/mailboxes/{id}/messages/{messageId}/reply§ | send |
| PATCH | §/v1/mail/mailboxes/{id}/messages/{messageId}§ | organize |
| POST | §/v1/mail/mailboxes/{id}/drafts§ | organize |
| DELETE | §/v1/mail/mailboxes/{id}/messages/{messageId}?permanent=false§ | delete |

§§§json
{"to": ["ada@example.com"], "cc": [], "bcc": [], "subject": "Hello", "text": "Plain body", "html": "<p>Optional</p>",
 "attachments": [{"filename": "notes.txt", "contentType": "text/plain", "content": "<base64>"}]}
§§§

At most 100 recipients and 20 MB of attachments. Optional send fields: §replyTo§, §headers§ (only §Auto-Submitted§,
§X-Auto-Response-Suppress§, §Precedence§, §List-Unsubscribe§,
§List-Unsubscribe-Post§ and §List-Id§) and §"saveToSent": false§ to skip the copy
in Sent, for automated mail.

Listings return §{"folder", "total", "messages": [{"id", "subject", "from", "to", "date", "seen", "flagged", …}], "nextCursor"}§;
pass §nextCursor§ back as §cursor§ for the next page. Reading a message does not
mark it read. A reply takes §{"text", "html", "replyAll"}§ and keeps the thread.
An update takes §{"seen", "flagged", "folder"}§. Delete moves to Trash unless
§permanent=true§.

### MCP

§{{base}}/mcp§ is a streamable-HTTP MCP server with the same key as a Bearer
token. It lists only the tools the key may use: §mail_list_mailboxes§,
§mail_list_folders§, §mail_search§, §mail_read§, §mail_get_attachment§,
§mail_send§, §mail_reply§, §mail_update§, §mail_save_draft§, §mail_delete§.

## Live voice (WebSocket)

Connect to the same path you would use at the provider, with a router key
instead of the provider's. Messages pass through unchanged; only the model name
is rewritten. The model is chosen when the session opens and stays fixed.

| Protocol | URL | Model comes from |
|---|---|---|
| OpenAI Realtime | §{{wsBase}}/v1/realtime?model=auto§ | the §model§ query parameter |
| OpenAI Live | §{{wsBase}}/v1/live/sessions§ | §session.model§ in the first §session.start§ event |
| Gemini Live | §{{wsBase}}/ws/google.ai.generativelanguage.v1beta.GenerativeService.BidiGenerateContent§ | §setup.model§ in the first message |

Browsers that cannot set headers can pass the key as §?key=nrt_…§ or as the
§openai-insecure-api-key.nrt_…§ subprotocol. §GET /v1/models?type=live§ shows
which protocols each model speaks.

## Errors

OpenAI-style endpoints return:

§§§json
{"error": {"message": "Readable explanation.", "type": "invalid_request_error", "code": "NO_MODEL_AVAILABLE", "details": {}}}
§§§

§/v1/messages§ returns §{"type": "error", "error": {"type", "message"}, "request_id"}§.
A failure after a stream started arrives as an §error§ event in the stream.

| Status | Code | What to do |
|---|---|---|
| 400 | §INVALID_REQUEST§, §INVALID_JSON§, §VALIDATION_ERROR§ | Fix the request body or header. |
| 400 | §UNSUPPORTED_PARAMETER§ | The field is not supported (e.g. §previous_response_id§). The message says what to do instead. |
| 400 | §KEY_REVOKED§ | The key was revoked. Ask the owner for a new one. |
| 400 | §UNKNOWN_ROUTING_GROUP§ | The §pool:<name>§ group does not exist. |
| 400 | §INVALID_RATING§ | Feedback §rating§ must be §good§ or §bad§. |
| 400 | §NO_RECIPIENTS§, §INVALID_RECIPIENT§, §TOO_MANY_RECIPIENTS§, §EMPTY_MESSAGE§ | Fix the message. |
| 400 | §CONTEXT_TOO_LARGE§ | The input is larger than every model this key may use. Shorten it. |
| 400 | §UNKNOWN_PROFILE§ | The §auto:<style>§ name does not exist. Check §GET /v1/models§. |
| 400 | §EMBEDDING_PIN_MISMATCH§ | Use the pinned dimensions or reset the pin. |
| 401 | §INVALID_API_KEY§ | Send a valid §nrt_…§ key. |
| 402 | §BUDGET_EXHAUSTED§ | The key's budget is used up. Wait for the period to reset or ask the owner. |
| 403 | §MODEL_NOT_ALLOWED§ | The named model or routing group is outside the key's policy. Use §auto§ or a listed model. |
| 403 | §MAIL_NOT_ALLOWED§, §MAIL_PERMISSION§ | The key has no email access, or not this permission on the mailbox. Ask the owner. |
| 404 | §MAILBOX_NOT_FOUND§, §MESSAGE_NOT_FOUND§ | The mailbox is not one this key may use, or the message id is unknown. |
| 404 | §MESSAGE_GONE§ | The folder was rebuilt on the server. List the messages again. |
| 404 | §MODEL_NOT_FOUND§ | The model is not in the catalog. Use §GET /v1/models§. |
| 404 | §REQUEST_NOT_FOUND§ | Feedback for a request id this key did not get an answer for. |
| 404 | §MEDIA_NOT_FOUND§, §VIDEO_NOT_FOUND§ | The media link expired, or the video job id is unknown. |
| 404 | §FOLDER_NOT_FOUND§ | The mail folder does not exist. List the folders. |
| 409 | §VIDEO_NOT_READY§ | The video is still being made. Poll §GET /v1/videos/{id}§ first. |
| 409 | §NO_TRASH_FOLDER§, §NO_DRAFTS_FOLDER§ | The mailbox has no such folder. Delete with §permanent=true§, or create the folder. |
| 410 | §VIDEO_PROVIDER_GONE§ | The connection that made the video was removed. |
| 413 | §BODY_TOO_LARGE§, §FILE_TOO_LARGE§, §MESSAGE_TOO_LARGE§ | Send less. |
| 429 | §KEY_RATE_LIMITED§ | Wait §Retry-After§ seconds. |
| 429 | §KEY_CONCURRENCY_LIMITED§ | Too many requests at once for this key. Wait for one to finish. |
| 429 | §TOKEN_LIMIT_REACHED§ | The key's token limit for free and plan models is used up for this period. |
| 502 | §ALL_ATTEMPTS_FAILED§ | Every candidate failed. §details.trail§ lists the attempts. Retry later. |
| 502 | §IMAGE_FETCH_FAILED§, §VIDEO_FAILED§ | The provider did not deliver the image or accept the video job. Retry. |
| 502 | §MAIL_SEND_FAILED§, §MAIL_SERVER_UNAVAILABLE§, §MAIL_SERVER_ERROR§ | The mail server refused or could not be reached. Retry later. |
| 503 | §NO_MODEL_AVAILABLE§ | No model can take the request right now (rate limits, quotas, missing features). When a model frees up within a few seconds NeoRouter waits for it instead (up to 45 s); this error means none would. The message says why; §details.rejected§ counts the reasons, and §Retry-After§ (also §details.retryAfterSeconds§) says when one frees up, if known. |
| 503 | §EMBEDDING_PIN_UNAVAILABLE§ | No provider serves the pinned embedding model right now. |

Retry §429§, §502§ and §503§ with backoff. Do not retry §400§–§404§ unchanged.

## Getting a key from an app (OAuth)

Apps can ask the owner for a router key instead of having it pasted in.
Discovery: §GET {{origin}}/.well-known/oauth-authorization-server§.
Scopes: {{scopes}} (space-separated).
The owner decides on the approval screen which kinds of model, budget and limits the key gets.

**Authorization code with PKCE (S256)** for apps with a browser:

1. Send the user to §{{origin}}/oauth/authorize?response_type=code&client_id=…&redirect_uri=…&code_challenge=…&code_challenge_method=S256&scope=chat&state=…§.
2. Exchange the returned §code§: §POST {{origin}}/oauth/token§ with
   §grant_type=authorization_code§, §code§, §client_id§, §redirect_uri§, §code_verifier§.

**Device flow** for CLIs and agents without a browser:

1. §POST {{origin}}/oauth/device/code§ with §client_id§ (and optional §client_name§, §scope§).
   You get §device_code§, §user_code§, §verification_uri_complete§, §interval§, §expires_in§.
2. Show the user §verification_uri_complete§ (or §user_code§).
3. Poll §POST {{origin}}/oauth/token§ with
   §grant_type=urn:ietf:params:oauth:grant-type:device_code§, §device_code§, §client_id§
   every §interval§ seconds. §authorization_pending§ means keep waiting;
   §slow_down§ means add 5 seconds; §access_denied§ / §expired_token§ mean stop.

Both return §{"access_token": "nrt_…", "token_type": "Bearer", "scope", "base_url": "{{base}}", "key_id"}§.
Use §access_token§ as the router key against §base_url§.

## Other endpoints

- §GET {{origin}}/health§: liveness and version, no key needed.
- §GET {{origin}}/ready§: database readiness, no key needed.
- §{{origin}}/api/v1/…§: the web app's management API (providers, keys,
  usage). It needs a signed-in user session, not a router key. Integrations
  should use §/v1§.
`

// profileAliasOrder is the order the profile aliases are listed in.
var profileAliasOrder = []string{"reliable", "cheap", "best"}

// placeholderLine is the extra line a static copy of the document carries after
// "This document", because its examples do not point at the reader's server.
const placeholderLine = "- Examples use `{{origin}}`. Replace it with the address of your NeoRouter server.\n"

// apiDocs is reference(origin): the document with this server's own values.
func (s *Service) apiDocs(origin string) string {
	return Reference(origin, false)
}

// Reference is the gateway reference as Markdown. placeholder makes a static
// copy, whose examples carry origin but belong to no server, say so.
func Reference(origin string, placeholder bool) string {
	base := origin + "/v1"
	wsBase := "ws" + strings.TrimPrefix(origin, "http")
	if strings.HasPrefix(origin, "https") {
		wsBase = "wss" + strings.TrimPrefix(origin, "https")
	}
	inCode := func(values []string) []string {
		out := make([]string, 0, len(values))
		for _, value := range values {
			out = append(out, "`"+value+"`")
		}
		return out
	}
	kinds := make([]string, 0, len(Capabilities))
	for _, capability := range Capabilities {
		kinds = append(kinds, "`"+capability.ID+"` ("+capability.Label+")")
	}
	presets := make([]string, 0, len(routing.Presets))
	for _, preset := range routing.Presets {
		presets = append(presets, preset.ID)
	}
	taskKinds := task.TaskKinds()
	aliases := make([]string, 0, len(profileAliasOrder))
	for _, alias := range profileAliasOrder {
		if slug, ok := routing.ProfileAliases[alias]; ok {
			aliases = append(aliases, "`"+alias+"` → `"+slug+"`")
		}
	}
	scopes := make([]string, 0, len(Capabilities))
	for _, capability := range Capabilities {
		scopes = append(scopes, capability.ID)
	}
	placeholderText := ""
	if placeholder {
		placeholderText = strings.ReplaceAll(placeholderLine, "{{origin}}", origin)
	}
	return strings.NewReplacer(
		"{{base}}", base,
		"{{wsBase}}", wsBase,
		"{{origin}}", origin,
		"{{placeholder}}", placeholderText,
		"{{kinds}}", strings.Join(kinds, ", "),
		"{{presets}}", strings.Join(inCode(presets), ", "),
		"{{taskKinds}}", strings.Join(inCode(taskKinds), ", "),
		"{{aliases}}", strings.Join(aliases, ", "),
		"{{scopes}}", strings.Join(inCode(scopes), ", "),
	).Replace(strings.ReplaceAll(apiDocsTemplate, backtickMark, "`"))
}

// publicOrigin is this server's address as people reach it — the configured
// public URL, else the request's own.
func (s *Service) publicOrigin(r *http.Request) string {
	publicURL := strings.TrimSpace(s.cfg().PublicURL)
	if publicURL != "" {
		return strings.TrimRight(publicURL, "/")
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if forwarded := r.Header.Get("X-Forwarded-Proto"); forwarded != "" {
		scheme = strings.TrimSpace(strings.Split(forwarded, ",")[0])
	}
	return scheme + "://" + r.Host
}

// mountAPIDocsRoutes registers the Markdown reference.
func (s *Service) mountAPIDocsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/docs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(s.apiDocs(s.publicOrigin(r))))
	})
	// The old address keeps working for agents that still have it.
	mux.HandleFunc("GET /api", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/api/docs", http.StatusMovedPermanently)
	})
}
