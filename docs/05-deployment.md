# Deployment (AWS demo)

Target stack:
- DynamoDB table `events`
- Cognito User Pool (username/password)
- API Gateway HTTP API + JWT authorizer
- Lambda (Go) for POST/GET endpoints

See `infra/terraform/README.md` for the plan and TODOs.
