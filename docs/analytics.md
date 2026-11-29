# Anonymous statistics

NeoRouter reports coarse product statistics to NeoAnalytics, the NeoLabs statistics service at `data.neo.eu.com`. They show us which features are used, how requests end and where providers fail, so we know what to fix and improve.

The file [`neoanalytics.yaml`](../neoanalytics.yaml) in the repository root is the complete list of what NeoRouter may send. The server checks every event against it and drops anything that is not declared before it leaves the machine. NeoAnalytics rejects undeclared events again when they arrive. Every value is a fixed word, a yes or no, or a coarse range such as `2-5`. Names, ids, model names you type, prompts, completions, keys, email addresses, IP addresses and hostnames are never sent.

## Installation id

Each server keeps a random installation id in `telemetry.json` in its data directory. NeoAnalytics uses it to count installations and to tell an update from a new install. It is not tied to an account, an email address or an IP address.

An administrator can see the id, the last batch sent and anything the server dropped:

```bash
curl -H "Authorization: Bearer <admin session token>" http://localhost:4600/api/v1/admin/telemetry
```

To reset it, send a `POST` to the same address. The server picks a new random id and NeoAnalytics counts it as a new installation from then on. Deleting `telemetry.json` while the server is stopped does the same.

## What is sent

The server adds up counts in memory and sends them in one batch every ten minutes. Snapshots go out hourly. Each batch carries the app version, the release channel (stable or beta) and the installation id.

Every NeoLabs app sends these built-in events:

- **Host**: operating system, architecture, and ranges for CPU cores, RAM, memory in use and the server's own memory.
- **Installation**: the first start, and each update to a new version.
- **API requests**: requests to the management API (`/api/v1/...`), counted by feature group (for example `providers`, `keys` or `routing`). Each count says whether the request read or changed something, whether it worked, and whether it came from the web app, a native app or another API client. Paths, ids and request contents are not recorded.
- **Web views, page load time, client errors and active minutes**: from the landing page and the web app.

NeoRouter also sends the events its manifest declares:

- **Gateway requests**: one count per `/v1` request. It records what kind of request it was (chat, Anthropic messages, Responses, embeddings, images, speech and so on), whether you picked a model or let `auto` (or a pool) choose, how it ended, and whether it streamed.
- **Request duration**: how long successful requests took, as a range.
- **Attempts per request**: whether a request needed more than one model, which shows how often NeoRouter fell back to another model.
- **Provider attempts and errors**: each upstream attempt by provider and outcome, plus the error class of each failure (for example `rate_limit`, `auth` or `timeout`). The provider is the id from NeoRouter's built-in provider list. Custom connections are reported as `custom`, so a name you gave a connection is never sent. Error messages are never sent.
- **Request processing**: how many requests the privacy shield redacted, kept on private models, or compressed.
- **Setup size** (hourly): ranges for the number of accounts, teams, provider connections, distinct providers, active API keys and free-only API keys.
- **Features in use** (hourly): whether local models, the privacy filter, pools, mailboxes, outbound proxies and your own routing profiles are in use, each as a yes or no.
- **Onboarding**: four one-time steps. These are the first admin account, the first provider connection, the first API key and the first answered request.

## Browsers only talk to your server

The landing page and the web app load a small script from your own server (`/_neolabs/telemetry.js`). They send their counts to your own server (`/_neolabs/telemetry`) without cookies or an identifier. Your server checks the counts against the manifest and forwards them with its own batch. Browsers never contact NeoAnalytics, so NeoLabs never sees a visitor's IP address or browser. Browsers with Do Not Track or Global Privacy Control turned on send nothing.

## Turning it off

Set `ANALYTICS_ENABLED=false` in the server's `.env` and restart the server. With Docker Compose, set it in the Compose project's `.env` and recreate the container. The server then sends nothing, the pages lose the script tag, and the telemetry paths answer 404. `false`, `0`, `off` and `no` all turn it off.

To keep statistics on but send them somewhere else, set `NEOANALYTICS_ENDPOINT` to another ingest URL.
