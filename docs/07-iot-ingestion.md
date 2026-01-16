# IoT ingestion

Suggested pattern:
- Proxmox runs collectors (MQTT/Home Assistant/webhooks).
- Collectors POST to `/events` or write directly to DynamoDB (service role).
- For high-frequency signals:
  - store raw with TTL (7-30 days)
  - store rollups without TTL (1m/15m/daily)
