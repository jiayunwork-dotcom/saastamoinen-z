# saastamoinen-z

saastamoinen-z is a Go tropospheric delay calculator. It computes Saastamoinen
dry zenith delay from pressure, latitude, and station height, wet zenith delay
from temperature and vapor pressure, total zenith delay, and slant delay under
a fixed `1/sin(elevation)` mapping. The service exposes the same calculations
through HTTP JSON endpoints and CLI subcommands with no web page.

## Usage

Run the HTTP server:

```bash
go run . serve -addr :8080
```

Evaluate from the command line:

```bash
go run . ztd -phi 45 -H 0 -P 1013.25 -T 288.15 -e 10
go run . slant -phi 45 -H 0 -P 1013.25 -T 288.15 -e 10 -elev 30
```

Run the sea-level example:

```bash
go run . example -file example/sea-level.json
```

The example returns a dry delay near 2.3 m.

## HTTP API

```text
POST /api/ztd    {"phi":45,"H":0,"P":1013.25,"T":288.15,"e_vap":10}
POST /api/slant  {"phi":45,"H":0,"P":1013.25,"T":288.15,"e_vap":10,"elev_deg":30}
GET  /health
```

Non-positive pressure or temperature, invalid latitude/height, and elevation
angles outside `(0,90]` return an error body with HTTP 400.

## Formulas

- `ZHD = 0.0022768 * P / (1 - 0.00266*cos(2*phi) - 0.00028*H)`
- `ZWD = 0.0022768 * e * (1255/T + 0.05)`
- `slant = (ZHD + ZWD) / sin(elevation)`

## Code Layout

```text
internal/tropo   dry/wet/slant delay and validation
internal/atmos   standard atmosphere and moisture helpers
internal/verify  delay and mapping cross checks
internal/server  HTTP handlers and JSON responses
internal/cli     subcommand parsing and terminal output
example/         offline scenario JSON files
```

## Build and Test

```bash
export GOTOOLCHAIN=local CGO_ENABLED=0
go build ./...
go test ./...
```

The Dockerfile builds the server binary and starts it on port 8080.
