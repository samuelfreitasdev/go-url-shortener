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

With Docker, which starts the API and Redis:

```bash
docker compose up -d --build
```

Or, with Go 1.25, run only Redis in Docker and the API on your machine:

```bash
docker compose up -d redis
go run .
```

The server listens on port 9808 and connects to Redis at `localhost:6379`. Set `PORT` or `REDIS_ADDR` to change them:

```bash
PORT=8080 REDIS_ADDR=redis.internal:6379 go run .
```

```bash
curl -X POST http://localhost:9808 -d '{"url": "https://www.google.com"}'
```

Open the returned `short_url` in a browser to be redirected. More sample requests are in `GET .http`.

Only absolute `http` and `https` URLs are accepted; anything else gets a 400.

The returned `short_url` uses the scheme and host of the request. Behind a proxy that terminates TLS, set `BASE_URL`
(for example `https://sho.rt`).

## Test

The store tests need Redis running.

```bash
go test ./...
```

## Limits

This is a study project. An unknown or expired code returns 404.
