# Write many rows with one query

sqlc rejects the usual `FROM unnest($1::text[], $2::int[])` with "function unnest(unknown, unknown) does not exist". Give each array its own `unnest` inside `ROWS FROM`, which Postgres zips the same way:

```sql
-- name: AddSeats :execrows
INSERT INTO seats (event_id, section, number)
SELECT @event_id, section, number
FROM ROWS FROM (unnest(@sections::text[]), unnest(@numbers::int[])) AS t(section, number);
```

sqlc generates `Sections []string` and `Numbers []int32`. A single array needs none of this: `SELECT @event_id, unnest(@sections::text[])`.

Arrays of different lengths are padded with NULL, not refused: build them in one loop, and keep the columns NOT NULL. Split a very large load into batches of a few thousand rows in one transaction.

## Verification

Insert two rows and an empty batch; assert the row counts and that each row kept its own pair of values.
