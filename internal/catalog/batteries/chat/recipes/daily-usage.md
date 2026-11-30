# Daily usage dashboard

Aggregate turns by workspace, UTC day and model. Expand the JSON usage array with a lateral join, count distinct turn IDs and sum inputTokens and outputTokens across steps. Report missing usage separately from zero usage.
Resolve workspace membership before querying. Test a multi-step turn, an interrupted turn, and a second tenant with activity on the same day.
