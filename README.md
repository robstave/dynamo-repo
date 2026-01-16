# Personal Event Store (AWS + Go)

A cheap, scalable “event database” for personal metrics and IoT signals (weight, steps, blood pressure, sleep, humidity, study time, flashcard usage, etc.).

The core idea:
- Store all measurements as timestamped events in DynamoDB.
- Query per-metric timelines efficiently (e.g., "steps in the last 30 days").
- Expose a secure API (API Gateway + Lambda) using Cognito auth (username/password first; social auth later).
- Support local development using DynamoDB Local.

## Goals
- Build interview-ready AWS experience (DynamoDB, Lambda, API Gateway, Cognito, IAM, Terraform).
- Keep cost low while still being “real cloud”.
- Make it easy to add new metrics without schema migrations.
- Create a public demo with a “demo user” containing non-sensitive data.

## Architecture (target)
- DynamoDB (single-table design, Option A: metric timelines)
- API Gateway (HTTP API) -> Lambda (Go) -> DynamoDB
- Cognito User Pool (username/password; optional Google later)
- Local dev: DynamoDB Local + local API

## Repository map
- `docs/` – design docs, setup steps, progress tracking
- `infra/terraform/` – AWS infrastructure
- `services/api/` – Go API service (Lambda handlers)
- `tools/` – CLI/seed tools for dev and demos

## Quick start (local)
See `docs/04-local-dev.md`

## Next steps
See `docs/progress.md`
