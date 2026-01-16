# API Service (Go)

Local dev runs this as a normal HTTP server.
AWS deploy will package this as a Lambda behind API Gateway.

## Env vars
- TABLE_NAME (required)
- AWS_REGION (optional, default from SDK)
- DDB_ENDPOINT (optional, set for DynamoDB Local)
- DEV_MODE (optional, if true uses X-User-Id header for identity)

## Run locally
See `../../docs/04-local-dev.md`
