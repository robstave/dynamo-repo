# AGENTS.md

This repo is a personal learning + portfolio project. When generating changes (by a human or AI agent), follow these rules:

## Core principles
1. Prefer small, reviewable changes over large rewrites.
2. Keep costs in mind: avoid unnecessary AWS resources.
3. Security defaults: least-privilege IAM, no secrets in git.
4. Favor clarity over cleverness (interview readability).
5. Document decisions in `docs/` as they evolve.

## Coding standards (Go)
- Go 1.22+
- `golangci-lint` ready
- No heavy frameworks required; prefer standard library where reasonable
- Separate business logic from AWS wiring (testable store + handlers)
- All config through environment variables

## Infra standards (Terraform)
- Terraform 1.x
- Modules per major component (dynamodb, cognito, api/lambda, iam)
- `envs/dev` for local-ish experimentation (minimal)
- `envs/demo` for public demo (still minimal but “real auth”)

## Documentation workflow
- Each milestone gets a doc in `docs/`:
  - what we built
  - why we built it
  - how to run it
  - what it cost (roughly)

## AI agent guardrails
- Never invent AWS costs or service limits—cite official sources if needed.
- Never commit secrets or real user data.
- For auth: demo user data must be non-sensitive.
- Keep DynamoDB queries efficient (no table scans).

## Definition of done (per task)
- Code builds
- Lint passes (or known issues documented)
- Docs updated
- A basic test or “how to validate” steps included
