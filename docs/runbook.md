# Runbook

1. Check `/healthz` and `/readyz`, then inspect JSON logs by `request_id`.
2. For stuck jobs, call `POST /api/v1/jobs/{id}/cancel`; the worker observes context cancellation.
3. For malformed data, retain the digest and TIFF error category; do not retry unchanged bytes.
4. Scale workers with `GEORASTER_WORKERS`; keep the value below the object-store concurrency quota.
5. Shutdown sends SIGTERM, drains HTTP requests and waits for workers within the configured timeout.
