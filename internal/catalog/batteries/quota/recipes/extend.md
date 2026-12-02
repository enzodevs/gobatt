# Enforce a shared tenant quota

Create a table keyed by workspace, action, and bucket start. In one transaction use database time and INSERT ON CONFLICT DO UPDATE with a WHERE condition on the count. Deny when RETURNING produces no row. Expire old buckets with a scheduled job (jobs battery, `dbos.CreateSchedule`).

## Verification

Send concurrent requests from two service instances. Check the count and verify independent limits for another workspace. Run `gobatt check`.
