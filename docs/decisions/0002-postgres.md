# PostgreSQL 18.7 for v0.1

The initial lockset retains PostgreSQL 18.7 as required by D2. The acceptance matrix builds disposable images containing both extensions from the version-matched PostGIS and pgvector images. It runs the generated Goose and River migrators, checks the River job table, and executes vector distance and spatial intersection queries.

| Server tested | pgvector | PostGIS | River schema | Vector distance | Spatial intersection |
| --- | --- | --- | --- | --- | --- |
| PostgreSQL 18.7 | 0.8.7 | 3.7.0 | Pass | Pass | Pass |
| PostgreSQL 19.0 | 0.8.7 | 3.7.0 | Pass | Pass | Pass |

Both rows were observed on Linux amd64 using River v0.51.2. Run `tests/postgres.sh /path/to/generated-jobs-rag-app` to repeat the checks. PostgreSQL 19.0 is eligible for the next lockset. Changing the major version of an existing deployment requires an operator-planned database upgrade.
