# go-url-shortener

A small URL shortener written in Go, with [Gin](https://github.com/gin-gonic/gin) for HTTP and Redis for storage.

```mermaid
flowchart LR
    C[Client] -->|POST / with a URL| A[Gin API]
    C -->|GET /:code| A
    A -->|save and look up| R[(Redis)]
    A -->|302 redirect| C
```

## How it works

The short code is the first 8 characters of a Base58 string derived from the SHA-256 of the URL, so the same URL always
gets the same code. Entries expire after 6 hours.

## Run

You need Go 1.25 and Docker.

```bash
docker compose up -d
go run .
```

The server listens on port 9808.

```bash
curl -X POST http://localhost:9808 -d '{"url": "https://www.google.com"}'
```

Open the returned `short_url` in a browser to be redirected. More sample requests are in `GET .http`.

## Test

The store tests need Redis running.

```bash
go test ./...
```

## Limits

This is a study project: the Redis address is fixed at `localhost:6379`, and an unknown code returns a server error
instead of 404.
