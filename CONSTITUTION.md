# CONSTITUTION.md

## Mission
Build a low-cost, AWS-backed event store and dashboard that demonstrates practical cloud engineering skills using Go and Terraform.

## Non-goals
- Building a full analytics warehouse
- Building a multi-tenant SaaS (yet)
- Running Elasticsearch in the cloud (too expensive for this scope)

## Data model philosophy
- Events are append-only.
- Events are self-describing (category + metric + payload).
- Primary query is per-metric timeline (time range queries are cheap and fast).
- Optional secondary queries use GSIs, not scans.

## Security posture
- Production/demo requires authentication.
- Local development may bypass auth for iteration speed.
- Least privilege IAM.
- No secrets in code or git.
- Demo user contains only synthetic/safe data.

## Environment strategy
- Local: DynamoDB Local + local API.
- Demo: AWS DynamoDB + API Gateway + Lambda + Cognito.
- Config is environment-variable driven (endpoint injection).

## Tech choices (initial)
- Go for API/Lambda
- Terraform for infrastructure
- DynamoDB for storage
- API Gateway HTTP API + Lambda for public endpoints
- Cognito User Pool for user/pass; Google federation later

## Review and evolution
- Any major changes in architecture require updates to:
  - `docs/00-overview.md`
  - `docs/01-data-model.md`
  - `docs/02-api-contract.md`
