# Curation review, 2026-11-30

## 21. Geo — ADOPT · spatial SQL battery

Use **PostGIS + go-geom**, with **pgx-geom** only for typed geometry scan/bind; register the codec per connection. Keep distance/intersection and GiST indexes in SQL. For plain points constructed from coordinates, SQL alone can suffice.
- **Evidence:** [PostGIS 3.7.0](https://postgis.net/2026/10/PostGIS-3.7.0/) (2026-10-30; SQL extension; PG 14–19; no Go minimum). [GPL-2.0; 2,276 stars; last commit 2026-11-29](https://github.com/postgis/postgis); [issues 0 open / 0 closed](https://github.com/postgis/postgis/issues). OSV 0; [Scorecard 6.9](https://api.securityscorecards.dev/projects/github.com/postgis/postgis).
- **Evidence:** [`github.com/twpayne/go-geom` v1.7.0](https://proxy.golang.org/github.com/twpayne/go-geom/@v/v1.7.0.info) (tag 2026-09-23; Go ≥1.26.3). [BSD-2-Clause; 987 stars; last commit 2026-10-18](https://github.com/twpayne/go-geom); [issues 6 open / 0 closed](https://github.com/twpayne/go-geom/issues). OSV 0; [Scorecard 4.3](https://api.securityscorecards.dev/projects/github.com/twpayne/go-geom).
- **Evidence:** [`github.com/twpayne/pgx-geom` v1.0.0](https://proxy.golang.org/github.com/twpayne/pgx-geom/@v/v1.0.0.info) (tag 2025-07-20; Go ≥1.21). [MIT; 25 stars; last commit 2026-08-04](https://github.com/twpayne/pgx-geom); [issues 1 open / 0 closed](https://github.com/twpayne/pgx-geom/issues). OSV 0; [Scorecard unavailable](https://api.securityscorecards.dev/projects/github.com/twpayne/pgx-geom).
- [orb](https://github.com/paulmach/orb): good for client-side GeoJSON/slippy-map operations, not an indexed database. Raw GeoJSON transport is enough when typed binary geometry does not cross the Go boundary.
- Risk: native PostGIS/GEOS/PROJ and provider support; the pgx adapter has a small maintainer base. Verify axis order, SRID and units: geometry degrees are not geography meters. [PostGIS tracker](https://trac.osgeo.org/postgis/).
