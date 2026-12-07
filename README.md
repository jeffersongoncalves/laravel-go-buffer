![Laravel Go Buffer](banners/laravel-go-buffer.png)

# Laravel Go Buffer

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-buffer?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-buffer/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-buffer/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-buffer/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-buffer?style=flat-square)](LICENSE.md)

Buffer API client for [Laravel for Go](https://go.laravel.com): user, profiles and schedules, pending and sent updates, and creating, editing, sharing, deleting and shuffling posts.

Go port of [jeffersongoncalves/laravel-buffer](https://github.com/jeffersongoncalves/laravel-buffer). A refused call is a `*buffer.APIError` (the body's `error` or `message`, the status and the whole body) instead of a `null`.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-buffer
```

```go
import "github.com/jeffersongoncalves/laravel-go-buffer"

laravel.Options{
	Packages: []laravel.Package{buffer.New()},
}
```

## Configuration

| Env | Default | Meaning |
|---|---|---|
| `BUFFER_ACCESS_TOKEN` | | Sent as a bearer token |
| `BUFFER_BASE_URL` | `https://api.bufferapp.com/1` | API base URL |

## Usage

```go
b := buffer.From(r)

me, err := b.User(r)
profiles, err := b.Profiles().List(r)
b.Profiles().Schedules(r, "p1")

b.Updates().Pending(r, "p1", buffer.Page{Count: 5})
b.Updates().Sent(r, "p1", buffer.Page{Page: 2})

b.Updates().Create(r, buffer.NewUpdate{
	ProfileIDs: []string{"p1", "p2"},
	Text:       "We just shipped v2!",
	Now:        true,
})
b.Updates().Update(r, "u1", "New text", "2026-12-24T10:00:00Z")
b.Updates().Share(r, "u1")
b.Updates().Destroy(r, "u1")
b.Updates().Shuffle(r, "p1")
```

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
