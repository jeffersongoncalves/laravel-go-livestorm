![Laravel Go Livestorm](banners/laravel-go-livestorm.png)

# Laravel Go Livestorm

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-livestorm?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-livestorm/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-livestorm/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-livestorm/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-livestorm?style=flat-square)](LICENSE.md)

[Livestorm](https://developers.livestorm.co) API v1 client for [Laravel for Go](https://go.laravel.com): organization, events, sessions, registrations, people, chat messages, questions, recordings and webhooks (JSON:API).

Go port of [jeffersongoncalves/laravel-livestorm](https://github.com/jeffersongoncalves/laravel-livestorm).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-livestorm
```

```go
import livestorm "github.com/jeffersongoncalves/laravel-go-livestorm"

laravel.Options{
	Packages: []laravel.Package{livestorm.New()},
}
```

| Env | Default | |
|---|---|---|
| `LIVESTORM_API_TOKEN` | | API token |
| `LIVESTORM_BASE_URL` | `https://api.livestorm.co/v1` | |
| `LIVESTORM_TIMEOUT` | `8` | Seconds |

## Usage

```go
ls := livestorm.From(ctx)

ls.Ping(ctx)
ls.Organization(ctx)

events, err := ls.Events(ctx, "Demo", livestorm.Page{}) // empty title: all; zero page: 1 of 25
ls.Event(ctx, "e1")
ls.CreateEvent(ctx, livestorm.NewEvent{Title: "Demo", EstimatedDuration: 45})
ls.UpdateEvent(ctx, "e1", "New title", "", "") // empty fields aren't sent
ls.DeleteEvent(ctx, "e1")
ls.EventPeople(ctx, "e1", livestorm.Page{Number: 2, Size: 50})

ls.Sessions(ctx, livestorm.Page{})
ls.CreateSession(ctx, "e1", "2026-12-20T15:00:00Z", "Europe/Paris")
ls.RegisterToSession(ctx, "s1", "ann@acme.com", "Ann", "Lee")
ls.UnregisterFromSession(ctx, "s1", "ann@acme.com")
ls.SessionPeople(ctx, "s1", livestorm.Page{})
ls.SessionChatMessages(ctx, "s1", livestorm.Page{})
ls.SessionQuestions(ctx, "s1", livestorm.Page{})
ls.SessionRecordings(ctx, "s1")
ls.DeleteSession(ctx, "s1")

ls.People(ctx, "ann@acme.com", livestorm.Page{})
ls.Person(ctx, "p1")

ls.Webhooks(ctx)
ls.CreateWebhook(ctx, "https://example.com/hook", "registration")
ls.DeleteWebhook(ctx, "w1")

ls.Request(ctx, "GET", "/jobs/j1", nil, nil) // any other endpoint, whole document
```

Single resources come back as the JSON:API `data` object, lists as `[]map[string]any`. Errors come back as `error`: `ErrAuthentication` (401), `*APIError` with Livestorm's error detail, the status and the body, or the HTTP error. `livestorm.WithConfig(cfg)` builds a client without the env.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
