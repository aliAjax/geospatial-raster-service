#!/bin/sh
set -eu
base="${GEORASTER_BASE_URL:-http://127.0.0.1:8080}"
curl -fsS "$base/healthz" >/dev/null
curl -fsS "$base/api/v1/crs" >/dev/null
curl -fsS -X POST "$base/api/v1/crs" -H 'content-type: application/json' -d '{"source":"EPSG:4326","target":"EPSG:3857","x":139.7,"y":35.6}' >/dev/null
curl -fsS -X POST "$base/api/v1/geometry/validate" -H 'content-type: application/json' -d '{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}' >/dev/null
echo smoke-ok
