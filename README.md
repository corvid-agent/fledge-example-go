# fledge-example-go

A minimal Go HTTP API demonstrating [fledge](https://github.com/CorvidLabs/fledge), a dev-lifecycle CLI tool.

## What's included

- **Health check** endpoint (`GET /healthz`)
- **Key-value store** API (`GET/PUT/DELETE /kv/{key}`)
- **Tests** covering all handlers
- **`fledge.toml`** with detected Go tasks and composable lanes

## Quick start

```bash
# Run tasks individually
fledge run test
fledge run lint
fledge run build

# Run the full CI lane
fledge lane run ci

# Quick quality check (parallel fmt+lint, then test)
fledge lane run check

# Check environment health
fledge doctor
```

## Running the server

```bash
go run .
# => listening on :8080

curl localhost:8080/healthz
curl -X PUT localhost:8080/kv/hello -d 'world'
curl localhost:8080/kv/hello
curl -X DELETE localhost:8080/kv/hello
```
