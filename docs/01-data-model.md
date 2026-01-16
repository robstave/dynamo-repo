# Data model (Option A: metric timelines)

Each metric has its own timeline partition.

## Table: events

**Primary key**
- PK: `USER#{userId}#METRIC#{category}#{metric}`
- SK: `TS#{rfc3339nano}` (or epoch millis)

**Suggested attributes**
- userId: string (Cognito `sub`)
- category: string (e.g., `health`, `weather`)
- metric: string (e.g., `bp`, `steps`, `humidity`)
- ts: string (RFC3339) and/or tsEpochMs: number
- source: string (`manual`, `withings`, `apple_health`, `esp32_aht30`, etc.)
- payload: map (flexible JSON-like structure)

## GSI1 (optional): all events per user timeline
- GSI1PK: `USER#{userId}`
- GSI1SK: `TS#{rfc3339nano}#METRIC#{category}#{metric}`

Use this when you want "everything for a user in a time range" (debugging/export).
