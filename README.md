# Official Go SDK for [Stream](https://getstream.io/)

[![Build Status](https://img.shields.io/github/actions/workflow/status/GetStream/getstream-go/ci.yml?branch=main&style=flat-square)](https://github.com/GetStream/getstream-go/actions)
[![Go Report Card](https://goreportcard.com/badge/github.com/GetStream/getstream-go?style=flat-square)](https://goreportcard.com/report/github.com/GetStream/getstream-go)
[![Godoc](https://img.shields.io/badge/godoc-reference-blue.svg?style=flat-square)](https://godoc.org/github.com/GetStream/getstream-go)
[![GitHub release](https://img.shields.io/github/release/GetStream/getstream-go.svg?style=flat-square)](https://github.com/GetStream/getstream-go/releases/latest)
[![Go Version](https://img.shields.io/badge/go%20version-%3E%3D1.19-61CFDD.svg?style=flat-square)](https://golang.org/doc/devel/release.html)
[![codecov](https://img.shields.io/codecov/c/github/GetStream/getstream-go.svg?style=flat-square)](https://codecov.io/gh/GetStream/getstream-go)

<p align="center">
    <img src="./assets/logo.svg" width="50%" height="50%">
</p>
<p align="center">
    Official Go server-side SDK for Stream Chat, Video, Activity Feeds and Moderation.
    <br />
    <a href="https://getstream.io/chat/docs/"><strong>Explore the docs »</strong></a>
    <br />
    <br />
    <a href="https://github.com/GetStream/getstream-go/issues">Report Bug</a>
    ·
    <a href="https://github.com/GetStream/getstream-go/issues">Request Feature</a>
</p>

## Current version

**v8** is the current major version, imported as `github.com/GetStream/getstream-go/v8`. The latest release is on the [releases page](https://github.com/GetStream/getstream-go/releases). Docs: [Chat](https://getstream.io/chat/docs/go-golang/), [Video](https://getstream.io/video/docs/api/), [Feeds](https://getstream.io/activity-feeds/docs/go-golang/) and [Moderation](https://getstream.io/moderation/docs/go-golang/).

## Build with AI coding agents

Stream's [agent skills](https://getstream.io/agent-skills/docs/installation/) give AI coding agents such as Claude Code, Cursor and Codex current knowledge of Stream's SDKs and docs. Install the Stream CLI and the skills:

```bash
curl -fsSL https://getstream.io/cli.sh | bash
getstream init
```

Then ask the `/stream` skill, for example:

```
/stream how do I create a user token with the Go SDK?
```

To let your agent look up Stream API endpoints and query your Stream apps, add [Stream's MCP server](https://getstream.io/cli/docs/mcp/). In Claude Code:

```bash
claude mcp add --transport http stream https://mcp.getstream.io/mcp
```

## Migrating from stream-chat-go?

If you are currently using [`stream-chat-go`](https://github.com/GetStream/stream-chat-go), we have a detailed migration guide with side-by-side code examples for common Chat use cases. See the [Migration Guide](docs/migration-from-stream-chat-go/README.md).

✨ With an AI coding agent, the `/stream-backend` skill ports your integration call by call: it inventories every legacy call site, keeps behavior identical where it can, and lists by file and line the calls that change or need your decision, for you to review before you ship. It comes with the [agent skills](#build-with-ai-coding-agents). See [stream-backend](https://github.com/GetStream/agent-skills/tree/main/skills/stream-backend).

## Upgrading from an older major?

- [v6 → v7](MIGRATION_v6_to_v7.md): new import path; CreateReminder returns CreateReminderResponse.
- [v7 → v8](MIGRATION_v7_to_v8.md): new import path; FLU-1105 named enum types in the generated client.

- [v4 → v5](MIGRATION_v4_to_v5.md): new import path, four removed response fields, `CheckResponse` no longer comparable.
- [v3 → v4](MIGRATION_v3_to_v4.md): OpenAPI-aligned type renaming.

## **Quick Links**

- [Register](https://getstream.io/chat/trial/) to get an API key for Stream
- [Docs](https://getstream.io/video/docs/api/)

## What is Stream?

Stream allows developers to rapidly deploy scalable feeds, chat messaging, video and content moderation with an industry leading 99.999% uptime SLA guarantee.

Stream provides UI components and state handling that make it easy to build video calling for your app. All calls run on Stream's network of edge servers around the world, ensuring optimal latency and reliability.

## 👩‍💻 Free for Makers 👨‍💻

Stream is free for most side and hobby projects. To qualify, your project/company needs to have < 5 team members and < $10k in monthly revenue. Makers get $100 in monthly credit for video for free.

## 😎 Repo Overview 😎

This repo contains the Golang server-side SDK developed by the team and Stream community. For a feature overview please visit our [roadmap](https://github.com/GetStream/protocol/discussions/177).

## 🛡️ Moderate content

Stream Moderation works on its own: it checks text, images, audio and video from any app, and does not need Stream Chat.

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/GetStream/getstream-go/v8"
)

func main() {
	client, err := getstream.NewClient("YOUR_API_KEY", "YOUR_API_SECRET")
	if err != nil {
		log.Fatal(err)
	}

	resp, err := client.Moderation().Check(context.Background(), &getstream.CheckRequest{
		EntityType:      "comment", // your own content type; the "stream:" prefix is reserved
		EntityID:        "comment-123",
		EntityCreatorID: "user-456",
		ModerationPayload: &getstream.ModerationPayload{
			Texts: []string{"Selling a bike, pickup in the city"},
		},
		ConfigKey: getstream.PtrTo("my_policy"), // a moderation policy from the dashboard or UpsertConfig
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(resp.Data.RecommendedAction) // "keep", "flag" or "remove"
}
```

Act on `RecommendedAction` in your app: publish on `keep`, publish and review on `flag`, don't publish on `remove`. Flagged and removed content also goes to the review queue. See [Getting started](https://getstream.io/moderation/docs/go-golang/) and the [Check docs](https://getstream.io/moderation/docs/go-golang/content-moderation/check/).

## 🪵 Logging

The client accepts a custom logger via `WithLogger` (any type implementing the `Logger` interface: `Debug`/`Info`/`Warn`/`Error`). Without one, it falls back to a stderr logger at INFO level, so per-request DEBUG events are silent by default; inject a logger with DEBUG enabled to see them.

Four structured events are emitted: `client.initialized` (INFO, once at construction, with SDK name/version and connection-pool settings), `http.request.sent` (DEBUG, before each request), `http.response.received` (DEBUG, after any response including 4xx/5xx, status codes are just data on this event), and `http.request.failed` (ERROR, transport-layer failures only, e.g. connection reset, timeout, DNS, TLS, when no HTTP response was received at all).

**Security:** these events never log HTTP headers (so `Authorization` is never written to logs), and known-secret values are always redacted regardless of logger: query parameters `api_key`, `api_secret`, and `token` become `<redacted>`, and top-level JSON body keys `api_secret`, `token`, and `password` become `<redacted>`. Request/response bodies are not logged by default. Opt in with `WithLogBodies(true)` if you need them for debugging, this logs a one-time WARN on construction because other sensitive data (message content, PII) may still appear in bodies even with the known-secret keys redacted.

## 🔁 Retry

Auto-retry is opt-in and off by default: the client performs exactly one attempt and surfaces errors unchanged unless you enable it with `WithRetry`:

```go
client, err := stream.NewClient(apiKey, apiSecret,
    stream.WithRetry(stream.RetryConfig{Enabled: true, MaxAttempts: 3, MaxBackoff: 30 * time.Second}),
)
```

`MaxAttempts` (default 3) is the total attempt budget including the initial request; `MaxBackoff` (default 30s) caps every wait between attempts, including `Retry-After` hints from the server. Only `GET`/`HEAD` requests are retried, and only on HTTP 429 (rate limited) or a transport-layer failure (connection reset, timeout, DNS, TLS) — never on other 4xx/5xx responses, never on writes, and never when the backend marks the error unrecoverable. Waits use exponential backoff with full jitter (base 1s) unless the server sent a `Retry-After` header, which takes priority (clamped to `MaxBackoff`). A retried attempt logs `http.request.failed` at DEBUG with a `retry.attempt` field; a final (non-retried) transport failure still logs it at ERROR as before.

## ✍️ Contributing

We welcome code changes that improve this library or fix a problem, please make sure to follow all best practices and add tests if applicable before submitting a Pull Request on Github. We are very happy to merge your code in the official repository. Make sure to sign our [Contributor License Agreement (CLA)](https://docs.google.com/forms/d/e/1FAIpQLScFKsKkAJI7mhCr7K9rEIOpqIDThrWxuvxnwUq2XkHyG154vQ/viewform) first. See our [license file](./LICENSE) for more details.

Head over to [CONTRIBUTING.md](./CONTRIBUTING.md) for some development tips.

### Generate Code from Spec

The Go source regenerates itself from the OpenAPI spec on every chat release; see [Regeneration](./CONTRIBUTING.md#regeneration-for-stream-developers). To regenerate by hand, run `./generate.sh` from this repo.

> **Note**
> Code generation currently relies on tooling that is not publicly available. Only Stream developers can regenerate SDK source code from the OpenAPI spec.

## 🧑‍💻 We Are Hiring!

We've recently closed a [$38 million Series B funding round](https://techcrunch.com/2021/03/04/stream-raises-38m-as-its-chat-and-activity-feed-apis-power-communications-for-1b-users/) and we keep actively growing.
Our APIs are used by more than a billion end-users, and you'll have a chance to make a huge impact on the product within a team of the strongest engineers all over the world.

Check out our current openings and apply via [Stream's website](https://getstream.io/team/#jobs).
