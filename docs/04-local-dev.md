# Local development

This repo supports local development using DynamoDB Local.

## Prereqs
- Docker
- Go 1.22+

## Start DynamoDB Local
From repo root:

```bash
docker compose -f services/api/docker-compose.yml up -d
```

## Create table
Use the seed tool (requires AWS CLI v2 configured with any dummy creds):

```bash
cd tools/seed
go run . --endpoint http://localhost:8000 --table events --create-table
```

## Run API locally
```bash
cd services/api
export TABLE_NAME=events
export DDB_ENDPOINT=http://localhost:8000
export DEV_MODE=true
go run ./cmd/api
```

## Try it
Write an event:

```bash
curl -s -X POST http://localhost:8080/events \
  -H 'Content-Type: application/json' \
  -H 'X-User-Id: demo-user' \
  -d '{
    "category":"health",
    "metric":"bp",
    "ts":"2026-01-15T18:22:10Z",
    "source":"manual",
    "payload":{"sys":128,"dia":82,"pulse":62}
  }' | jq .
```

Query a metric:

```bash
curl -s "http://localhost:8080/events/health/bp?from=2026-01-01T00:00:00Z&to=2026-02-01T00:00:00Z&limit=50" \
  -H 'X-User-Id: demo-user' | jq .
```

Notes:
- In local DEV_MODE, the API accepts `X-User-Id` as the caller identity.
- In AWS demo/prod, userId should come from the validated JWT (Cognito `sub`).
