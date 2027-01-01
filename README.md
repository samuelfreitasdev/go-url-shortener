# go-url-shortener

[![CI](https://github.com/samuelfreitasdev/go-url-shortener/actions/workflows/ci.yml/badge.svg)](https://github.com/samuelfreitasdev/go-url-shortener/actions/workflows/ci.yml)
![Go](https://img.shields.io/github/go-mod/go-version/samuelfreitasdev/go-url-shortener)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

A small URL shortener written in Go, with [Gin](https://github.com/gin-gonic/gin) for HTTP and Redis for storage.

> This is a study project (proof of concept). It has no authentication or rate limiting and is not meant for
> production.

```mermaid
flowchart LR
    C[Client] -->|POST / with a URL| A[Gin API]
    C -->|GET /:code| A
    A -->|save and look up| R[(Redis)]
    A -->|302 redirect| C
```

## Stack

- Go 1.26 with [Gin](https://github.com/gin-gonic/gin)
- Redis 8
- Docker and Docker Compose
- GitHub Actions for CI, and Dependabot for updates

## Quick start

You only need Docker:

```bash
docker compose up -d --build
```

```bash
curl -X POST http://localhost:9808 -d '{"url": "https://www.google.com"}'
```

Open the returned `short_url` in a browser to be redirected. More sample requests are in `requests.http`.

To stop the containers:

```bash
docker compose down
```

## Published image

Each release publishes an image to GitHub Container Registry, tagged with the release tag and `latest`. To run it
without building:

```bash
docker network create shortener
```

```bash
docker run -d --name redis --network shortener redis:8
```

```bash
docker run --rm -p 9808:9808 --network shortener -e REDIS_ADDR=redis:6379 ghcr.io/samuelfreitasdev/go-url-shortener
```

## API

| Method | Path     | Body               | Responses                                           |
|--------|----------|--------------------|-----------------------------------------------------|
| `GET`  | `/`      |                    | `200` welcome message                               |
| `GET`  | `/health` |                   | `200` ready; `503` Redis unreachable                |
| `POST` | `/`      | `{"url": "..."}`   | `200` with `short_url`; `400` for an invalid URL; `413` body over 16 KiB |
| `GET`  | `/:code` |                    | `302` to the original URL; `404` unknown or expired |

Only absolute `http` and `https` URLs of up to 2048 characters are accepted.

On `SIGTERM` or `Ctrl+C` the server finishes the requests in progress, for up to 10 seconds, before stopping.

The short code is the first 8 characters of a Base58 string derived from the SHA-256 of the URL, so the same URL always
gets the same code. If another URL already holds that code, a different one is derived. Entries expire after 6 hours.

## Configuration

| Variable     | Default            | Description                                                          |
|--------------|--------------------|----------------------------------------------------------------------|
| `PORT`       | `9808`             | Port the server listens on                                           |
| `REDIS_ADDR` | `localhost:6379`   | Redis address                                                        |
| `BASE_URL`   | taken from request | Public address used in `short_url`, for example behind a TLS proxy   |

With `docker compose`, only `BASE_URL` is passed through from your environment.

## Development

You need Go 1.26 or newer, Docker and `make`.

| Command     | What it does                                   |
|-------------|------------------------------------------------|
| `make run`  | Starts Redis in Docker and the API on your machine |
| `make test` | Runs the tests against Redis                   |
| `make lint` | Checks formatting and runs `golangci-lint`     |
| `make up`   | Starts the API and Redis in Docker             |
| `make down` | Stops the containers                           |

CI runs on every pull request: formatting, `go vet`, `golangci-lint`, build and tests against a real Redis, plus a check that the Docker
stack starts, shortens a URL and redirects it.

## Design decisions and limitations

- **Deterministic codes.** The code comes from a hash of the URL, so no counter or lookup is needed and shortening the
  same URL again returns the same code and restarts its 6 hours.
- **Collisions.** Only 8 characters are kept, so a code is saved only if it is free; otherwise another one is derived,
  up to 5 times.
- **Fixed expiry.** Every entry lasts 6 hours; it cannot be set per URL.
- **Redis only.** There is no other database, so the data lasts only as long as Redis keeps it.
- **Host from the request.** Without `BASE_URL`, `short_url` repeats the `Host` header sent by the client.
- **No protection against abuse.** There is no authentication or rate limiting.

## Project layout

```
main.go      routes and startup
handler/     HTTP handlers and the storage interface
shortener/   short code generation
store/       Redis access
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). To report a vulnerability, see [SECURITY.md](SECURITY.md).

## License

[MIT](LICENSE)
