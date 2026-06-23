# API Rate Limiter Gateway

A lightweight reverse proxy in Go that enforces rate limits before traffic hits your upstream API. Combines **token bucket** (smooth sustained rate) with a **sliding window** (hard cap per minute).

## Strategies

| Limiter | Purpose |
|---------|---------|
| Token bucket | Refills tokens over time; allows short bursts |
| Sliding window | Counts requests in a rolling window via Redis ZSET |
| Composite | Both must pass — bucket first, then window |

## Layout

```
cmd/gateway/          HTTP proxy entrypoint
internal/limiter/     Token bucket, sliding window, composite
docker-compose.yml    Redis + gateway
```

## Run

```bash
docker compose up --build
curl -H "X-API-Key: demo" http://localhost:8080/get
```

Response headers include `X-RateLimit-Remaining` and `X-RateLimit-Strategy`. Over-limit requests get `429` with `Retry-After`.

## Local dev

```bash
go mod tidy
REDIS_ADDR=localhost:6379 go run ./cmd/gateway
```

## Tests

```bash
go test ./...
```

Integration tests skip gracefully if Redis is unavailable.

## License

MIT
