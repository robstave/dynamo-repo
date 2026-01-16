# Terraform (AWS demo)

This directory is intentionally scaffolded for incremental build-out.

Target resources:
- DynamoDB table `events`
- Cognito User Pool + app client
- API Gateway HTTP API with JWT authorizer (Cognito)
- Lambda (Go) with least-privilege IAM to read/write DynamoDB

Suggested workflow:
1. Implement module: `modules/dynamodb`
2. Implement module: `modules/cognito`
3. Implement module: `modules/lambda_api` (lambda + api gateway + routes)
4. Wire together in `envs/demo`

NOTE: Do not commit secrets. Use environment variables or your shell/CI.
