# Search with PostgreSQL full-text indexes

Add a generated tsvector column and a GIN index to the owned table. In a sqlc query, restrict workspace membership and match websearch_to_tsquery using the same dictionary as the column. Rank and page the result with a deterministic tie-breaker.

## Verification

Index identical text in two workspaces. Test empty input, stemming and stable pagination. Run `gobatt check`.
