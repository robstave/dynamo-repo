# API Contract

Minimal endpoints to unlock most use cases.

- `POST /events` : write one event
- `GET /events/{category}/{metric}?from=&to=&limit=` : query a metric timeline

See `services/api/openapi/openapi.yaml` for the formal spec.
