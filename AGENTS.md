# local-launches-go

## Quick start

```sh
go run .                          # run locally (default port 8080)
go build -o local-launches        # build binary
docker build -t local-launches .  # Docker image (Go 1.26.4 trixie → scratch)
```

## Env config

| Variable | Default | Description |
|---|---|---|
| `HTTP_PORT` | `8080` | Server port |
| `LOG_REQUESTS` | `false` | Log incoming HTTP requests |
| `REFRESH` | `4h` | Scrape interval (Go duration, e.g. `30m`, `2h`) |

## Structure

```
main.go                    # entrypoint; dispatches `check` subcommand for Docker health
server.go                  # HTTP server, embeds www/ assets, renders template
spaceFlightNow.go          # scraper for spaceflightnow.com/launch-schedule
www/                       # embedded assets (style.css, template.html, font)
internal/config/   # env var loading (singleton: Get(), MustGet(), GetPort())
internal/health/   # health-check subcommand
```

- All root `.go` files are `package main`.
- `launchesCache` and `lastRefresh` are global vars in `spaceFlightNow.go`.
- Scraper filters launches to sites matching `(?i)(canaveral|kennedy|patrick)`.

## Docker health check

```sh
./local-launches check
```

Uses `internal/health` package. Dockerfile calls this every 30s.

## Notes

- No tests, no lint config, no CI — this is a small personal project.
- `go mod tidy` after adding/removing dependencies.
- www/ assets are embedded at build time via `//go:embed`.
