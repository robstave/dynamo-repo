# Overview

This project stores personal metrics and IoT signals as timestamped events in DynamoDB.
The primary read pattern is per-metric timeline queries.

## Milestones
1. Local skeleton (DynamoDB Local + local API)
2. AWS demo backbone (Terraform: DynamoDB + Cognito + API Gateway + Lambda)
3. Dashboard MVP
4. IoT ingestion + rollups/TTL
